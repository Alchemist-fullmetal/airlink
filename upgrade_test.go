package main

import (
	"bufio"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLockShortcutRevokesSession(t *testing.T) {
	calls := 0
	g := &guard{enabled: true, scoped: true, desktopOK: func() bool { return true }, execute: func(c command) error { calls++; return nil }}
	g.setPermissions(permMouse)
	s, _ := g.pairPeer(g.pairCode(), "127.0.0.1")
	c := command{Kind: "key", Key: "l", Mods: []string{"win"}, Seq: 1}
	if g.action(s, c) != 403 || calls != 0 {
		t.Fatal("mouse-only lock accepted")
	}
	g.setPermissions(permKeyboard)
	s, _ = g.pairPeer(g.pairCode(), "127.0.0.1")
	if g.action(s, c) != 200 || calls != 1 || g.authorized(s) {
		t.Fatal("lock must immediately revoke")
	}
	if g.action(s, command{Kind: "key", Key: "f4", Mods: []string{"alt"}, Seq: 2}) != 403 {
		t.Fatal("old session survived lock")
	}
}

func TestCreateAndCopyScopes(t *testing.T) {
	f := newFileEngine()
	a, b := shareTestDir(t), shareTestDir(t)
	if e := f.approveFolder(a, false); e != nil {
		t.Fatal(e)
	}
	if e := f.approveFolder(b, false); e != nil {
		t.Fatal(e)
	}
	roots, _, _ := f.destinations()
	from, to := roots[0].Generation, roots[1].Generation
	if e := os.WriteFile(filepath.Join(a, "test.txt"), []byte("original"), 0600); e != nil {
		t.Fatal(e)
	}
	g := &guard{enabled: true, scoped: true, desktopOK: func() bool { return true }}
	g.setPermissions(permRead | permUpload)
	s, _ := g.pairPeer(g.pairCode(), "127.0.0.1")
	call := func(route string, q manageRequest, expect int) {
		t.Helper()
		body, _ := json.Marshal(q)
		r := httptest.NewRequest("POST", "/"+route, strings.NewReader(string(body)))
		r.Header.Set("X-AirLink-Session", s)
		w := httptest.NewRecorder()
		f.handle(w, r, route, g)
		if w.Code != expect {
			t.Fatalf("%s: got %d expected %d: %s", route, w.Code, expect, w.Body.String())
		}
	}
	mkdir := manageRequest{Generation: to, Name: "New"}
	copyReq := manageRequest{Generation: from, Path: []string{"test.txt"}, Name: "copied.txt", Target: to, Destination: []string{"New"}}
	call("files-mkdir", mkdir, 403)
	call("files-copy", copyReq, 403)
	g.setPermissions(permManage | permUpload)
	s, _ = g.pairPeer(g.pairCode(), "127.0.0.1")
	call("files-mkdir", mkdir, 200)
	call("files-copy", copyReq, 403)
	g.setPermissions(permManage | permUpload | permRead)
	s, _ = g.pairPeer(g.pairCode(), "127.0.0.1")
	call("files-mkdir", mkdir, 409)
	call("files-copy", copyReq, 200)
	call("files-copy", copyReq, 409)
	data, e := os.ReadFile(filepath.Join(b, "New", "copied.txt"))
	if e != nil || string(data) != "original" {
		t.Fatal("copy content mismatch")
	}
	if _, e := os.Stat(filepath.Join(a, "test.txt")); e != nil {
		t.Fatal("source not preserved")
	}
	bad := copyReq
	bad.Destination = []string{".."}
	call("files-copy", bad, 404)
	bad = copyReq
	bad.Name = "../escape"
	call("files-copy", bad, 400)
	f.configureFolder(to, "remove")
	call("files-copy", copyReq, 403)
}
func TestWorkspaceAndStopPrompt(t *testing.T) {
	f := newFileEngine()
	home := shareTestDir(t)
	if e := f.approveWorkspace(home); e != nil {
		t.Fatal(e)
	}
	roots, primary, recording := f.destinations()
	if len(roots) != 3 || filepath.Base(primary.path) != "Received" || recording == 0 {
		t.Fatal("workspace defaults")
	}
	for _, input := range []string{"STOP\n", "2\nstop\n", "3\nSTOP\n", "6\nSTOP\n"} {
		called := false
		manageFolders(bufio.NewReader(strings.NewReader(input)), f, nil, func() { called = true })
		if !called {
			t.Fatalf("STOP missed: %q", input)
		}
	}
}
