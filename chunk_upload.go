package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"hash"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

const maxChunkUpload int64 = 1 << 30
const chunkBytes int64 = 2 << 20
const uploadIdle = 2 * time.Minute

type chunkJob struct {
	mu                            sync.Mutex
	id, session, name, dest, temp string
	root                          fileRoot
	path                          []string
	dir                           os.FileInfo
	file                          *os.File
	scratch                       []byte
	hash                          hash.Hash
	manifest                      hash.Hash
	verify                        bool
	size, offset                  int64
	partBytes                     int64
	touched                       time.Time
	done                          bool
}

var chunkJobs = struct {
	sync.Mutex
	jobs map[string]*chunkJob
}{jobs: map[string]*chunkJob{}}

func (j *chunkJob) close() { // j.mu held
	if j.done {
		return
	}
	j.done = true
	j.scratch = nil
	_ = j.file.Close()
	_ = os.Remove(j.temp)
	chunkJobs.Lock()
	delete(chunkJobs.jobs, j.id)
	chunkJobs.Unlock()
}
func (j *chunkJob) valid(f *fileEngine, g *guard, s string) bool {
	if j.done || !equal(j.session, s) || !g.allowed(s, permUpload) || !f.current(j.root) {
		return false
	}
	_, d, e := j.root.resolve(j.path)
	return e == nil && os.SameFile(j.dir, d)
}
func (j *chunkJob) cleanup(ctx context.Context, f *fileEngine, g *guard) {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			j.mu.Lock()
			j.close()
			j.mu.Unlock()
			return
		case <-t.C:
			j.mu.Lock()
			if j.done {
				j.mu.Unlock()
				return
			}
			if time.Since(j.touched) > uploadIdle || !j.valid(f, g, j.session) {
				j.close()
				j.mu.Unlock()
				return
			}
			j.mu.Unlock()
		}
	}
}
func (f *fileEngine) chunkUpload(w http.ResponseWriter, r *http.Request, route string, g *guard) {
	s := r.Header.Get("X-AirLink-Session")
	if !g.allowed(s, permUpload) {
		fileError(w, 403, "Upload permission required.")
		return
	}
	if route == "files-chunk-begin" {
		var q struct {
			Path       []string `json:"path"`
			Generation uint64   `json:"generation"`
			Name       string   `json:"name"`
			Size       int64    `json:"size"`
			Verify     bool     `json:"verify"`
			PartBytes  int64    `json:"partBytes,omitempty"`
		}
		if !decode(w, r, &q) || !safeName(q.Name) || q.Size < 0 || q.Size > maxChunkUpload || negotiatedPart(q.PartBytes) == 0 {
			fileError(w, 400, "Invalid upload or size exceeds 1 GiB.")
			return
		}
		f.mu.Lock()
		root := f.roots[q.Generation]
		f.mu.Unlock()
		dest, di, e := root.resolve(q.Path)
		if e != nil || !di.IsDir() {
			fileError(w, 404, "Approved destination unavailable.")
			return
		}
		dst := filepath.Join(dest, q.Name)
		if _, e = os.Lstat(dst); !os.IsNotExist(e) {
			fileError(w, 409, "Destination already exists.")
			return
		}
		ctx, valid := g.contextFor(s)
		if !valid || ctx == nil {
			fileError(w, 403, "Session ended.")
			return
		}
		chunkJobs.Lock()
		if len(chunkJobs.jobs) >= 2 {
			chunkJobs.Unlock()
			fileError(w, 429, "Two resumable uploads already active.")
			return
		}
		tmp, e := os.CreateTemp(dest, ".airlink-chunk-*")
		if e != nil {
			chunkJobs.Unlock()
			fileError(w, 507, "Cannot create temporary file.")
			return
		}
		j := &chunkJob{id: secret(16), session: s, name: q.Name, dest: dst, temp: tmp.Name(), root: root, path: q.Path, dir: di, file: tmp, hash: sha256.New(), manifest: sha256.New(), verify: q.Verify, partBytes: negotiatedPart(q.PartBytes), size: q.Size, touched: time.Now()}
		chunkJobs.jobs[j.id] = j
		chunkJobs.Unlock()
		go j.cleanup(ctx, f, g)
		fileJSON(w, map[string]any{"ok": true, "id": j.id, "offset": 0, "chunkBytes": j.partBytes})
		return
	}
	var id string
	var off int64
	var manifest string
	if route == "files-chunk-write" {
		id = r.URL.Query().Get("id")
		var e error
		off, e = strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
		if e != nil || off < 0 || r.ContentLength < 1 || r.ContentLength > chunkBytes {
			fileError(w, 400, "Invalid chunk.")
			return
		}
	} else {
		var q struct {
			ID       string `json:"id"`
			Manifest string `json:"manifest,omitempty"`
		}
		if !decode(w, r, &q) {
			fileError(w, 400, "Invalid upload ID.")
			return
		}
		id = q.ID
		manifest = q.Manifest
	}
	if len(id) != 32 {
		fileError(w, 404, "Upload unavailable.")
		return
	}
	chunkJobs.Lock()
	j := chunkJobs.jobs[id]
	chunkJobs.Unlock()
	if j == nil {
		if route == "files-chunk-finish" {
			if receipt, ok := lookupReceipt(id, s, manifest, f, g); ok {
				fileJSON(w, receipt)
				return
			}
		}
		fileError(w, 404, "Upload unavailable.")
		return
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if !j.valid(f, g, s) {
		if j.done && route == "files-chunk-finish" {
			if receipt, ok := lookupReceipt(id, s, manifest, f, g); ok {
				fileJSON(w, receipt)
				return
			}
		}
		fileError(w, 403, "Upload authorization ended.")
		return
	}
	j.touched = time.Now()
	switch route {
	case "files-chunk-status":
		fileJSON(w, map[string]any{"ok": true, "offset": j.offset, "size": j.size})
	case "files-chunk-cancel":
		j.close()
		fileJSON(w, map[string]bool{"ok": true})
	case "files-chunk-write":
		if off != j.offset || r.ContentLength > j.size-j.offset || r.ContentLength > j.partBytes {
			fileError(w, 409, "Offset mismatch. Query current offset.")
			return
		}
		ctrl := http.NewResponseController(w)
		_ = ctrl.SetReadDeadline(time.Now().Add(25 * time.Second))
		_ = ctrl.SetWriteDeadline(time.Now().Add(35 * time.Second))
		b := partBuffer(&j.scratch, r.ContentLength)
		if _, e := io.ReadFull(r.Body, b); e != nil {
			fileError(w, 400, "Incomplete chunk; offset unchanged.")
			return
		}
		if r.Context().Err() != nil || !j.valid(f, g, s) {
			fileError(w, 403, "Upload ended.")
			return
		}
		digest := bulkDigest(b)
		if j.verify {
			want, e := hex.DecodeString(r.Header.Get("X-AirLink-Chunk-SHA256"))
			if e != nil || !bytes.Equal(want, digest[:]) {
				fileError(w, 422, "Chunk integrity check failed; nothing written.")
				return
			}
		}
		n, e := j.file.Write(b)
		if e != nil || n != len(b) {
			j.close()
			fileError(w, 507, "Write failed; temporary upload removed.")
			return
		}
		bulkHash(j.hash, b)
		j.manifest.Write(digest[:])
		j.offset += int64(n)
		fileJSON(w, map[string]any{"ok": true, "offset": j.offset})
	case "files-chunk-finish":
		if j.verify && manifest != hex.EncodeToString(j.manifest.Sum(nil)) {
			fileError(w, 422, "File integrity check failed; nothing published.")
			return
		}
		if j.offset != j.size {
			fileError(w, 409, "Upload incomplete.")
			return
		}
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(40 * time.Second))
		if j.file.Sync() != nil || j.file.Close() != nil {
			j.close()
			fileError(w, 507, "Cannot save file.")
			return
		}
		if !j.valid(f, g, s) || r.Context().Err() != nil {
			j.close()
			fileError(w, 403, "Upload ended.")
			return
		}
		if e := f.publish(g, s, j.root, j.temp, j.dest); e != nil {
			j.close()
			fileError(w, 409, "Cannot publish file; destination may exist.")
			return
		}
		sum := hex.EncodeToString(j.hash.Sum(nil))
		defer j.close()
		i, e := os.Lstat(j.dest)
		if e != nil || !i.Mode().IsRegular() || unsafeFile(i) || i.Size() != j.size {
			fileError(w, 500, "Published file could not be verified; check destination.")
			return
		}
		receipt := map[string]any{"ok": true, "bytes": j.size, "location": j.dest, "sha256": sum, "manifest": hex.EncodeToString(j.manifest.Sum(nil))}
		storeReceipt(j, manifest, receipt)
		fileJSON(w, receipt)
	default:
		fileError(w, 404, "Unknown upload action.")
	}
}
