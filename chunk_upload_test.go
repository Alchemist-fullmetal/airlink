package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestResumableUpload(t *testing.T) {
	f := newFileEngine()
	root := shareTestDir(t)
	if e := f.approve(root); e != nil {
		t.Fatal(e)
	}
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	defer g.revoke()
	call := func(route, query string, b []byte) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://localhost/"+route+query, bytes.NewReader(b))
		r.Header.Set("X-AirLink-Session", s)
		w := httptest.NewRecorder()
		f.chunkUpload(w, r, route, g)
		return w
	}
	begin, _ := json.Marshal(map[string]any{"generation": f.snapshot().generation, "path": []string{}, "name": "resume.bin", "size": 6})
	w := call("files-chunk-begin", "", begin)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var q struct {
		ID string `json:"id"`
	}
	json.Unmarshal(w.Body.Bytes(), &q)
	if len(q.ID) != 32 {
		t.Fatal(q)
	}
	id, _ := json.Marshal(q)
	params := func(n string) string { return "?" + url.Values{"id": {q.ID}, "offset": {n}}.Encode() }
	if w = call("files-chunk-write", params("0"), []byte("abc")); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w = call("files-chunk-write", params("0"), []byte("abc")); w.Code != 409 {
		t.Fatal(w.Code)
	}
	if w = call("files-chunk-status", "", id); w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte(`"offset":3`)) {
		t.Fatal(w.Code, w.Body.String())
	}
	if w = call("files-chunk-finish", "", id); w.Code != 409 {
		t.Fatal(w.Code)
	}
	if w = call("files-chunk-write", params("3"), []byte("def")); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w = call("files-chunk-finish", "", id); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	data, e := os.ReadFile(filepath.Join(root, "resume.bin"))
	if e != nil || string(data) != "abcdef" {
		t.Fatal(e, string(data))
	}
	if w = call("files-chunk-status", "", id); w.Code != 404 {
		t.Fatal(w.Code)
	}
	if w = call("files-chunk-begin", "", begin); w.Code != 409 {
		t.Fatal(w.Code)
	}
}
