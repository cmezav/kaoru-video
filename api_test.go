package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLibraryWorkflow(t *testing.T) {
	s, e := openStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	m := http.NewServeMux()
	a := API{s: s, token: "test", stop: func() {}, ping: func() {}}
	a.routes(m)
	prefix := "/test/api/"
	call := func(method, path string, body io.Reader, contentType string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, prefix+path, body)
		if contentType != "" {
			r.Header.Set("Content-Type", contentType)
		}
		w := httptest.NewRecorder()
		m.ServeHTTP(w, r)
		if w.Code >= 400 {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
		return w
	}
	jsonCall := func(path string, v any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(v)
		return call("POST", path, bytes.NewReader(b), "application/json")
	}
	out := filepath.Join(t.TempDir(), "captures")
	jsonCall("settings", map[string]string{"output": out})
	v := Video{}
	w := call("POST", "import?name=original.mp4", strings.NewReader("sample bytes for range test"), "video/mp4")
	if e = json.Unmarshal(w.Body.Bytes(), &v); e != nil {
		t.Fatal(e)
	}
	if v.Name != "original" {
		t.Fatal(v)
	}
	r := httptest.NewRequest("GET", prefix+"video/"+v.ID, nil)
	r.Header.Set("Range", "bytes=0-5")
	rangeW := httptest.NewRecorder()
	m.ServeHTTP(rangeW, r)
	if rangeW.Code != 206 || rangeW.Body.String() != "sample" {
		t.Fatal(rangeW.Code, rangeW.Body.String())
	}
	jsonCall("rename", map[string]string{"id": v.ID, "name": "Renamed"})
	img := image.NewRGBA(image.Rect(0, 0, 320, 240))
	img.Set(0, 0, color.White)
	var pic bytes.Buffer
	png.Encode(&pic, img)
	call("POST", "capture?name=frame", bytes.NewReader(pic.Bytes()), "image/png")
	call("POST", "capture?name=frame", bytes.NewReader(pic.Bytes()), "image/png")
	for _, n := range []string{"frame.png", "frame-1.png"} {
		f, e := os.Open(filepath.Join(out, n))
		if e != nil {
			t.Fatal(e)
		}
		conf, e := png.DecodeConfig(f)
		f.Close()
		if e != nil || conf.Width != 320 || conf.Height != 240 {
			t.Fatal(conf, e)
		}
	}
	mark := Bookmark{VideoID: v.ID, Title: "Moment", Time: 2.345, Color: "#123456", TextColor: "#ffffff", FontSize: 20, Font: "Georgia"}
	var form bytes.Buffer
	mw := multipart.NewWriter(&form)
	meta, _ := json.Marshal(mark)
	mw.WriteField("meta", string(meta))
	part, _ := mw.CreateFormFile("frame", "frame.png")
	part.Write(pic.Bytes())
	mw.Close()
	w = call("POST", "bookmark", &form, mw.FormDataContentType())
	if e = json.Unmarshal(w.Body.Bytes(), &mark); e != nil {
		t.Fatal(e)
	}
	w = call("GET", "frame/"+mark.ID, nil, "")
	if !bytes.Equal(w.Body.Bytes(), pic.Bytes()) {
		t.Fatal("bookmark PNG mismatch")
	}
	mark.Title = "Edited"
	var edit bytes.Buffer
	ew := multipart.NewWriter(&edit)
	meta, _ = json.Marshal(mark)
	ew.WriteField("meta", string(meta))
	ew.Close()
	call("POST", "bookmark", &edit, ew.FormDataContentType())
	w = call("GET", "export", nil, "")
	z, e := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
	if e != nil || len(z.File) != 2 {
		t.Fatal(e)
	}
	reopened, e := openStore(s.root)
	if e != nil || len(reopened.state.Bookmarks) != 1 || reopened.state.Bookmarks[0].Time != 2.345 || reopened.state.Bookmarks[0].Title != "Edited" || reopened.state.Videos[0].Name != "Renamed" {
		t.Fatal(reopened, e)
	}
	jsonCall("delete-video", map[string]string{"id": v.ID})
	if len(s.state.Videos) != 0 || len(s.state.Bookmarks) != 0 {
		t.Fatal("delete cascade failed")
	}
	if _, e = os.Stat(filepath.Join(s.root, "videos", v.File)); !os.IsNotExist(e) {
		t.Fatal("copy remains")
	}
}
