package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLibraryApprovalSearchAndPreview(t *testing.T) {
	f := newFileEngine()
	one, two := shareTestDir(t), shareTestDir(t)
	for _, dir := range []string{one, two} {
		if err := f.approveFolder(dir, false); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(two, "Nested"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(two, "Nested", "notes.txt"), []byte("<script>example</script>"), 0600); err != nil {
		t.Fatal(err)
	}
	// An active document with an image extension must not be rendered.
	if err := os.WriteFile(filepath.Join(two, "fake.png"), []byte("<svg></svg>"), 0600); err != nil {
		t.Fatal(err)
	}
	roots, primary, _ := f.destinations()
	second := roots[1].Generation
	if len(roots) != 2 || primary.path != one || !f.configureFolder(second, "recordings") {
		t.Fatal("incorrect approval/destination state")
	}
	g := &guard{enabled: true, scoped: true, desktopOK: func() bool { return true }}
	g.setPermissions(permRead)
	s, _ := g.pairPeer(g.pairCode(), "127.0.0.1")
	call := func(route string, target filePath, expected int) *httptest.ResponseRecorder {
		t.Helper()
		body, _ := json.Marshal(target)
		r := httptest.NewRequest("POST", "/"+route, strings.NewReader(string(body)))
		r.Header.Set("X-AirLink-Session", s)
		w := httptest.NewRecorder()
		f.handle(w, r, route, g)
		if w.Code != expected {
			t.Fatalf("%s: %d %s", route, w.Code, w.Body.String())
		}
		return w
	}
	status := call("files-status", filePath{}, 200)
	var config struct{ Recordings uint64 }
	if err := json.Unmarshal(status.Body.Bytes(), &config); err != nil || config.Recordings != second {
		t.Fatal(status.Body.String())
	}
	results := call("files-search", filePath{Generation: second, Query: "NOTE"}, 200)
	if !strings.Contains(results.Body.String(), `"path":["Nested","notes.txt"]`) {
		t.Fatal(results.Body.String())
	}
	w := call("files-preview", filePath{Generation: second, Path: []string{"Nested", "notes.txt"}}, 200)
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "text/plain") {
		t.Fatal(w.Header())
	}
	call("files-preview", filePath{Generation: second, Path: []string{"fake.png"}}, 415)
	g.setPermissions(permUpload)
	s, _ = g.pairPeer(g.pairCode(), "127.0.0.1")
	call("files-search", filePath{Generation: second, Query: "note"}, 403)
	call("files-preview", filePath{Generation: second, Path: []string{"fake.png"}}, 403)
	g.setPermissions(permRead)
	s, _ = g.pairPeer(g.pairCode(), "127.0.0.1")
	f.configureFolder(second, "remove")
	call("files-list", filePath{Generation: second}, 409)
	call("files-list", filePath{Generation: primary.generation}, 200)
}
