package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

type Store struct {
	mu    sync.Mutex
	root  string
	state State
}

func newID() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func openStore(root string) (*Store, error) {
	s := &Store{root: root}
	for _, p := range []string{root, filepath.Join(root, "videos"), filepath.Join(root, "frames")} {
		if e := os.MkdirAll(p, 0700); e != nil {
			return nil, e
		}
	}
	h, _ := os.UserHomeDir()
	s.state = State{Videos: []Video{}, Bookmarks: []Bookmark{}, Output: filepath.Join(h, "Downloads")}
	b, e := os.ReadFile(filepath.Join(root, "library.json"))
	if e == nil {
		if e = json.Unmarshal(b, &s.state); e != nil {
			return nil, e
		}
	} else if !os.IsNotExist(e) {
		return nil, e
	}
	return s, nil
}
func (s *Store) save() error {
	b, e := json.MarshalIndent(s.state, "", "  ")
	if e != nil {
		return e
	}
	p := filepath.Join(s.root, "library.json")
	tmp := p + ".tmp"
	if e = os.WriteFile(tmp, b, 0600); e != nil {
		return e
	}
	return os.Rename(tmp, p)
}
func (s *Store) video(id string) (Video, bool) {
	for _, v := range s.state.Videos {
		if v.ID == id {
			return v, true
		}
	}
	return Video{}, false
}
func (s *Store) bookmark(id string) (Bookmark, bool) {
	for _, v := range s.state.Bookmarks {
		if v.ID == id {
			return v, true
		}
	}
	return Bookmark{}, false
}
