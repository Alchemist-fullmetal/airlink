package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileEngine(t *testing.T) {
	root := shareTestDir(t)
	other := shareTestDir(t)
	if err := os.Mkdir(filepath.Join(root, "Projects"), 0700); err != nil {
		t.Fatal(err)
	}
	data := bytes.Repeat([]byte("AirLink\x00\xff"), 10000)
	os.WriteFile(filepath.Join(root, "Projects", "report.bin"), data, 0600)
	os.WriteFile(filepath.Join(other, "secret.txt"), []byte("secret"), 0600)
	os.Symlink(other, filepath.Join(root, "escape"))
	f := newFileEngine()
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	call := func(route, query string, b []byte, session string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "http://localhost/"+route+query, bytes.NewReader(b))
		req.Header.Set("X-AirLink-Session", session)
		w := httptest.NewRecorder()
		f.handle(w, req, route, g)
		return w
	}
	path := func(parts ...string) []byte {
		b, _ := json.Marshal(filePath{Path: parts, Generation: f.snapshot().generation})
		return b
	}
	check := func(w *httptest.ResponseRecorder, status int) {
		t.Helper()
		if w.Code != status {
			t.Fatalf("want %d got %d %s", status, w.Code, w.Body.String())
		}
	}
	check(call("files-status", "", []byte("{}"), "wrong"), 403)
	check(call("files-list", "", path(), s), 409)
	if err := f.approve(root); err != nil {
		t.Fatal(err)
	}
	w := call("files-list", "", path(), s)
	check(w, 200)
	if !strings.Contains(w.Body.String(), "Projects") || strings.Contains(w.Body.String(), "escape") {
		t.Fatal(w.Body.String())
	}
	w = call("files-download", "", path("Projects", "report.bin"), s)
	check(w, 200)
	if !bytes.Equal(w.Body.Bytes(), data) {
		t.Fatal("download corrupted")
	}
	for _, v := range []string{"..", "../secret.txt", "escape", "C:", "report.bin:stream", "NUL", "CON.txt", "file.", ".hidden"} {
		check(call("files-list", "", path(v), s), 404)
	}
	check(call("files-download", "", path("escape", "secret.txt"), s), 404)
	target := func(name string, parts ...string) string {
		return "?" + url.Values{"target": {string(path(parts...))}, "name": {name}}.Encode()
	}
	up := bytes.Repeat([]byte{0, 2, 255, 64}, 70000)
	receipt := call("files-upload", target("phone photo.bin", "Projects"), up, s)
	check(receipt, 200)
	var saved struct {
		Ok       bool   `json:"ok"`
		Bytes    int64  `json:"bytes"`
		Location string `json:"location"`
	}
	if err := json.Unmarshal(receipt.Body.Bytes(), &saved); err != nil || !saved.Ok || saved.Bytes != int64(len(up)) || saved.Location != filepath.Join(root, "Projects", "phone photo.bin") {
		t.Fatalf("invalid receipt: %+v %v", saved, err)
	}
	var listing struct {
		Location string `json:"location"`
	}
	if err := json.Unmarshal(call("files-list", "", path("Projects"), s).Body.Bytes(), &listing); err != nil || listing.Location != filepath.Join(root, "Projects") {
		t.Fatalf("incorrect folder location: %+v %v", listing, err)
	}
	got, e := os.ReadFile(filepath.Join(root, "Projects", "phone photo.bin"))
	if e != nil || !bytes.Equal(got, up) {
		t.Fatal("upload corrupted", e)
	}
	check(call("files-upload", target("phone photo.bin", "Projects"), []byte("overwrite"), s), 409)
	got, _ = os.ReadFile(filepath.Join(root, "Projects", "phone photo.bin"))
	if !bytes.Equal(got, up) {
		t.Fatal("overwritten")
	}
	check(call("files-upload", target("../escape"), []byte("oops"), s), 400)
	check(call("files-upload", target("zero.txt"), nil, s), 200)
	if i, e := os.Stat(filepath.Join(root, "zero.txt")); e != nil || i.Size() != 0 {
		t.Fatal("zero byte", e)
	}
	req := httptest.NewRequest("POST", "http://localhost/files-upload"+target("incomplete.bin"), bytes.NewReader([]byte("short")))
	req.ContentLength = 100
	req.Header.Set("X-AirLink-Session", s)
	w = httptest.NewRecorder()
	f.handle(w, req, "files-upload", g)
	check(w, 400)
	if _, e = os.Stat(filepath.Join(root, "incomplete.bin")); !os.IsNotExist(e) {
		t.Fatal("partial file published")
	}
	matches, _ := filepath.Glob(filepath.Join(root, ".airlink-upload-*"))
	if len(matches) != 0 {
		t.Fatal("temp leak")
	}
	req = httptest.NewRequest("POST", "http://localhost/files-upload"+target("large.bin"), bytes.NewReader(nil))
	req.ContentLength = maxFileBytes + 1
	req.Header.Set("X-AirLink-Session", s)
	w = httptest.NewRecorder()
	f.handle(w, req, "files-upload", g)
	check(w, 413)
	old := path()
	if err := f.approve(other); err != nil {
		t.Fatal(err)
	}
	check(call("files-list", "", old, s), 409)
	f.disable()
	check(call("files-list", "", path(), s), 409)
	g.revoke()
	check(call("files-status", "", nil, s), 403)
}

func shareTestDir(t *testing.T) string {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	d, err := os.MkdirTemp(home, "AirLink-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(d) })
	return d
}
