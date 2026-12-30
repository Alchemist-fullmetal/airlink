package main

import (
	"errors"
	"image"
	"sync"
)

// A lease belongs to one desktop-start epoch. Cancelling it is non-blocking
// while the guard mutex is held. The owner alone releases native resources.
type captureSession struct {
	requests chan frameRequest
	stop     chan struct{}
	once     sync.Once
}
type frameRequest struct {
	width     int
	unchanged bool
	out       chan frameResult
}
type frameResult struct {
	im     image.Image
	engine string
	err    error
}

var errCaptureClosed = errors.New("capture ended")
var errProtected = errors.New("protected frame withheld")
var errReadbackBusy = errors.New("GPU readback queued")
var errNoChange = errors.New("desktop unchanged")

func (s *captureSession) close() {
	if s != nil {
		s.once.Do(func() { close(s.stop) })
	}
}
func (s *captureSession) frame(w int, unchanged bool) (image.Image, string, error) {
	if s == nil {
		im, e := captureDesktop(w)
		return im, "gdi", e
	}
	q := frameRequest{w, unchanged, make(chan frameResult, 1)}
	select {
	case <-s.stop:
		return nil, "", errCaptureClosed
	case s.requests <- q:
	}
	select {
	case <-s.stop:
		return nil, "", errCaptureClosed
	case r := <-q.out:
		return r.im, r.engine, r.err
	}
}
