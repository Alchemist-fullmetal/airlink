package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"sync"
)

var errWorkerTransport = errors.New("media worker transport failure")

// One worker per authorization context. Requests are serialized without holding
// the input guard; cancellation kills the process even during blocked pipe I/O.
type mediaWorker struct {
	cmd      *exec.Cmd
	in       io.WriteCloser
	lines    chan []byte
	done     chan struct{}
	ctx      context.Context
	stopOnce sync.Once
}

var workerMu sync.Mutex
var worker *mediaWorker
var workerGate = make(chan struct{}, 1)
var workerID uint64

func (w *mediaWorker) stop() { w.stopOnce.Do(func() { _ = w.cmd.Process.Kill(); _ = w.in.Close() }) }
func stopMediaWorker() {
	workerMu.Lock()
	w := worker
	worker = nil
	workerMu.Unlock()
	if w != nil {
		w.stop()
	}
}
func startWorker(ctx context.Context, cmd *exec.Cmd) (*mediaWorker, error) {
	in, e := cmd.StdinPipe()
	if e != nil {
		return nil, e
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		in.Close()
		return nil, e
	}
	if e = cmd.Start(); e != nil {
		in.Close()
		out.Close()
		return nil, e
	}
	w := &mediaWorker{cmd: cmd, in: in, lines: make(chan []byte, 1), done: make(chan struct{}), ctx: ctx}
	go func() {
		defer close(w.done)
		defer cmd.Wait()
		sc := bufio.NewScanner(out)
		sc.Buffer(make([]byte, 4096), 65536)
		for sc.Scan() {
			line := append([]byte(nil), sc.Bytes()...)
			select {
			case w.lines <- line:
			case <-ctx.Done():
				w.stop()
				return
			default:
				w.stop()
				return
			}
		}
		w.stop()
	}()
	go func() {
		select {
		case <-ctx.Done():
			w.stop()
		case <-w.done:
		}
	}()
	return w, nil
}

func (w *mediaWorker) exchange(ctx context.Context, id uint64, c command) (s playbackState, err error) {
	b, e := json.Marshal(struct {
		ID      uint64  `json:"id"`
		Request command `json:"request"`
	}{id, c})
	if e != nil {
		return s, e
	}
	written := make(chan error, 1)
	go func() { _, e := w.in.Write(append(b, '\n')); written <- e }()
	select {
	case e := <-written:
		if e != nil {
			return s, errWorkerTransport
		}
	case <-w.done:
		return s, errWorkerTransport
	case <-ctx.Done():
		return s, errWorkerTransport
	}
	select {
	case line := <-w.lines:
		var response struct {
			ID    uint64        `json:"id"`
			State playbackState `json:"state"`
			Error string        `json:"error"`
		}
		if !strictJSON(line, &response) || response.ID != id || ctx.Err() != nil {
			return s, errWorkerTransport
		}
		if response.Error != "" {
			return s, errMedia
		}
		return response.State, nil
	case <-w.done:
		return s, errWorkerTransport
	case <-ctx.Done():
		return s, errWorkerTransport
	}
}
