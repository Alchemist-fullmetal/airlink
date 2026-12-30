package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"image"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// Driver-free model checks, not claims about a physical GPU.
func TestReadbackRingTransitions(t *testing.T) {
	var q readbackQueue
	a, _, old := q.submit()
	if old || !q.pending {
		t.Fatal("cold")
	}
	b, prior, old := q.submit()
	if !old || a != prior || a == b {
		t.Fatal("ping-pong")
	}
	q.consume(a)
	if !q.pending {
		t.Fatal("destroyed newest")
	}
	q.consume(b)
	if q.pending {
		t.Fatal("static frame delivered twice")
	}
	q.submit()
	q.mask()
	if q.pending || !q.protected {
		t.Fatal("pending protected frame")
	}
	_, _, old = q.submit()
	if old || q.protected {
		t.Fatal("new clean acquisition")
	}
}
func TestReuseAndScrub(t *testing.T) {
	src := []byte{1, 2, 3, 0, 4, 5, 6, 0}
	x, _ := scaledBGRAInto(nil, src, 8, 2, 1, 2)
	y, e := scaledBGRAInto(x, src, 8, 2, 1, 2)
	if e != nil || x != y || x.Rect != image.Rect(0, 0, 2, 1) {
		t.Fatal("not reused")
	}
	var out bytes.Buffer
	out.Write(bytes.Repeat([]byte{17}, 8000))
	old := out.Bytes()
	resetJPEG(&out)
	if out.Len() != 0 || !bytes.Equal(old, make([]byte, len(old))) {
		t.Fatal("retained image")
	}
}
func TestBulkHashBoundaries(t *testing.T) {
	for _, n := range []int{0, 1, 262143, 262144, 262145, 524288, 2097152} {
		b := bytes.Repeat([]byte{byte(n % 253)}, n)
		if bulkDigest(b) != sha256.Sum256(b) {
			t.Fatal(n)
		}
	}
}
func TestReceiptConcurrentRevocation(t *testing.T) {
	f := newFileEngine()
	if e := f.approve(shareTestDir(t)); e != nil {
		t.Fatal(e)
	}
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	j := &chunkJob{id: secret(16), session: s, root: f.snapshot()}
	storeReceipt(j, "part-manifest", map[string]any{"ok": true})
	for _, bad := range []struct{ s, m string }{{s, "wrong"}, {"other", "part-manifest"}} {
		if data, ok := lookupReceipt(j.id, bad.s, bad.m, f, g); ok || data != nil {
			t.Fatal("receipt outside scope")
		}
	}
	var wg sync.WaitGroup
	gate := make(chan struct{})
	done := make(chan struct{})
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-gate
			lookupReceipt(j.id, s, "part-manifest", f, g)
			<-done
			if d, ok := lookupReceipt(j.id, s, "part-manifest", f, g); ok || d != nil {
				t.Error("receipt after revoke")
			}
		}()
	}
	close(gate)
	g.revoke()
	close(done)
	wg.Wait()
	receipts.Lock()
	delete(receipts.m, j.id)
	receipts.Unlock()
}
func BenchmarkReusableScale720(b *testing.B) {
	src := make([]byte, 1920*1080*4)
	var dst *image.RGBA
	for i := 0; i < b.N; i++ {
		dst, _ = scaledBGRAInto(dst, src, 1920*4, 1920, 1080, 1280)
	}
}

// Paired steady-state variants: baseline's allocation-per-frame vs candidate
// reuse, in the same executable, on identical 1080p BGRA synthetic input.
func BenchmarkScalePair(b *testing.B) {
	src := make([]byte, 1920*1080*4)
	for _, reuse := range []bool{false, true} {
		name := "baseline-new"
		if reuse {
			name = "candidate-reuse"
		}
		b.Run(name, func(b *testing.B) {
			var dst *image.RGBA
			dst, _ = scaledBGRAInto(nil, src, 1920*4, 1920, 1080, 1280)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if !reuse {
					dst = nil
				}
				dst, _ = scaledBGRAInto(dst, src, 1920*4, 1920, 1080, 1280)
			}
		})
	}
}
func TestAssetAliasesAndAllowlist(t *testing.T) {
	for name := range publicAssets {
		n := name
		if n == "" {
			n = "index.html"
		}
		if len(webFile(n)) == 0 {
			t.Fatal(name)
		}
	}
	for _, pair := range [][2]string{{"react.js", "sculpt/vendor/react.min.js"}, {"react-dom.js", "sculpt/vendor/react-dom.min.js"}} {
		if !bytes.Equal(webFile(pair[0]), webFile(pair[1])) {
			t.Fatal("alias differs", pair)
		}
		if _, e := webFS.ReadFile("web/" + pair[0]); e == nil {
			t.Fatal("duplicate embedded asset", pair[0])
		}
	}
}

