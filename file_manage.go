package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
)

type manageRequest struct {
	Path        []string `json:"path"`
	Generation  uint64   `json:"generation"`
	Name        string   `json:"name"`
	Destination []string `json:"destination,omitempty"`
	Target      uint64   `json:"target,omitempty"`
}

// Non-destructive operations only. No remote replacement, deletion or arbitrary shell execution.
func (f *fileEngine) manage(w http.ResponseWriter, r *http.Request, route string, g *guard, s string) {
	required := permManage | permUpload
	if route == "files-copy" {
		required |= permRead
	}
	if !g.allowed(s, required) {
		fileError(w, 403, "Enable Create/copy permission in CMD (option 2).")
		return
	}
	var q manageRequest
	if !decode(w, r, &q) || !safeName(q.Name) {
		fileError(w, 400, "Invalid name or request.")
		return
	}
	f.mu.Lock()
	srcRoot := f.roots[q.Generation]
	dstRoot := f.roots[q.Target]
	f.mu.Unlock()
	if route == "files-mkdir" {
		dstRoot = srcRoot
		q.Destination = q.Path
	}
	active := func() bool {
		return r.Context().Err() == nil && g.allowed(s, required) && f.current(srcRoot) && f.current(dstRoot)
	}
	if !active() {
		fileError(w, 403, "Access ended or folder no longer approved.")
		return
	}
	select {
	case f.slots <- struct{}{}:
		defer func() { <-f.slots }()
	default:
		fileError(w, 429, "File engine busy.")
		return
	}
	dest, di, err := dstRoot.resolve(q.Destination)
	if err != nil || !di.IsDir() {
		fileError(w, 404, "Destination unavailable.")
		return
	}
	dst := filepath.Join(dest, q.Name)
	// Recheck permissions and identity at the commit, in the same lock order as uploads.
	commit := func(fn func() error) error {
		g.mu.Lock()
		defer g.mu.Unlock()
		f.mu.Lock()
		defer f.mu.Unlock()
		if r.Context().Err() != nil || !g.active(s) || !g.allowsLocked(required) || f.roots[srcRoot.generation].path != srcRoot.path || f.roots[dstRoot.generation].path != dstRoot.path {
			return errUnsafe
		}
		_, now, e := dstRoot.resolve(q.Destination)
		if e != nil || !os.SameFile(di, now) {
			return errUnsafe
		}
		return fn()
	}
	if route == "files-mkdir" {
		err = commit(func() error { return os.Mkdir(dst, 0700) })
	} else {
		src, si, e := srcRoot.resolve(q.Path)
		if e != nil || !si.Mode().IsRegular() || si.Size() > maxFileBytes {
			fileError(w, 400, "Only regular files within the size limit can be copied.")
			return
		}
		in, e := os.Open(src)
		if e != nil {
			fileError(w, 404, "Source unavailable.")
			return
		}
		defer in.Close()
		actual, e := in.Stat()
		if e != nil || !os.SameFile(si, actual) || !singleLink(in) {
			fileError(w, 409, "Source changed or is linked.")
			return
		}
		tmp, e := os.CreateTemp(dest, ".airlink-copy-*")
		if e != nil {
			fileError(w, 500, "Cannot create temporary copy.")
			return
		}
		defer os.Remove(tmp.Name())
		defer tmp.Close()
		buf := make([]byte, 64*1024)
		left := si.Size()
		for left > 0 {
			if !active() {
				fileError(w, 403, "Access ended.")
				return
			}
			n, e := io.ReadFull(in, buf[:min64(int64(len(buf)), left)])
			if e != nil {
				fileError(w, 409, "Source changed.")
				return
			}
			if _, e = tmp.Write(buf[:n]); e != nil {
				fileError(w, 507, "Cannot write copy.")
				return
			}
			left -= int64(n)
		}
		if e = tmp.Sync(); e != nil {
			fileError(w, 507, "Cannot save copy.")
			return
		}
		if e = tmp.Close(); e != nil {
			fileError(w, 507, "Cannot close copy.")
			return
		}
		err = commit(func() error { return os.Link(tmp.Name(), dst) })
		if err == nil {
			os.Remove(tmp.Name())
		}
	}
	if err != nil {
		if os.IsExist(err) {
			fileError(w, 409, "Name already exists; nothing overwritten.")
		} else {
			fileError(w, 403, "Operation not completed. Check permissions and destination.")
		}
		return
	}
	fileJSON(w, map[string]any{"ok": true, "location": dst})
}
