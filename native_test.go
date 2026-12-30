package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"image"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScaledBGRAPitchAndBoundaries(t *testing.T) {
	p := []byte{1, 2, 3, 0, 4, 5, 6, 0, 99, 99, 99, 99, 7, 8, 9, 0, 10, 11, 12, 0, 99, 99, 99, 99}
	im, e := scaledBGRA(p, 12, 2, 2, 2)
	if e != nil || !bytes.Equal(im.Pix, []byte{3, 2, 1, 255, 6, 5, 4, 255, 9, 8, 7, 255, 12, 11, 10, 255}) {
		t.Fatal(im, e)
	}
	if _, e = scaledBGRA(p[:12], 12, 2, 2, 2); e == nil {
		t.Fatal("short mapped surface")
	}
	im, e = scaledBGRA(p, 12, 2, 2, 1)
	if e != nil || im.Rect != image.Rect(0, 0, 1, 1) {
		t.Fatal(im, e)
	}
	marker(im, 0, 0)
	marker(im, -4, 2)
	marker(im, 10, 10)
}
func TestCaptureLeaseRevocation(t *testing.T) {
	s := &captureSession{requests: make(chan frameRequest), stop: make(chan struct{})}
	done := make(chan error, 1)
	go func() { _, _, e := s.frame(640, false); done <- e }()
	<-s.requests
	s.close()
	s.close()
	select {
	case e := <-done:
		if e != errCaptureClosed {
			t.Fatal(e)
		}
	case <-time.After(time.Second):
		t.Fatal("capture held past STOP")
	}
}
func TestScratchBoundedByJob(t *testing.T) {
	var a, b []byte
	x := partBuffer(&a, 8192)
	y := partBuffer(&a, 2000)
	z := partBuffer(&b, 8192)
	if &x[0] != &y[0] || &x[0] == &z[0] || len(y) != 2000 {
		t.Fatal("buffer isolation")
	}
}

func TestPartNegotiation(t *testing.T) {
	for _, x := range []struct{ in, want int64 }{{0, 2097152}, {524288, 524288}, {2097152, 2097152}, {-1, 0}, {4194304, 0}, {1, 0}} {
		if negotiatedPart(x.in) != x.want {
			t.Fatal(x)
		}
	}
}

func TestSmallPartsRoundTrip(t *testing.T) {
	// Read a multi-part + final partial file via the normal authenticated dispatcher.
	root := shareTestDir(t)
	f := newFileEngine()
	if e := f.approve(root); e != nil {
		t.Fatal(e)
	}
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	defer g.revoke()
	data := bytes.Repeat([]byte{0xce}, (512<<10)+7)
	if e := os.WriteFile(filepath.Join(root, "smallparts.bin"), data, 0600); e != nil {
		t.Fatal(e)
	}
	call := func(route string, v map[string]any) *httptest.ResponseRecorder {
		j, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		r := httptest.NewRequest("POST", "/"+route, bytes.NewReader(j))
		r.Header.Set("X-AirLink-Session", s)
		w := httptest.NewRecorder()
		f.handle(w, r, route, g)
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", route, w.Code, w.Body.String())
		}
		return w
	}
	w := call("files-read-begin", map[string]any{"generation": f.snapshot().generation, "path": []string{"smallparts.bin"}, "partBytes": 524288})
	var o struct {
		ID         string
		ChunkBytes int
	}
	if json.Unmarshal(w.Body.Bytes(), &o) != nil || o.ChunkBytes != 524288 {
		t.Fatal("part negotiation")
	}
	h := sha256.New()
	for off := 0; off < len(data); off += o.ChunkBytes {
		b := call("files-read-part", map[string]any{"id": o.ID, "offset": off}).Body.Bytes()
		end := off + o.ChunkBytes
		if end > len(data) {
			end = len(data)
		}
		if !bytes.Equal(b, data[off:end]) {
			t.Fatal("incorrect part")
		}
		sum := sha256.Sum256(b)
		h.Write(sum[:])
	}
	call("files-read-verify", map[string]any{"id": o.ID, "manifest": hex.EncodeToString(h.Sum(nil))})
	call("files-read-end", map[string]any{"id": o.ID})
}

func TestWatchdogWakesOnPairAndReleases(t *testing.T) {
	g := &guard{enabled: true, execute: func(command) error { return nil }, watchWake: make(chan struct{}, 1)}
	done := make(chan struct{})
	ended := make(chan struct{})
	go func() { g.watchdog(done); close(ended) }()
	defer func() {
		close(done)
		select {
		case <-ended:
		case <-time.After(2 * time.Second):
			t.Error("watchdog did not exit")
		}
	}()
	s, ok := g.pair(g.pairCode())
	if !ok {
		t.Fatal("pair")
	}
	if g.action(s, command{Kind: "drag-start", Seq: 1}) != 200 {
		t.Fatal("drag start")
	}
	g.mu.Lock()
	g.dragUntil = time.Now().Add(-time.Second)
	g.mu.Unlock()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		g.mu.Lock()
		held := g.dragHeld
		g.mu.Unlock()
		if !held {
			g.revoke()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("paired watchdog failed to release")
}
