package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var benchMode string

// Identical harness copied to original & upgraded tree; option changes actual healthy protocol.
func BenchmarkUpload8MiB(b *testing.B) {
	home, _ := os.UserHomeDir()
	root, e := os.MkdirTemp(home, "AirLink-bench-")
	if e != nil {
		b.Fatal(e)
	}
	defer os.RemoveAll(root)
	f := newFileEngine()
	if e := f.approve(root); e != nil {
		b.Fatal(e)
	}
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	defer g.revoke()
	part := bytes.Repeat([]byte{0x51}, 2<<20)
	sh := sha256.Sum256(part)
	digest := hex.EncodeToString(sh[:])
	m := sha256.New()
	for i := 0; i < 4; i++ {
		m.Write(sh[:])
	}
	manifest := hex.EncodeToString(m.Sum(nil))
	call := func(route, q string, body []byte) map[string]any {
		r := httptest.NewRequest("POST", "/"+route+q, bytes.NewReader(body))
		r.Header.Set("X-AirLink-Session", s)
		if benchMode == "verified" {
			r.Header.Set("X-AirLink-Chunk-SHA256", digest)
		}
		w := httptest.NewRecorder()
		f.chunkUpload(w, r, route, g)
		if w.Code != 200 {
			b.Fatal(w.Code, w.Body.String())
		}
		var x map[string]any
		json.Unmarshal(w.Body.Bytes(), &x)
		return x
	}
	b.ReportAllocs()
	b.SetBytes(8 << 20)
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		file := fmt.Sprintf("b-%d.dat", n)
		cfg := map[string]any{"generation": f.snapshot().generation, "path": []string{}, "name": file, "size": 8 << 20}
		if benchMode == "verified" {
			cfg["verify"] = true
		}
		js, _ := json.Marshal(cfg)
		id := call("files-chunk-begin", "", js)["id"].(string)
		req := map[string]string{"id": id}
		if benchMode == "verified" {
			req["manifest"] = manifest
		}
		end, _ := json.Marshal(req)
		for i := 0; i < 4; i++ {
			if benchMode != "verified" {
				call("files-chunk-status", "", end)
			}
			call("files-chunk-write", fmt.Sprintf("?id=%s&offset=%d", id, i*len(part)), part)
		}
		call("files-chunk-finish", "", end)
		os.Remove(filepath.Join(root, file))
	}
}
func BenchmarkJPEG720pSynthetic(b *testing.B) {
	im := image.NewRGBA(image.Rect(0, 0, 1280, 720))
	for i := range im.Pix {
		im.Pix[i] = byte(i ^ (i >> 12))
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if e := jpeg.Encode(io.Discard, im, &jpeg.Options{Quality: 65}); e != nil {
			b.Fatal(e)
		}
	}
}
func BenchmarkInputGuardNoOS(b *testing.B) {
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	defer g.revoke()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%32 == 0 {
			g.window = time.Now().Add(-time.Second)
		} // reset synthetic rate window; no hardware or network
		if c := g.action(s, command{Kind: "move", DX: 1, Seq: uint64(i + 1)}); c != 200 {
			b.Fatal(c)
		}
	}
}
