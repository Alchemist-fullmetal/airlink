package main

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"net/http"
	"time"
)

// Protected by captureSlot across encode and response write, never concurrently reused.
var jpegScratch bytes.Buffer

func resetJPEG(b *bytes.Buffer) {
	p := b.Bytes()
	// Erase all retained capacity so a session never inherits earlier frame bytes.
	for i := range p[:cap(p)] {
		p[:cap(p)][i] = 0
	}
	if b.Cap() > 4<<20 {
		*b = bytes.Buffer{}
	} else {
		b.Reset()
	}
}

var captureSlot = make(chan struct{}, 1)

func (g *guard) desktopRoute(w http.ResponseWriter, r *http.Request, route, s string) {
	if !g.allowed(s, permDesktop) {
		w.WriteHeader(403)
		return
	}
	type options struct {
		Width     int  `json:"width"`
		Quality   int  `json:"quality"`
		Unchanged bool `json:"unchanged,omitempty"`
	}
	var q options
	if !decode(w, r, &q) {
		w.WriteHeader(400)
		return
	}
	g.mu.Lock()
	if !g.active(s) || !g.allowsLocked(permDesktop) {
		g.mu.Unlock()
		w.WriteHeader(403)
		return
	}
	switch route {
	case "desktop-monitors":
		g.mu.Unlock()
		fileJSON(w, []map[string]string{{"id": "primary", "name": "Primary display"}})
		return
	case "desktop-start":
		g.desktopEpoch++
		g.capture.close()
		g.capture = newCaptureSession()
		capFPS := 10
		if g.capture != nil {
			capFPS = 30
		}
		g.desktopStreaming = true
		fmt.Println("AirLink: Desktop viewing started. Type STOP to revoke.")
		g.desktopFrameAt = time.Time{}
		g.mu.Unlock()
		fileJSON(w, map[string]any{"ok": true, "maxFPS": capFPS})
		return
	case "desktop-stop":
		g.desktopEpoch++
		g.capture.close()
		g.capture = nil
		g.desktopStreaming = false
		fmt.Println("AirLink: Desktop viewing stopped.")
		g.releaseDragLocked()
		g.mu.Unlock()
		fileJSON(w, map[string]bool{"ok": true})
		return
	}
	if !g.desktopStreaming {
		g.mu.Unlock()
		w.WriteHeader(403)
		return
	}
	if q.Width < 320 || q.Width > 1920 || q.Quality < 30 || q.Quality > 85 {
		g.mu.Unlock()
		w.WriteHeader(400)
		return
	}
	lease := g.capture
	minInterval := 90 * time.Millisecond
	if lease != nil {
		minInterval = 30 * time.Millisecond
	}
	if time.Since(g.desktopFrameAt) < minInterval {
		g.mu.Unlock()
		w.WriteHeader(429)
		return
	}
	epoch := g.desktopEpoch
	select {
	case captureSlot <- struct{}{}:
		g.desktopFrameAt = time.Now()
		g.mu.Unlock()
		defer func() { <-captureSlot }()
	default:
		g.mu.Unlock()
		w.WriteHeader(429)
		return
	}
	captureAt := time.Now()
	im, engine, err := lease.frame(q.Width, q.Unchanged)
	captureMS := time.Since(captureAt).Milliseconds()
	if err == errNoChange || err == errReadbackBusy {
		g.mu.Lock()
		ok := g.active(s) && g.allowsLocked(permDesktop) && g.desktopStreaming && g.desktopEpoch == epoch
		g.mu.Unlock()
		if !ok || !unlocked() {
			w.WriteHeader(403)
			return
		}
		w.Header().Set("X-AirLink-Capture", engine)
		w.WriteHeader(204)
		return
	}
	if err == errProtected || err == errCaptureClosed {
		w.WriteHeader(403)
		return
	}
	if err != nil {
		w.WriteHeader(503)
		return
	}
	encodedAt := time.Now()
	b := &jpegScratch
	defer resetJPEG(b)
	if jpeg.Encode(b, im, &jpeg.Options{Quality: q.Quality}) != nil {
		w.WriteHeader(503)
		return
	}
	g.mu.Lock()
	ok := g.active(s) && g.allowsLocked(permDesktop) && g.desktopStreaming && g.desktopEpoch == epoch && r.Context().Err() == nil
	g.mu.Unlock()
	if !ok || !unlocked() {
		w.WriteHeader(403)
		return
	}
	w.Header().Set("X-AirLink-Capture", engine)
	w.Header().Set("X-AirLink-Capture-Ms", fmt.Sprint(captureMS))
	w.Header().Set("X-AirLink-Encode-Ms", fmt.Sprint(time.Since(encodedAt).Milliseconds()))
	w.Header().Set("Content-Type", "image/jpeg")
	w.Write(b.Bytes())
}
