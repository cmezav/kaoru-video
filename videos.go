package main

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (a *API) videoRoutes(m *http.ServeMux, p string) {
	m.HandleFunc(p+"import", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		name := r.URL.Query().Get("name")
		if !strings.EqualFold(filepath.Ext(name), ".mp4") {
			fail(w, errors.New("Solo archivos MP4"))
			return
		}
		id := newID()
		v := Video{id, safeName(strings.TrimSuffix(name, filepath.Ext(name))), id + ".mp4", time.Now()}
		path := filepath.Join(a.s.root, "videos", v.File)
		if e := copyNew(path, r.Body, 100<<30); e != nil {
			fail(w, e)
			return
		}
		a.s.mu.Lock()
		defer a.s.mu.Unlock()
		a.s.state.Videos = append(a.s.state.Videos, v)
		if e := a.s.save(); e != nil {
			a.s.state.Videos = a.s.state.Videos[:len(a.s.state.Videos)-1]
			os.Remove(path)
			fail(w, e)
			return
		}
		respond(w, v)
	})
	m.HandleFunc(p+"video/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, p+"video/")
		a.s.mu.Lock()
		v, ok := a.s.video(id)
		a.s.mu.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "video/mp4")
		http.ServeFile(w, r, filepath.Join(a.s.root, "videos", v.File))
	})
	m.HandleFunc(p+"rename", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		var v struct{ ID, Name string }
		if e := readJSON(w, r, &v); e != nil {
			fail(w, e)
			return
		}
		if strings.TrimSpace(v.Name) == "" {
			fail(w, errors.New("Nombre vacío"))
			return
		}
		a.s.mu.Lock()
		defer a.s.mu.Unlock()
		for i, x := range a.s.state.Videos {
			if x.ID == v.ID {
				a.s.state.Videos[i].Name = safeName(v.Name)
				if e := a.s.save(); e != nil {
					a.s.state.Videos[i] = x
					fail(w, e)
					return
				}
				respond(w, a.s.state)
				return
			}
		}
		http.NotFound(w, r)
	})
	m.HandleFunc(p+"delete-video", func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		var v struct{ ID string }
		if e := readJSON(w, r, &v); e != nil {
			fail(w, e)
			return
		}
		a.s.mu.Lock()
		defer a.s.mu.Unlock()
		old := a.s.state
		vs := []Video{}
		bs := []Bookmark{}
		var target Video
		for _, x := range old.Videos {
			if x.ID == v.ID {
				target = x
			} else {
				vs = append(vs, x)
			}
		}
		if target.ID == "" {
			http.NotFound(w, r)
			return
		}
		for _, x := range old.Bookmarks {
			if x.VideoID != v.ID {
				bs = append(bs, x)
			}
		}
		a.s.state.Videos = vs
		a.s.state.Bookmarks = bs
		if e := a.s.save(); e != nil {
			a.s.state = old
			fail(w, e)
			return
		}
		os.Remove(filepath.Join(a.s.root, "videos", target.File))
		for _, x := range old.Bookmarks {
			if x.VideoID == v.ID {
				os.Remove(filepath.Join(a.s.root, "frames", x.ID+".png"))
			}
		}
		respond(w, a.s.state)
	})
}
