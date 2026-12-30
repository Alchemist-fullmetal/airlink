package main

import (
	"sync"
	"time"
)

// Bounded acknowledgment cache. It conveys no new authority, and expires on lookup.
type savedReceipt struct {
	session, manifest string
	root              fileRoot
	until             time.Time
	data              map[string]any
}

var receipts = struct {
	sync.Mutex
	m map[string]savedReceipt
}{m: map[string]savedReceipt{}}

func storeReceipt(j *chunkJob, manifest string, data map[string]any) {
	receipts.Lock()
	defer receipts.Unlock()
	for id, v := range receipts.m {
		if time.Now().After(v.until) {
			delete(receipts.m, id)
		}
	}
	if len(receipts.m) >= 32 {
		var oldest string
		for k, v := range receipts.m {
			if oldest == "" || v.until.Before(receipts.m[oldest].until) {
				oldest = k
			}
		}
		delete(receipts.m, oldest)
	}
	receipts.m[j.id] = savedReceipt{j.session, manifest, j.root, time.Now().Add(uploadIdle), data}
}
func lookupReceipt(id, s, manifest string, f *fileEngine, g *guard) (map[string]any, bool) {
	receipts.Lock()
	v, ok := receipts.m[id]
	receipts.Unlock()
	if !ok || !equal(s, v.session) || manifest != v.manifest || !time.Now().Before(v.until) || !f.current(v.root) || !g.allowed(s, permUpload) {
		return nil, false
	}
	return v.data, true
}
