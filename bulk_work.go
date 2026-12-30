package main

import (
	"crypto/sha256"
	"hash"
	"runtime"
)

// File work yields between bounded quanta, not while holding the controller lock.
// The resulting SHA-256 is exactly that of the original unpartitioned byte stream.
func bulkHash(h hash.Hash, b []byte) {
	const quantum = 256 << 10
	for len(b) > quantum {
		h.Write(b[:quantum])
		b = b[quantum:]
		runtime.Gosched()
	}
	h.Write(b)
}
func bulkDigest(b []byte) (sum [32]byte) { h := sha256.New(); bulkHash(h, b); h.Sum(sum[:0]); return }
