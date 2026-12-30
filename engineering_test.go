package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func hhex(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }
func TestVerifiedTransferRoundTrip(t *testing.T) {
	root := shareTestDir(t)
	f := newFileEngine()
	if e := f.approve(root); e != nil {
		t.Fatal(e)
	}
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	defer g.revoke()
	var id, manifest string
	call := func(route string, body any, off int64, head string, code int) *httptest.ResponseRecorder {
		t.Helper()
		url := "/" + route
		var b []byte
		if x, ok := body.([]byte); ok {
			b = x
			url += fmt.Sprintf("?id=%s&offset=%d", id, off)
		} else {
			b, _ = json.Marshal(body)
		}
		r := httptest.NewRequest("POST", url, bytes.NewReader(b))
		r.Header.Set("X-AirLink-Session", s)
		r.Header.Set("X-AirLink-Chunk-SHA256", head)
		w := httptest.NewRecorder()
		if route[:11] == "files-chunk" {
			f.chunkUpload(w, r, route, g)
		} else {
			f.handle(w, r, route, g)
		}
		if w.Code != code {
			t.Fatalf("%s want %d got %d: %s", route, code, w.Code, w.Body.String())
		}
		return w
	}
	obj := func(w *httptest.ResponseRecorder) map[string]any {
		var d map[string]any
		if e := json.Unmarshal(w.Body.Bytes(), &d); e != nil {
			t.Fatal(e)
		}
		return d
	}
	all := bytes.Repeat([]byte("x"), int(chunkBytes)+39)
	copy(all[len(all)-5:], []byte("hello"))
	p := map[string]any{"generation": f.snapshot().generation, "path": []string{"file.bin"}}
	id = obj(call("files-chunk-begin", map[string]any{"generation": f.snapshot().generation, "path": []string{}, "name": "file.bin", "size": len(all), "verify": true}, 0, "", 200))["id"].(string)
	a, b := all[:chunkBytes], all[chunkBytes:]
	call("files-chunk-write", a, 0, hhex(b), 422)
	call("files-chunk-write", a, 0, hhex(a), 200)
	st := obj(call("files-chunk-status", map[string]string{"id": id}, 0, "", 200))
	if int(st["offset"].(float64)) != len(a) {
		t.Fatal(st)
	}
	call("files-chunk-write", b, chunkBytes, hhex(b), 200)
	call("files-chunk-finish", map[string]string{"id": id, "manifest": hhex(nil)}, 0, "", 422)
	if _, e := os.Stat(filepath.Join(root, "file.bin")); !os.IsNotExist(e) {
		t.Fatal("partial file published")
	}
	ha, hb := sha256.Sum256(a), sha256.Sum256(b)
	manifest = hhex(append(ha[:], hb[:]...))
	finish := map[string]string{"id": id, "manifest": manifest}
	for i := 0; i < 2; i++ {
		d := obj(call("files-chunk-finish", finish, 0, "", 200))
		if d["sha256"] != hhex(all) || d["manifest"] != manifest {
			t.Fatal("receipt mismatch")
		}
	}
	id = obj(call("files-read-begin", p, 0, "", 200))["id"].(string)
	for _, e := range []struct {
		off int64
		b   []byte
	}{{0, a}, {0, a}, {chunkBytes, b}} {
		w := call("files-read-part", map[string]any{"id": id, "offset": e.off}, 0, "", 200)
		if w.Header().Get("X-AirLink-Chunk-SHA256") != hhex(e.b) || !bytes.Equal(w.Body.Bytes(), e.b) {
			t.Fatal("range mismatch")
		}
	}
	call("files-read-verify", map[string]string{"id": id, "manifest": manifest}, 0, "", 200)
	call("files-read-end", map[string]string{"id": id}, 0, "", 200)
	call("files-read-part", map[string]string{"id": id}, 0, "", 404)
	// Re-open, then edit the approved file. Discard the job rather than delivering mixed versions.
	id = obj(call("files-read-begin", p, 0, "", 200))["id"].(string)
	os.WriteFile(filepath.Join(root, "file.bin"), []byte("replacement"), 0600)
	call("files-read-part", map[string]string{"id": id}, 0, "", 409)
	// A real sparse file above the historical cap: verify its tail without allocating the full object.
	large := filepath.Join(root, "file.bin")
	if e := os.Truncate(large, 129<<20); e != nil {
		t.Fatal(e)
	}
	id = obj(call("files-read-begin", p, 0, "", 200))["id"].(string)
	w := call("files-read-part", map[string]any{"id": id, "offset": 128 << 20}, 0, "", 200)
	if w.Body.Len() != 1<<20 {
		t.Fatal(w.Body.Len())
	}
	mh := sha256.New()
	var total int64
	for off := int64(0); off < 129<<20; off += chunkBytes {
		// A real foreground phone sends authenticated keep requests. Race-instrumented slow hosts may take longer than the session idle window. Never relax the host timeout.
		if !g.keep(s) {
			t.Fatal("foreground fixture session expired")
		}
		w := call("files-read-part", map[string]any{"id": id, "offset": off}, 0, "", 200)
		b := w.Body.Bytes()
		hs := sha256.Sum256(b)
		if w.Header().Get("X-AirLink-Chunk-SHA256") != hex.EncodeToString(hs[:]) {
			t.Fatal("large part hash")
		}
		mh.Write(hs[:])
		total += int64(len(b))
	}
	if total != 129<<20 {
		t.Fatal(total)
	}
	call("files-read-verify", map[string]string{"id": id, "manifest": hex.EncodeToString(mh.Sum(nil))}, 0, "", 200)
	g.revoke()
	call("files-read-part", map[string]string{"id": id}, 0, "", 403)
}
func TestConcurrentReadAndStop(t *testing.T) {
	f := newFileEngine()
	root := shareTestDir(t)
	if e := f.approve(root); e != nil {
		t.Fatal(e)
	}
	os.WriteFile(filepath.Join(root, "sample"), bytes.Repeat([]byte("demo"), 1000), 0600)
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	call := func(route string, body any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "/"+route, bytes.NewReader(b))
		r.Header.Set("X-AirLink-Session", s)
		w := httptest.NewRecorder()
		f.handle(w, r, route, g)
		return w
	}
	r := call("files-read-begin", map[string]any{"generation": f.snapshot().generation, "path": []string{"sample"}})
	var d map[string]any
	json.Unmarshal(r.Body.Bytes(), &d)
	id, _ := d["id"].(string)
	if id == "" {
		t.Fatal(r.Body.String())
	}
	var wg sync.WaitGroup
	ch := make(chan struct{})
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-ch
			for k := 0; k < 8; k++ {
				w := call("files-read-part", map[string]string{"id": id})
				if w.Code != 200 && w.Code != 403 && w.Code != 404 && w.Code != 409 {
					t.Errorf("unexpected %v", w.Code)
				}
			}
		}()
	}
	close(ch)
	g.revoke()
	wg.Wait()
	if call("files-read-part", map[string]string{"id": id}).Code != 403 {
		t.Fatal("post-STOP read")
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		readers.Lock()
		_, found := readers.m[id]
		readers.Unlock()
		if !found {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("open handle retained")
}
