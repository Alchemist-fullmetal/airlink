package main

import (
	"net/http"
	"time"
)

func (g *guard) systemRoute(w http.ResponseWriter, r *http.Request, route, s string) {
	if route == "system-status" {
		if !g.allowed(s, permMonitor) {
			w.WriteHeader(403)
			return
		}
		var q struct{}
		if !decode(w, r, &q) {
			w.WriteHeader(400)
			return
		}
		data := hostMetrics()
		if !g.allowed(s, permMonitor) {
			w.WriteHeader(403)
			return
		}
		fileJSON(w, data)
		return
	}
	var q struct {
		Action string `json:"action"`
		App    string `json:"app,omitempty"`
	}
	if !decode(w, r, &q) {
		w.WriteHeader(400)
		return
	}
	var required permission
	switch q.Action {
	case "lock", "sleep", "restart", "shutdown", "display-off":
		required = permSystem
	case "launch":
		required = permApps
	default:
		w.WriteHeader(400)
		return
	}
	if q.Action == "launch" && q.App != "explorer" && q.App != "notepad" && q.App != "calculator" {
		w.WriteHeader(400)
		return
	}
	g.mu.Lock()
	if !g.active(s) || !g.allowsLocked(required) {
		g.mu.Unlock()
		w.WriteHeader(403)
		return
	}
	if time.Since(g.lastSystemAction) < 2*time.Second {
		g.mu.Unlock()
		w.WriteHeader(429)
		return
	}
	g.lastSystemAction = time.Now()
	if q.Action == "lock" {
		err := hostSystemAction("lock", "")
		if err == nil {
			g.session = ""
			g.code = ""
			g.invalidateLocked()
		}
		g.mu.Unlock()
		if err != nil {
			fileError(w, 503, "Windows did not accept lock.")
			return
		}
		fileJSON(w, map[string]bool{"ok": true})
		return
	}
	g.mu.Unlock()
	if err := hostSystemAction(q.Action, q.App); err != nil {
		fileError(w, 503, "Windows did not accept this operation.")
		return
	}
	if q.Action == "sleep" || q.Action == "restart" || q.Action == "shutdown" {
		g.mu.Lock()
		if equal(s, g.session) {
			g.session = ""
			g.code = ""
			g.invalidateLocked()
		}
		g.mu.Unlock()
	}
	fileJSON(w, map[string]bool{"ok": true})
}
