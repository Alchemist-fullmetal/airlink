package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type share struct {
	Generation uint64 `json:"generation"`
	Label      string `json:"label"`
	Location   string `json:"location"`
}

func fileRoute(path string) bool {
	switch path {
	case "files-status", "files-list", "files-download", "files-upload", "files-preview", "files-search", "files-mkdir", "files-copy", "files-read-begin", "files-read-part", "files-read-verify", "files-read-end":
		return true
	}
	return false
}

func (f *fileEngine) destinations() ([]share, fileRoot, uint64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	roots := make([]share, 0, len(f.roots))
	for id, root := range f.roots {
		roots = append(roots, share{id, filepath.Base(root.path), root.path})
	}
	sort.Slice(roots, func(i, j int) bool { return roots[i].Generation < roots[j].Generation })
	recordings := f.recordings
	if recordings == 0 {
		recordings = f.primary
	}
	return roots, f.roots[f.primary], recordings
}

func (f *fileEngine) configureFolder(id uint64, action string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.roots[id].path == "" {
		return false
	}
	switch action {
	case "default":
		f.primary = id
	case "recordings":
		f.recordings = id
	case "remove":
		delete(f.roots, id)
		if f.recordings == id {
			f.recordings = 0
		}
		if f.primary == id {
			f.primary = 0
			for n := range f.roots {
				if f.primary == 0 || n < f.primary {
					f.primary = n
				}
			}
		}
	}
	return true
}

const maxPreviewBytes = 4 << 20

func previewFile(w http.ResponseWriter, src *os.File, i os.FileInfo) {
	if i.Size() > maxPreviewBytes {
		fileError(w, 413, "Preview is limited to 4 MiB.")
		return
	}
	var kind string
	switch strings.ToLower(filepath.Ext(i.Name())) {
	case ".txt", ".md", ".log", ".csv", ".json":
		kind = "text/plain; charset=utf-8"
	case ".jpg", ".jpeg", ".png", ".gif", ".webp":
		var head [512]byte
		n, _ := src.ReadAt(head[:], 0)
		kind = http.DetectContentType(head[:n])
		if kind != "image/jpeg" && kind != "image/png" && kind != "image/gif" && kind != "image/webp" {
			kind = ""
		}
	}
	if kind == "" {
		fileError(w, 415, "Preview is available for text and common images.")
		return
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.CopyN(w, src, i.Size())
}

func searchFiles(w http.ResponseWriter, root fileRoot, req filePath, active func() bool) {
	query := strings.ToLower(strings.TrimSpace(req.Query))
	if query == "" || len(query) > 120 {
		fileError(w, 400, "Enter a filename to search for.")
		return
	}
	const maxScan, maxResults = 4000, 100
	results := make([]fileEntry, 0)
	pending := [][]string{req.Path}
	remaining := maxScan
	for len(pending) != 0 && remaining > 0 && len(results) < maxResults && active() {
		parts := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		path, info, err := root.resolve(parts)
		if err != nil || !info.IsDir() {
			continue
		}
		dir, err := os.Open(path)
		if err != nil {
			continue
		}
		actual, err := dir.Stat()
		if err != nil || !os.SameFile(info, actual) {
			dir.Close()
			continue
		}
		entries, _ := dir.ReadDir(remaining)
		dir.Close()
		remaining -= len(entries)
		for _, e := range entries {
			name := e.Name()
			if !active() || len(results) == maxResults {
				break
			}
			if !safeName(name) || !e.IsDir() && !strings.Contains(strings.ToLower(name), query) {
				continue
			}
			child := append(append([]string(nil), parts...), name)
			_, info, err := root.resolve(child)
			if err != nil {
				continue
			}
			if info.IsDir() && len(child) < 32 {
				pending = append(pending, child)
			}
			if strings.Contains(strings.ToLower(name), query) {
				results = append(results, fileEntry{name, info.IsDir(), info.Size(), info.ModTime(), child})
			}
		}
	}
	if !active() {
		fileError(w, 403, "File access ended.")
		return
	}
	sort.Slice(results, func(i, j int) bool { return strings.Join(results[i].Path, "/") < strings.Join(results[j].Path, "/") })
	fileJSON(w, map[string]any{"entries": results, "truncated": remaining == 0 || len(results) == maxResults})
}

// Create dedicated directories locally. Sharing is still an explicit host action.
func (f *fileEngine) approveWorkspace(home string) error {
	base := filepath.Join(home, "AirLink")
	if err := os.MkdirAll(base, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(base)
	if err != nil || unsafeFile(info) || !info.IsDir() {
		return errUnsafe
	}
	for _, name := range []string{"Received", "Outgoing", "Recordings"} {
		p := filepath.Join(base, name)
		if err := os.MkdirAll(p, 0700); err != nil {
			return err
		}
		i, e := os.Lstat(p)
		if e != nil || unsafeFile(i) || !i.IsDir() {
			return errUnsafe
		}
		if err := f.approveFolder(p, false); err != nil {
			return err
		}
		roots, _, _ := f.destinations()
		for _, r := range roots {
			if r.Location == p {
				if name == "Received" {
					f.configureFolder(r.Generation, "default")
				}
				if name == "Recordings" {
					f.configureFolder(r.Generation, "recordings")
				}
			}
		}
	}
	return nil
}
