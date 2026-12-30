package main

// Caller holds the job lock. The allocation is retained only until cancel/expiry/finish, not shared between users.
func partBuffer(slot *[]byte, n int64) []byte {
	if n < 0 || n > chunkBytes {
		panic("invalid bounded part")
	}
	if int64(cap(*slot)) < n {
		*slot = make([]byte, n)
	}
	return (*slot)[:n]
}

// Only two protocol part sizes are accepted. Zero is the v0.7.1 default.
func negotiatedPart(n int64) int64 {
	switch n {
	case 0, chunkBytes:
		return chunkBytes
	case 512 << 10:
		return 512 << 10
	default:
		return 0
	}
}
