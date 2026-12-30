package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

// Only the category leaves this function. Never serialize process metadata.
func classifyForegroundExe(name string) string {
	i := strings.LastIndexAny(name, "/\\")
	switch strings.ToLower(name[i+1:]) {
	case "powerpnt.exe", "soffice.bin":
		return "presentation"
	case "vlc.exe", "mpv.exe", "spotify.exe", "wmplayer.exe":
		return "media"
	case "code.exe", "devenv.exe", "pycharm64.exe", "idea64.exe", "notepad++.exe", "notepad.exe":
		return "editor"
	case "windowsterminal.exe", "wt.exe", "powershell.exe", "pwsh.exe", "cmd.exe":
		return "terminal"
	case "explorer.exe":
		return "explorer"
	case "chrome.exe", "msedge.exe", "firefox.exe", "brave.exe", "opera.exe":
		return "browser"
	}
	return "other"
}

// Outer router already checks TLS, exact origin/host, peer, verb and content type.
// No implicit permission even in legacy/unscoped guards. Recheck after OS I/O.
func (g *guard) contextStatus(w http.ResponseWriter, s, peer string, read func() (string, error)) {
	allowed := func() bool {
		g.mu.Lock()
		defer g.mu.Unlock()
		return g.desktopOK != nil && g.scoped && g.peer == peer && g.sessionPermissions&permContext != 0 && g.active(s)
	}
	if !allowed() {
		w.WriteHeader(403)
		return
	}
	cat, err := read()
	if !allowed() {
		w.WriteHeader(403)
		return
	}
	switch cat {
	case "presentation", "media", "editor", "terminal", "explorer", "browser", "other":
	default:
		cat = "other"
	}
	if err != nil {
		cat = "other"
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(struct {
		Category string `json:"category"`
	}{cat})
}
