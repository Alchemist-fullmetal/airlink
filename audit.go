package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Bounded, local-only audit. Never include tokens, typed text, filenames or paths.
type auditLog struct {
	mu   sync.Mutex
	path string
}

func (a *auditLog) event(name string) {
	if a == nil {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if st, e := os.Stat(a.path); e == nil && st.Size() > 1<<20 {
		_ = os.Remove(a.path + ".previous")
		if os.Rename(a.path, a.path+".previous") != nil {
			return
		}
	}
	f, e := os.OpenFile(a.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if e != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\n", time.Now().UTC().Format(time.RFC3339), name)
}
func newAudit(dir string) *auditLog { return &auditLog{path: filepath.Join(dir, "security-audit.log")} }
