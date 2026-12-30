package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Actual loopback TLS + real temporary disk; no LAN, Windows device, user files or OS input.
// Same harness is copied verbatim into both disposable source trees.
func TestMeasuredTLSFilePath(t *testing.T) {
	if os.Getenv("AIRLINK_MEASURE") != "1" {
		t.Skip("opt-in 32 MiB verified TLS/disk trial")
	}
	root := shareTestDir(t)
	f := newFileEngine()
	if e := f.approve(root); e != nil {
		t.Fatal(e)
	}
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	defer g.revoke()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route := strings.TrimPrefix(r.URL.Path, "/")
		if route == "sample-input" {
			seq, e := strconv.ParseUint(r.Header.Get("X-Fixture-Seq"), 10, 64)
			if e != nil {
				w.WriteHeader(400)
				return
			}
			w.WriteHeader(g.action(r.Header.Get("X-AirLink-Session"), command{Seq: seq, Kind: "move", DX: 1}))
			return
		}
		if strings.HasPrefix(route, "files-chunk-") {
			f.chunkUpload(w, r, route, g)
		} else {
			f.readParts(w, r, route, g, r.Header.Get("X-AirLink-Session"))
		}
	}))
	defer srv.Close()
	cl := srv.Client()
	cl.Timeout = 15 * time.Second
	call := func(route string, data []byte, digest string) []byte {
		r, e := http.NewRequest("POST", srv.URL+"/"+route, bytes.NewReader(data))
		if e != nil {
			t.Fatal(e)
		}
		r.Header.Set("X-AirLink-Session", s)
		if digest != "" {
			r.Header.Set("X-AirLink-Chunk-SHA256", digest)
		}
		v, e := cl.Do(r)
		if e != nil {
			t.Fatal(e)
		}
		defer v.Body.Close()
		b, e := io.ReadAll(v.Body)
		if e != nil || v.StatusCode != 200 {
			t.Fatal(route, v.Status, e)
		}
		if strings.HasPrefix(route, "files-read-part") {
			sum := sha256.Sum256(b)
			if hex.EncodeToString(sum[:]) != v.Header.Get("X-AirLink-Chunk-SHA256") {
				t.Fatal("corrupt downloaded part")
			}
		}
		return b
	}
	enc := func(x any) []byte {
		b, e := json.Marshal(x)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	getID := func(b []byte) string {
		var x struct{ ID string }
		if json.Unmarshal(b, &x) != nil || len(x.ID) != 32 {
			t.Fatal("invalid job")
		}
		return x.ID
	}
	const total = 32 << 20
	gen := f.snapshot().generation
	part := make([]byte, chunkBytes)
	for i := range part {
		part[i] = byte(i*17 + i/31)
	}
	sh := sha256.Sum256(part)
	digest := hex.EncodeToString(sh[:])
	man, whole := sha256.New(), sha256.New()
	for k := 0; k < total/len(part); k++ {
		man.Write(sh[:])
		whole.Write(part)
	}
	wholeSum := whole.Sum(nil)
	manifest := hex.EncodeToString(man.Sum(nil))
	// Optional independently paced control sampler. Drives mock OS input ONLY.
	stop := make(chan struct{})
	ended := make(chan struct{})
	var timings []time.Duration
	var controlErr error
	if os.Getenv("AIRLINK_CONTROL_LOAD") == "1" {
		go func() {
			defer close(ended)
			timer := time.NewTicker(30 * time.Millisecond)
			defer timer.Stop()
			var seq uint64
			for {
				select {
				case <-stop:
					return
				case <-timer.C:
					seq++
					r, err := http.NewRequest("POST", srv.URL+"/sample-input", nil)
					if err != nil {
						controlErr = err
						return
					}
					r.Header.Set("X-Fixture-Seq", strconv.FormatUint(seq, 10))
					r.Header.Set("X-AirLink-Session", s)
					ts := time.Now()
					v, err := cl.Do(r)
					if err != nil {
						controlErr = err
						return
					}
					io.Copy(io.Discard, v.Body)
					v.Body.Close()
					if v.StatusCode != 200 {
						controlErr = fmt.Errorf("control status %d", v.StatusCode)
						return
					}
					timings = append(timings, time.Since(ts))
				}
			}
		}()
		defer func() {
			close(stop)
			<-ended
			if controlErr != nil || len(timings) == 0 {
				t.Errorf("control sampler: %v, n=%d", controlErr, len(timings))
				return
			}
			sort.Slice(timings, func(i, j int) bool { return timings[i] < timings[j] })
			t.Logf("Linux loopback TLS control ACK during upload/download, mock OS: n=%d median_ms=%.3f p95_ms=%.3f", len(timings), float64(timings[len(timings)/2])/1e6, float64(timings[(len(timings)*95+99)/100-1])/1e6)
		}()
	}
	start := time.Now()
	id := getID(call("files-chunk-begin", enc(map[string]any{"generation": gen, "name": "fixture.bin", "size": total, "verify": true}), ""))
	for off := 0; off < total; off += len(part) {
		call(fmt.Sprintf("files-chunk-write?id=%s&offset=%d", id, off), part, digest)
	}
	receipt := call("files-chunk-finish", enc(map[string]any{"id": id, "manifest": manifest}), "")
	up := time.Since(start)
	var rec struct{ SHA256 string }
	if json.Unmarshal(receipt, &rec) != nil || rec.SHA256 != hex.EncodeToString(wholeSum) {
		t.Fatal("incorrect receipt")
	}
	onDisk, e := os.Open(filepath.Join(root, "fixture.bin"))
	if e != nil {
		t.Fatal(e)
	}
	d := sha256.New()
	_, e = io.Copy(d, onDisk)
	onDisk.Close()
	if e != nil || !bytes.Equal(d.Sum(nil), wholeSum) {
		t.Fatal("disk digest")
	}
	start = time.Now()
	id = getID(call("files-read-begin", enc(map[string]any{"generation": gen, "path": []string{"fixture.bin"}}), ""))
	out := sha256.New()
	for off := 0; off < total; off += len(part) {
		out.Write(call("files-read-part", enc(map[string]any{"id": id, "offset": off}), ""))
	}
	call("files-read-verify", enc(map[string]any{"id": id, "manifest": manifest}), "")
	call("files-read-end", enc(map[string]any{"id": id}), "")
	down := time.Since(start)
	if !bytes.Equal(out.Sum(nil), wholeSum) {
		t.Fatal("roundtrip hash")
	}
	t.Logf("loopback TLS+disk, verified 32 MiB; upload_MiBps=%.2f download_MiBps=%.2f", 32/up.Seconds(), 32/down.Seconds())
}
