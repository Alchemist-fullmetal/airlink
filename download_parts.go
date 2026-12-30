package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

// A download is bound to its original open handle, root generation and session.
// The client only ever requests one bounded part. No path or token enters a URL.
type readJob struct {
	partBytes int64
	sync.Mutex
	id, session string
	root        fileRoot
	path        []string
	file        *os.File
	scratch     []byte
	original    os.FileInfo
	touched     time.Time
	done        bool
}

var readers = struct {
	sync.Mutex
	m map[string]*readJob
}{m: map[string]*readJob{}}

func (j *readJob) closeLocked() {
	if j.done {
		return
	}
	j.done = true
	j.scratch = nil
	j.file.Close()
	readers.Lock()
	delete(readers.m, j.id)
	readers.Unlock()
}
func (j *readJob) valid(f *fileEngine, g *guard, s string) bool {
	if j.done || !equal(j.session, s) || !g.allowed(s, permRead) || !f.current(j.root) {
		return false
	}
	_, i, e := j.root.resolve(j.path)
	if e != nil || !os.SameFile(i, j.original) || unsafeFile(i) || !i.Mode().IsRegular() {
		return false
	}
	cur, e := j.file.Stat()
	return e == nil && os.SameFile(cur, j.original) && cur.ModTime().Equal(j.original.ModTime()) && cur.Size() == j.original.Size() && singleLink(j.file)
}
func (j *readJob) expire(ctx context.Context, f *fileEngine, g *guard) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			j.Lock()
			j.closeLocked()
			j.Unlock()
			return
		case <-tick.C:
			j.Lock()
			if j.done || time.Since(j.touched) > uploadIdle || !j.valid(f, g, j.session) {
				j.closeLocked()
				j.Unlock()
				return
			}
			j.Unlock()
		}
	}
}
func (f *fileEngine) readParts(w http.ResponseWriter, r *http.Request, route string, g *guard, s string) {
	if !g.allowed(s, permRead) {
		fileError(w, 403, "Read permission required.")
		return
	}
	if route == "files-read-begin" {
		var q struct {
			filePath
			PartBytes int64 `json:"partBytes,omitempty"`
		}
		if !decode(w, r, &q) || negotiatedPart(q.PartBytes) == 0 {
			fileError(w, 400, "Invalid selection.")
			return
		}
		f.mu.Lock()
		root := f.roots[q.Generation]
		f.mu.Unlock()
		p, i, e := root.resolve(q.Path)
		if e != nil || !i.Mode().IsRegular() || unsafeFile(i) {
			fileError(w, 404, "File unavailable.")
			return
		}
		if i.Size() > maxChunkUpload {
			fileError(w, 413, "Maximum resumable download is 1 GiB.")
			return
		}
		ctx, valid := g.contextFor(s)
		if !valid || ctx == nil {
			fileError(w, 403, "Session ended.")
			return
		}
		file, e := os.Open(p)
		if e != nil {
			fileError(w, 404, "Cannot open file.")
			return
		}
		j := &readJob{id: secret(16), session: s, root: root, path: q.Path, file: file, original: i, partBytes: negotiatedPart(q.PartBytes), touched: time.Now()}
		if !j.valid(f, g, s) {
			file.Close()
			fileError(w, 409, "File changed or access ended.")
			return
		}
		readers.Lock()
		if len(readers.m) >= 2 {
			readers.Unlock()
			file.Close()
			fileError(w, 429, "Two downloads already active.")
			return
		}
		readers.m[j.id] = j
		readers.Unlock()
		go j.expire(ctx, f, g)
		fileJSON(w, map[string]any{"ok": true, "id": j.id, "size": i.Size(), "chunkBytes": j.partBytes})
		return
	}
	var q struct {
		ID       string `json:"id"`
		Offset   int64  `json:"offset,omitempty"`
		Manifest string `json:"manifest,omitempty"`
	}
	if !decode(w, r, &q) || len(q.ID) != 32 {
		fileError(w, 400, "Invalid download.")
		return
	}
	readers.Lock()
	j := readers.m[q.ID]
	readers.Unlock()
	if j == nil {
		fileError(w, 404, "Download expired.")
		return
	}
	j.Lock()
	defer j.Unlock()
	if !equal(s, j.session) {
		fileError(w, 403, "Session changed.")
		return
	}
	if route == "files-read-end" {
		j.closeLocked()
		fileJSON(w, map[string]bool{"ok": true})
		return
	}
	if !j.valid(f, g, s) {
		j.closeLocked()
		fileError(w, 409, "File changed or access ended; select again.")
		return
	}
	j.touched = time.Now()
	if route == "files-read-verify" {
		// Verify the downloaded ordered chunk digests against a fresh pass over the same open file.
		if len(q.Manifest) != 64 {
			fileError(w, 400, "Invalid manifest.")
			return
		}
		ctrl := http.NewResponseController(w)
		_ = ctrl.SetWriteDeadline(time.Now().Add(2 * time.Minute))
		h := sha256.New()
		buf := partBuffer(&j.scratch, min64(j.partBytes, j.original.Size()))
		for off := int64(0); off < j.original.Size(); off += j.partBytes {
			if r.Context().Err() != nil || !j.valid(f, g, s) {
				fileError(w, 409, "File changed or authorization ended.")
				return
			}
			n := min64(j.partBytes, j.original.Size()-off)
			b := buf[:n]
			if _, e := j.file.ReadAt(b, off); e != nil {
				fileError(w, 409, "Unable to verify file.")
				return
			}
			hash := bulkDigest(b)
			h.Write(hash[:])
		}
		if !j.valid(f, g, s) || hex.EncodeToString(h.Sum(nil)) != q.Manifest {
			j.closeLocked()
			fileError(w, 409, "File changed; discard partial download.")
			return
		}
		fileJSON(w, map[string]any{"ok": true, "bytes": j.original.Size(), "manifest": q.Manifest})
		return
	}
	if route != "files-read-part" || q.Offset < 0 || q.Offset%j.partBytes != 0 || q.Offset >= j.original.Size() {
		fileError(w, 400, "Invalid part offset.")
		return
	}
	n := min64(j.partBytes, j.original.Size()-q.Offset)
	b := partBuffer(&j.scratch, n)
	if got, e := j.file.ReadAt(b, q.Offset); (e != nil && e != io.EOF) || int64(got) != n || r.Context().Err() != nil || !j.valid(f, g, s) {
		fileError(w, 409, "File changed during read.")
		return
	}
	sum := bulkDigest(b)
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", fmt.Sprint(n))
	w.Header().Set("X-AirLink-Chunk-SHA256", hex.EncodeToString(sum[:]))
	ctrl := http.NewResponseController(w)
	for len(b) > 0 {
		if r.Context().Err() != nil || !g.allowed(s, permRead) || !f.current(j.root) {
			return
		}
		m := int(min64(int64(len(b)), 65536))
		_ = ctrl.SetWriteDeadline(time.Now().Add(20 * time.Second))
		if _, e := w.Write(b[:m]); e != nil {
			return
		}
		b = b[m:]
	}
}