// A transport interruption after the header is accepted must leave the job
// resumable at the previous offset, with no user-visible published partial file.
func TestIncompleteBodyResume081(t *testing.T) {
	root := shareTestDir(t)
	f := newFileEngine()
	if e := f.approve(root); e != nil {
		t.Fatal(e)
	}
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	defer g.revoke()
	call := func(route string, b []byte, query string, size int64, digest string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/"+route+query, bytes.NewReader(b))
		req.Header.Set("X-AirLink-Session", s)
		req.Header.Set("X-AirLink-Chunk-SHA256", digest)
		if size >= 0 {
			req.ContentLength = size
		}
		w := httptest.NewRecorder()
		f.chunkUpload(w, req, route, g)
		return w
	}
	js := func(x any) []byte {
		b, e := json.Marshal(x)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	w := call("files-chunk-begin", js(map[string]any{"name": "resume.bin", "generation": f.snapshot().generation, "size": 8, "verify": true}), "", -1, "")
	var begin struct{ ID string }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &begin) != nil || len(begin.ID) != 32 {
		t.Fatal("begin", w.Code)
	}
	payload := []byte("12345678")
	query := "?id=" + begin.ID + "&offset=0"
	if w = call("files-chunk-write", payload[:3], query, 8, hhex(payload)); w.Code != 400 {
		t.Fatal("short request", w.Code)
	}
	if _, e := os.Stat(filepath.Join(root, "resume.bin")); !os.IsNotExist(e) {
		t.Fatal("partial published")
	}
	w = call("files-chunk-status", js(map[string]string{"id": begin.ID}), "", -1, "")
	var st struct{ Offset int64 }
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &st) != nil || st.Offset != 0 {
		t.Fatal("unexpected offset")
	}
	if w = call("files-chunk-write", payload, query, 8, hhex(payload)); w.Code != 200 {
		t.Fatal("retry", w.Code)
	}
	part := sha256.Sum256(payload)
	m := hhex(part[:])
	if w = call("files-chunk-finish", js(map[string]string{"id": begin.ID, "manifest": m}), "", -1, ""); w.Code != 200 {
		t.Fatal("finish", w.Code)
	}
	stored, e := os.ReadFile(filepath.Join(root, "resume.bin"))
	if e != nil || !bytes.Equal(stored, payload) {
		t.Fatal("wrong saved file")
	}
}

// Exercise the handler, not OS input: deterministic STOP while a fake native
// owner has dequeued a frame but has not yet returned it.
func TestRevokedFrameRelease081(t *testing.T) {
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	lease := &captureSession{requests: make(chan frameRequest), stop: make(chan struct{})}
	g.mu.Lock()
	g.desktopStreaming = true
	g.capture = lease
	g.desktopEpoch++
	g.mu.Unlock()
	req := httptest.NewRequest("POST", "/desktop-frame", bytes.NewBufferString(`{"width":640,"quality":60}`))
	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { g.desktopRoute(w, req, "desktop-frame", s); close(done) }()
	var q frameRequest
	select {
	case q = <-lease.requests:
	case <-time.After(3 * time.Second):
		t.Fatal("capture not admitted")
	}
	g.revoke()
	q.out <- frameResult{image.NewRGBA(image.Rect(0, 0, 2, 2)), "dxgi", nil}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("frame release blocked")
	}
	if w.Code != 403 || w.Body.Len() != 0 {
		t.Fatal("post-revocation frame", w.Code, w.Body.Len())
	}
}
func TestRotatedNativeAdmission081(t *testing.T) {
	for _, sz := range [][2]int{{1920, 1080}, {1080, 1920}, {2560, 1440}} {
		for rot := uint32(0); rot <= 4; rot++ {
			if got := nativeOutputEligible(true, rot, 0, 0, sz[0], sz[1], sz[0], sz[1]); got != (rot == 1) {
				t.Fatal(sz, rot, got)
			}
		}
	}
	if nativeOutputEligible(false, 1, 0, 0, 1920, 1080, 1920, 1080) || nativeOutputEligible(true, 1, -1920, 0, 0, 1080, 1920, 1080) {
		t.Fatal("non-primary or detached")
	}
}
