package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

const maxFileBytes int64 = 128 << 20
const maxFileEntries = 1000

var errUnsafe = errors.New("unsafe or unavailable path")

type fileRoot struct {
	path       string
	info       os.FileInfo
	generation uint64
}
type fileEngine struct {
	mu         sync.Mutex
	roots      map[uint64]fileRoot
	sequence   uint64
	primary    uint64
	recordings uint64
	slots      chan struct{}
}

func newFileEngine() *fileEngine {
	return &fileEngine{roots: make(map[uint64]fileRoot), slots: make(chan struct{}, 2)}
}

func (f *fileEngine) approveFolder(path string, replace bool) error {
	abs, e := filepath.Abs(path)
	if e != nil {
		return e
	}
	abs, e = filepath.EvalSymlinks(abs)
	if e != nil {
		return e
	}
	// Do not allow whole drives; choose a folder explicitly.
	if filepath.Dir(abs) == abs || prohibitedRoot(abs) {
		return errors.New("choose a dedicated local folder, not a drive, home or protected system root")
	}
	i, e := os.Lstat(abs)
	if e != nil {
		return e
	}
	if !i.IsDir() || unsafeFile(i) {
		return errUnsafe
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if replace {
		f.roots = make(map[uint64]fileRoot)
		f.primary, f.recordings = 0, 0
	}
	for _, root := range f.roots {
		if os.SameFile(i, root.info) {
			return nil
		}
	}
	if len(f.roots) >= 12 {
		return errors.New("up to 12 folders can be approved")
	}
	f.sequence++
	f.roots[f.sequence] = fileRoot{abs, i, f.sequence}
	if f.primary == 0 {
		f.primary = f.sequence
	}
	return nil
}

func (f *fileEngine) approve(path string) error { return f.approveFolder(path, true) }

func (f *fileEngine) disable() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.roots = make(map[uint64]fileRoot)
	f.primary, f.recordings = 0, 0
}
func (f *fileEngine) snapshot() fileRoot {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.roots[f.primary]
}
func (f *fileEngine) current(r fileRoot) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return r.path != "" && f.roots[r.generation].path == r.path
}
func safeName(s string) bool {
	if s == "" || len(s) > 240 || strings.HasPrefix(s, ".") || strings.TrimRight(s, " .") != s || strings.ContainsAny(s, "/\\:<>\"|?*") {
		return false
	}
	for _, c := range s {
		if unicode.IsControl(c) {
			return false
		}
	}
	base := strings.ToUpper(strings.SplitN(s, ".", 2)[0])
	base = strings.TrimRight(base, " ")
	if base == "CON" || base == "PRN" || base == "AUX" || base == "NUL" || base == "CONIN$" || base == "CONOUT$" {
		return false
	}
	if strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT") {
		if len([]rune(base)) == 4 && strings.ContainsRune("0123456789¹²³", []rune(base)[3]) {
			return false
		}
	}
	return true
}
func (r fileRoot) resolve(parts []string) (string, os.FileInfo, error) {
	if r.path == "" || len(parts) > 32 {
		return "", nil, errUnsafe
	}
	p := r.path
	i, e := os.Lstat(p)
	if e != nil || unsafeFile(i) || !os.SameFile(r.info, i) {
		return "", nil, errUnsafe
	}
	for _, s := range parts {
		if !safeName(s) || !i.IsDir() {
			return "", nil, errUnsafe
		}
		p = filepath.Join(p, s)
		i, e = os.Lstat(p)
		if e != nil || unsafeFile(i) {
			return "", nil, errUnsafe
		}
	}
	if !i.IsDir() && !i.Mode().IsRegular() {
		return "", nil, errUnsafe
	}
	return p, i, nil
}

type fileEntry struct {
	Name      string    `json:"name"`
	Directory bool      `json:"directory"`
	Size      int64     `json:"size"`
	Modified  time.Time `json:"modified"`
	Path      []string  `json:"path,omitempty"`
}
type filePath struct {
	Path       []string `json:"path"`
	Generation uint64   `json:"generation"`
	Query      string   `json:"query,omitempty"`
}

func fileJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
func fileError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
func (f *fileEngine) handle(w http.ResponseWriter, r *http.Request, route string, g *guard) {
	s := r.Header.Get("X-AirLink-Session")
	if !g.authorized(s) {
		fileError(w, 403, "Pair again to access files.")
		return
	}
	if strings.HasPrefix(route, "files-read-") {
		f.readParts(w, r, route, g, s)
		return
	}
	if route == "files-mkdir" || route == "files-copy" {
		f.manage(w, r, route, g, s)
		return
	}
	read, write := g.allowed(s, permRead), g.allowed(s, permUpload)
	if (!read && !write) || route != "files-status" && route != "files-upload" && !read || route == "files-upload" && !write {
		fileError(w, 403, "This feature is not permitted. Change permissions locally in CMD.")
		return
	}
	if route == "files-status" {
		roots, root, recordings := f.destinations()
		fileJSON(w, map[string]any{"enabled": root.path != "", "read": read, "upload": write, "manage": g.allowed(s, permManage) && write, "label": filepath.Base(root.path), "location": root.path, "maxBytes": maxFileBytes, "maxDownloadBytes": maxChunkUpload, "maxUploadBytes": maxChunkUpload, "generation": root.generation, "roots": roots, "recordings": recordings})
		return
	}
	if f.snapshot().path == "" {
		fileError(w, 409, "Approve a folder in Windows: FILES")
		return
	}
	select {
	case f.slots <- struct{}{}:
		defer func() { <-f.slots }()
	default:
		fileError(w, 429, "Two file requests are already active.")
		return
	}
	required := permRead
	if route == "files-upload" {
		required = permUpload
	}
	// Longer transfers use bounded per-chunk I/O deadlines, not the short input deadline.
	ctrl := http.NewResponseController(w)
	var req filePath
	if route == "files-upload" {
		if target := r.URL.Query().Get("target"); len(target) > 2048 || !strictJSON([]byte(target), &req) {
			fileError(w, 400, "Invalid destination.")
			return
		}
	} else if !decode(w, r, &req) {
		fileError(w, 400, "Invalid path.")
		return
	}
	f.mu.Lock()
	root := f.roots[req.Generation]
	f.mu.Unlock()
	if root.path == "" {
		fileError(w, 409, "Folder approval changed. Refresh and try again.")
		return
	}
	active := func() bool { return r.Context().Err() == nil && g.allowed(s, required) && f.current(root) }
	p, i, e := root.resolve(req.Path)
	if e != nil {
		fileError(w, 404, "Path unavailable or not allowed.")
		return
	}
	if !active() {
		fileError(w, 403, "File access ended.")
		return
	}
	switch route {
	case "files-search":
		searchFiles(w, root, req, active)
	case "files-list":
		if !i.IsDir() {
			fileError(w, 400, "Not a folder.")
			return
		}
		d, e := os.Open(p)
		if e != nil {
			fileError(w, 404, "Cannot open folder.")
			return
		}
		defer d.Close()
		di, e := d.Stat()
		if e != nil || !os.SameFile(i, di) {
			fileError(w, 409, "Folder changed.")
			return
		}
		entries, e := d.ReadDir(maxFileEntries + 1)
		if e != nil && e != io.EOF {
			fileError(w, 500, "Cannot read folder.")
			return
		}
		truncated := len(entries) > maxFileEntries
		if truncated {
			entries = entries[:maxFileEntries]
		}
		out := make([]fileEntry, 0, len(entries))
		for _, entry := range entries {
			if !safeName(entry.Name()) {
				continue
			}
			info, e := entry.Info()
			if e != nil || unsafeFile(info) || (!info.IsDir() && !info.Mode().IsRegular()) {
				continue
			}
			out = append(out, fileEntry{Name: entry.Name(), Directory: info.IsDir(), Size: info.Size(), Modified: info.ModTime()})
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].Directory != out[j].Directory {
				return out[i].Directory
			}
			return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
		})
		if !active() {
			fileError(w, 403, "File access ended.")
			return
		}
		fileJSON(w, map[string]any{"label": filepath.Base(root.path), "location": p, "entries": out, "truncated": truncated, "maxBytes": maxFileBytes, "generation": root.generation})
	case "files-download", "files-preview":
		if !i.Mode().IsRegular() || i.Size() > maxFileBytes {
			fileError(w, 413, "Only regular files up to 128 MiB are supported.")
			return
		}
		src, e := os.Open(p)
		if e != nil {
			fileError(w, 404, "Cannot open file.")
			return
		}
		defer src.Close()
		si, e := src.Stat()
		if e != nil || !os.SameFile(i, si) || si.Size() != i.Size() || !singleLink(src) {
			fileError(w, 409, "File changed.")
			return
		}
		if !active() {
			fileError(w, 403, "File access ended.")
			return
		}
		if route == "files-preview" {
			previewFile(w, src, i)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": i.Name()}))
		w.Header().Set("Content-Length", fmt.Sprint(i.Size()))
		w.Header().Set("X-AirLink-File-Size", fmt.Sprint(i.Size()))
		_ = ctrl.SetWriteDeadline(time.Now().Add(20 * time.Second))
		w.WriteHeader(200)
		buf := make([]byte, 64*1024)
		left := i.Size()
		for left > 0 {
			if !active() {
				return
			}
			_ = ctrl.SetWriteDeadline(time.Now().Add(20 * time.Second))
			n, e := io.ReadFull(src, buf[:min64(int64(len(buf)), left)])
			if n > 0 {
				if _, we := w.Write(buf[:n]); we != nil {
					return
				}
				left -= int64(n)
			}
			if e != nil {
				return
			}
		}
	case "files-upload":
		// The default short response deadline must not expire while a valid upload is still reading.
		// Reads remain bounded per chunk and by the session and file-size guards.
		_ = ctrl.SetWriteDeadline(time.Now().Add(40 * time.Second))
		name := r.URL.Query().Get("name")
		if !i.IsDir() || !safeName(name) {
			fileError(w, 400, "Invalid destination or filename.")
			return
		}
		if r.ContentLength < 0 || r.ContentLength > maxFileBytes {
			fileError(w, 413, "Uploads require a known size up to 128 MiB.")
			return
		}
		dst := filepath.Join(p, name)
		if _, e := os.Lstat(dst); !os.IsNotExist(e) {
			fileError(w, 409, "A file with that name already exists.")
			return
		}
		tmp, e := os.CreateTemp(p, ".airlink-upload-*")
		if e != nil {
			fileError(w, 500, "Cannot create upload.")
			return
		}
		defer os.Remove(tmp.Name())
		defer tmp.Close()
		buf := make([]byte, 64*1024)
		hash := sha256.New()
		remaining := r.ContentLength
		for remaining > 0 {
			if !active() {
				fileError(w, 403, "File access ended.")
				return
			}
			_ = ctrl.SetReadDeadline(time.Now().Add(20 * time.Second))
			_ = ctrl.SetWriteDeadline(time.Now().Add(40 * time.Second))
			n, e := io.ReadFull(r.Body, buf[:min64(int64(len(buf)), remaining)])
			if e != nil {
				fileError(w, 400, "Incomplete upload.")
				return
			}
			if _, e = tmp.Write(buf[:n]); e != nil {
				fileError(w, 507, "Cannot write upload.")
				return
			}
			hash.Write(buf[:n])
			remaining -= int64(n)
		}
		_ = ctrl.SetWriteDeadline(time.Now().Add(20 * time.Second))
		if e := tmp.Sync(); e != nil {
			fileError(w, 507, "Cannot save upload.")
			return
		}
		if e := tmp.Close(); e != nil {
			fileError(w, 507, "Cannot close upload.")
			return
		}
		_, now, e := root.resolve(req.Path)
		if e != nil || !os.SameFile(i, now) || !active() {
			fileError(w, 409, "Folder or approval changed.")
			return
		}
		// Atomic publication without replacing an existing file; NTFS supports hard links.
		if e = f.publish(g, s, root, tmp.Name(), dst); e != nil {
			if errors.Is(e, errUnsafe) {
				fileError(w, 403, "File access ended before commit.")
				return
			}
			if _, x := os.Lstat(dst); x == nil {
				fileError(w, 409, "A file with that name already exists.")
			} else {
				fileError(w, 500, "Cannot publish upload. Use an NTFS folder with write permission.")
			}
			return
		}
		// A receipt is issued only after publication and verification.
		committed, err := os.Lstat(dst)
		if err != nil || !committed.Mode().IsRegular() || unsafeFile(committed) || committed.Size() != r.ContentLength {
			fileError(w, 500, "Upload published but could not be verified. Check the Windows folder before retrying.")
			return
		}
		os.Remove(tmp.Name()) // remove extra hard link before sending receipt
		fmt.Printf("AirLink saved %q (%d bytes)\n", dst, committed.Size())
		fileJSON(w, map[string]any{"ok": true, "bytes": committed.Size(), "location": dst, "savedAt": time.Now().UTC(), "sha256": hex.EncodeToString(hash.Sum(nil))})
	default:
		fileError(w, 404, "Unknown file action.")
	}
}
func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// Commit is ordered with session/folder revocation. The link syscall is short on local NTFS.
func (f *fileEngine) publish(g *guard, s string, root fileRoot, tmp, dst string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	f.mu.Lock()
	defer f.mu.Unlock()
	if !g.active(s) || !g.allowsLocked(permUpload) || f.roots[root.generation].path != root.path || root.path == "" {
		return errUnsafe
	}
	return os.Link(tmp, dst)
}
