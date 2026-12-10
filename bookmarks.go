package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"image/png"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (a *API) bookmarkRoutes(m *http.ServeMux, p string) {
	m.HandleFunc(p+"bookmark", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 256<<20)
		if e := r.ParseMultipartForm(8 << 20); e != nil {
			fail(w, e)
			return
		}
		defer r.MultipartForm.RemoveAll()
		var b Bookmark
		if e := json.Unmarshal([]byte(r.FormValue("meta")), &b); e != nil {
			fail(w, e)
			return
		}
		if math.IsNaN(b.Time) || math.IsInf(b.Time, 0) || b.Time < 0 {
			fail(w, errors.New("Tiempo inválido"))
			return
		}
		a.s.mu.Lock()
		defer a.s.mu.Unlock()
		if _, ok := a.s.video(b.VideoID); !ok {
			fail(w, errors.New("Video no encontrado"))
			return
		}
		b.Title = strings.TrimSpace(b.Title)
		if b.Title == "" {
			b.Title = "Bookmark"
		}
		if b.FontSize < 10 || b.FontSize > 36 {
			b.FontSize = 16
		}
		if b.ID != "" {
			for i, x := range a.s.state.Bookmarks {
				if x.ID == b.ID && x.VideoID == b.VideoID {
					b.Created = x.Created
					b.Time = x.Time
					a.s.state.Bookmarks[i] = b
					if e := a.s.save(); e != nil {
						a.s.state.Bookmarks[i] = x
						fail(w, e)
						return
					}
					respond(w, b)
					return
				}
			}
			fail(w, errors.New("Bookmark no encontrado"))
			return
		}
		f, _, e := r.FormFile("frame")
		if e != nil {
			fail(w, e)
			return
		}
		defer f.Close()
		data, e := io.ReadAll(io.LimitReader(f, 250<<20))
		if e != nil {
			fail(w, e)
			return
		}
		if _, e = png.DecodeConfig(bytes.NewReader(data)); e != nil {
			fail(w, errors.New("Captura PNG inválida"))
			return
		}
		b.ID = newID()
		b.Created = time.Now()
		path := filepath.Join(a.s.root, "frames", b.ID+".png")
		if e = os.WriteFile(path, data, 0600); e != nil {
			fail(w, e)
			return
		}
		a.s.state.Bookmarks = append(a.s.state.Bookmarks, b)
		if e = a.s.save(); e != nil {
			a.s.state.Bookmarks = a.s.state.Bookmarks[:len(a.s.state.Bookmarks)-1]
			os.Remove(path)
			fail(w, e)
			return
		}
		respond(w, b)
	})
	m.HandleFunc(p+"frame/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, p+"frame/")
		a.s.mu.Lock()
		b, ok := a.s.bookmark(id)
		a.s.mu.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		if r.URL.Query().Get("download") == "1" {
			w.Header().Set("Content-Disposition", `attachment; filename="`+safeName(b.Title)+`.png"`)
		}
		w.Header().Set("Content-Type", "image/png")
		http.ServeFile(w, r, filepath.Join(a.s.root, "frames", id+".png"))
	})
	m.HandleFunc(p+"delete-bookmark", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		var b struct{ ID string }
		if e := readJSON(w, r, &b); e != nil {
			fail(w, e)
			return
		}
		a.s.mu.Lock()
		defer a.s.mu.Unlock()
		old := a.s.state.Bookmarks
		next := []Bookmark{}
		for _, x := range old {
			if x.ID != b.ID {
				next = append(next, x)
			}
		}
		a.s.state.Bookmarks = next
		if e := a.s.save(); e != nil {
			a.s.state.Bookmarks = old
			fail(w, e)
			return
		}
		if len(next) < len(old) {
			os.Remove(filepath.Join(a.s.root, "frames", b.ID+".png"))
		}
		respond(w, a.s.state)
	})
	m.HandleFunc(p+"export", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		a.s.mu.Lock()
		defer a.s.mu.Unlock()
		bs := []Bookmark{}
		for _, b := range a.s.state.Bookmarks {
			if r.URL.Query().Get("video") == "" || b.VideoID == r.URL.Query().Get("video") {
				bs = append(bs, b)
			}
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="kaoru-bookmarks.zip"`)
		z := zip.NewWriter(w)
		defer z.Close()
		meta, _ := z.Create("bookmarks.json")
		json.NewEncoder(meta).Encode(struct {
			Videos    []Video    `json:"videos"`
			Bookmarks []Bookmark `json:"bookmarks"`
		}{a.s.state.Videos, bs})
		for _, b := range bs {
			f, e := os.Open(filepath.Join(a.s.root, "frames", b.ID+".png"))
			if e != nil {
				continue
			}
			entry, e := z.Create("capturas/" + safeName(b.Title) + "-" + b.ID[:8] + ".png")
			if e == nil {
				io.Copy(entry, f)
			}
			f.Close()
		}
	})
}
