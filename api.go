package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type API struct {
	s     *Store
	token string
	stop  func()
	ping  func()
}

func respond(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, e error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(400)
	respond(w, map[string]string{"error": e.Error()})
}
func readJSON(w http.ResponseWriter, r *http.Request, v any) error {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v)
}
func method(w http.ResponseWriter, r *http.Request, m string) bool {
	if r.Method != m {
		w.WriteHeader(405)
		return false
	}
	return true
}
func safeName(s string) string {
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, s))
	s = strings.Trim(s, ". ")
	if s == "" {
		return "Kaoru"
	}
	rr := []rune(s)
	if len(rr) > 85 {
		s = string(rr[:85])
	}
	return s
}
func copyNew(path string, body io.Reader, limit int64) error {
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	n, e := io.Copy(f, io.LimitReader(body, limit+1))
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e == nil && (n == 0 || n > limit) {
		e = errors.New("Archivo vacío o demasiado grande")
	}
	if e != nil {
		os.Remove(path)
	}
	return e
}
func (a *API) routes(m *http.ServeMux) {
	p := "/" + a.token + "/api/"
	m.HandleFunc(p+"state", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		a.s.mu.Lock()
		defer a.s.mu.Unlock()
		respond(w, a.s.state)
	})
	m.HandleFunc(p+"ping", func(w http.ResponseWriter, r *http.Request) { a.ping(); respond(w, true) })
	m.HandleFunc(p+"exit", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		respond(w, true)
		a.stop()
	})
	a.videoRoutes(m, p)
	a.bookmarkRoutes(m, p)
	a.captureRoutes(m, p)
}
func (a *API) captureRoutes(m *http.ServeMux, p string) {
	m.HandleFunc(p+"settings", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		var v struct{ Output string }
		if e := readJSON(w, r, &v); e != nil {
			fail(w, e)
			return
		}
		v.Output = strings.TrimSpace(v.Output)
		if !filepath.IsAbs(v.Output) {
			fail(w, errors.New("Indica una ruta absoluta"))
			return
		}
		if e := os.MkdirAll(v.Output, 0700); e != nil {
			fail(w, e)
			return
		}
		a.s.mu.Lock()
		defer a.s.mu.Unlock()
		old := a.s.state.Output
		a.s.state.Output = v.Output
		if e := a.s.save(); e != nil {
			a.s.state.Output = old
			fail(w, e)
			return
		}
		respond(w, a.s.state)
	})
	m.HandleFunc(p+"capture", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		a.s.mu.Lock()
		out := a.s.state.Output
		a.s.mu.Unlock()
		if e := os.MkdirAll(out, 0700); e != nil {
			fail(w, e)
			return
		}
		reader := bufio.NewReader(r.Body)
		signature, err := reader.Peek(8)
		if err != nil || !bytes.Equal(signature, []byte{137, 80, 78, 71, 13, 10, 26, 10}) {
			fail(w, errors.New("Se esperaba una captura PNG"))
			return
		}
		name := safeName(r.URL.Query().Get("name"))
		path := filepath.Join(out, name+".png")
		for i := 1; ; i++ {
			e := copyNew(path, reader, 256<<20)
			if os.IsExist(e) {
				path = filepath.Join(out, fmt.Sprintf("%s-%d.png", name, i))
				continue
			}
			if e != nil {
				fail(w, e)
				return
			}
			break
		}
		respond(w, map[string]string{"path": path})
	})
	m.HandleFunc(p+"choose-dir", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		dir, e := chooseDir()
		if e != nil {
			fail(w, e)
			return
		}
		respond(w, map[string]string{"path": dir})
	})
	m.HandleFunc(p+"open-dir", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		a.s.mu.Lock()
		d := a.s.state.Output
		a.s.mu.Unlock()
		if e := os.MkdirAll(d, 0700); e != nil {
			fail(w, e)
			return
		}
		if e := openDir(d); e != nil {
			fail(w, e)
			return
		}
		respond(w, true)
	})
}
