package main

import (
	"bytes"
	"net/http/httptest"
	"testing"
)

func TestDesktopPermissionAndRevocation(t *testing.T) {
	g := &guard{enabled: true, scoped: true, desktopOK: func() bool { return true }, execute: func(command) error { return nil }}
	g.setPermissions(permMouse)
	s, _ := g.pairPeer(g.pairCode(), "127.0.0.1")
	call := func(route string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/"+route, bytes.NewBufferString("{}"))
		w := httptest.NewRecorder()
		g.desktopRoute(w, r, route, s)
		return w
	}
	if w := call("desktop-start"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if code := g.action(s, command{Kind: "absolute", DX: 32768, DY: 32768, Seq: 1}); code != 403 {
		t.Fatal(code)
	}
	g.setPermissions(permDesktop | permMouse)
	s, _ = g.pairPeer(g.pairCode(), "127.0.0.1")
	if c := g.action(s, command{Kind: "absolute", DX: 10, DY: 10, Seq: 1}); c != 403 {
		t.Fatal(c)
	}
	if w := call("desktop-start"); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if c := g.action(s, command{Kind: "absolute", DX: 65535, DY: 0, Seq: 2}); c != 200 {
		t.Fatal(c)
	}
	if c := g.action(s, command{Kind: "absolute", DX: 65536, DY: 0, Seq: 3}); c != 400 {
		t.Fatal(c)
	}
	if w := call("desktop-stop"); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if c := g.action(s, command{Kind: "absolute", DX: 10, DY: 10, Seq: 4}); c != 403 {
		t.Fatal(c)
	}
	g.revoke()
	if w := call("desktop-start"); w.Code != 403 {
		t.Fatal(w.Code)
	}
}
func TestNewSystemPermissionBoundary(t *testing.T) {
	g := &guard{enabled: true, scoped: true, desktopOK: func() bool { return true }, execute: func(command) error { return nil }}
	g.setPermissions(permMouse)
	s, _ := g.pairPeer(g.pairCode(), "127.0.0.1")
	for _, v := range []struct {
		route, body string
		code        int
	}{{"system-status", "{}", 403}, {"system-action", `{"action":"shutdown"}`, 403}, {"system-action", `{"action":"launch","app":"cmd"}`, 400}, {"system-action", `{"action":"arbitrary"}`, 400}, {"system-action", `{"action":"sleep","extra":true}`, 400}} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/"+v.route, bytes.NewBufferString(v.body))
		g.systemRoute(w, r, v.route, s)
		if w.Code != v.code {
			t.Fatalf("%s %s got %d", v.route, v.body, w.Code)
		}
	}
}
