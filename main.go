package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed web/*
var assets embed.FS

func main() {
	if e := lockInstance(); e != nil {
		report(e)
		return
	}
	root, e := os.UserConfigDir()
	if e != nil {
		report(e)
		return
	}
	root = filepath.Join(root, "KaoruVideo")
	if x := os.Getenv("KAORU_DATA"); x != "" {
		root = x
	}
	s, e := openStore(root)
	if e != nil {
		report(e)
		return
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		report(e)
		return
	}
	token := newID()
	mux := http.NewServeMux()
	var last atomic.Int64
	last.Store(time.Now().Unix())
	a := &API{s: s, token: token, ping: func() { last.Store(time.Now().Unix()) }, stop: func() { go func() { time.Sleep(200 * time.Millisecond); os.Exit(0) }() }}
	a.routes(mux)
	sub, _ := fs.Sub(assets, "web")
	mux.Handle("/"+token+"/", http.StripPrefix("/"+token+"/", http.FileServer(http.FS(sub))))
	host := ln.Addr().String()
	server := &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || !strings.HasPrefix(r.URL.Path, "/"+token+"/") {
			http.NotFound(w, r)
			return
		}
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+host {
			http.Error(w, "Forbidden", 403)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data:; media-src 'self' blob:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'")
		last.Store(time.Now().Unix())
		mux.ServeHTTP(w, r)
	})}
	url := "http://" + host + "/" + token + "/"
	fmt.Println(url)
	if os.Getenv("KAORU_NO_BROWSER") == "" {
		go func() {
			if e := launch(url, root); e != nil {
				report(e)
			}
		}()
		go func() {
			for range time.Tick(30 * time.Second) {
				if time.Now().Unix()-last.Load() > 180 {
					os.Exit(0)
				}
			}
		}()
	}
	if e = server.Serve(ln); e != nil {
		log.Print(e)
	}
}
