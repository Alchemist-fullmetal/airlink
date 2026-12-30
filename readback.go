package main

// The DXGI owner is single-threaded. Queue at most one pending texture plus
// the older texture being mapped. No mapped pointer escapes a request.
type readbackQueue struct {
	slot               int
	pending, protected bool
}

func (q *readbackQueue) submit() (write, read int, older bool) {
	read, older = q.slot, q.pending
	write = 1 - read
	q.slot, q.pending, q.protected = write, true, false
	return
}
func (q *readbackQueue) mask() { q.pending = false; q.protected = true }
func (q *readbackQueue) consume(slot int) {
	if q.pending && q.slot == slot {
		q.pending = false
	}
}

// Duplication returns an unrotated surface even for rotated displays. Until the
// pixel stream and pointer shape can be rotated together, fall back to GDI.
func nativeOutputEligible(attached bool, rotation uint32, left, top, right, bottom, screenW, screenH int) bool {
	return attached && rotation == 1 && left == 0 && top == 0 && right == screenW && bottom == screenH && screenW > 0 && screenH > 0
}
