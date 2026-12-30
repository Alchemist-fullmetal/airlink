package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestContextClassify(t *testing.T) {
	for group, list := range map[string]string{"editor": "Code.EXE devenv.exe pycharm64.exe idea64.exe notepad++.exe notepad.exe", "terminal": "windowsterminal.exe wt.exe powershell.exe pwsh.exe cmd.exe", "browser": "chrome.exe msedge.exe firefox.exe brave.exe opera.exe", "explorer": "explorer.exe", "presentation": "powerpnt.exe soffice.bin", "media": "vlc.exe mpv.exe spotify.exe wmplayer.exe", "other": "etc.exe an_explorer.exe"} {
		for _, name := range strings.Fields(list) {
			if got := classifyForegroundExe("C:\\Tools\\" + name); got != group {
				t.Fatalf("%s: %s", name, got)
			}
		}
	}
	if classifyForegroundExe("") != "other" {
		t.Fatal("empty")
	}
}
func TestContextRoute(t *testing.T) {
	unlocked := true
	g := &guard{enabled: true, scoped: true, session: "fixture", peer: "127.0.0.1", last: time.Now(), expires: time.Now().Add(time.Minute), desktopOK: func() bool { return unlocked }}
	call := func(peer string, status int, want string, read func() (string, error)) {
		t.Helper()
		w := httptest.NewRecorder()
		g.contextStatus(w, "fixture", peer, read)
		if w.Code != status || strings.TrimSpace(w.Body.String()) != want {
			t.Fatalf("status %d body %q", w.Code, w.Body.String())
		}
	}
	no := func() (string, error) { t.Fatal("read without permission"); return "", nil }
	call(g.peer, 403, "", no)
	g.sessionPermissions = permContext
	unlocked = false
	call(g.peer, 403, "", no)
	unlocked = true
	call("other", 403, "", no)
	call(g.peer, 200, `{"category":"editor"}`, func() (string, error) { return "editor", nil })
	call(g.peer, 200, `{"category":"other"}`, func() (string, error) { return "private-path", nil })
	call(g.peer, 403, "", func() (string, error) { g.revoke(); return "editor", nil })
}

func TestContextPermissionSelection(t *testing.T) {
	p, ok := parsePermissions("11")
	if !ok || p != permContext || permContext != 1<<10 || permAll&p == 0 {
		t.Fatal("context menu numbering")
	}
	old, _ := parsePermissions("1 2 3 4 5 6 7 8 9 10")
	if old&permContext != 0 {
		t.Fatal("legacy scope acquired context")
	}
	g := &guard{enabled: true, scoped: true, permissions: old, desktopOK: func() bool { return true }}
	code := g.pairCode()
	s, ok := g.pairPeer(code, "127.0.0.1")
	if !ok || g.granted(s)["context"] {
		t.Fatal("pair scope")
	}
	g.setPermissions(p)
	if g.authorized(s) {
		t.Fatal("capability changes must revoke old session")
	}
}
