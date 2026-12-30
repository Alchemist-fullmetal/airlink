package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

// Fake persistent NDJSON subprocess: no WinRT or physical OS input is invoked.
func TestMediaWorkerHelper(t *testing.T) {
	if os.Getenv("AIRLINK_TEST_WORKER") != "1" {
		return
	}
	sc := bufio.NewScanner(os.Stdin)
	n := 0
	for sc.Scan() {
		var q struct {
			ID      uint64  `json:"id"`
			Request command `json:"request"`
		}
		if json.Unmarshal(sc.Bytes(), &q) != nil {
			os.Exit(2)
		}
		n++
		switch q.Request.Kind {
		case "hang":
			time.Sleep(10 * time.Second)
		case "exit":
			os.Exit(3)
		case "bad":
			fmt.Println(`{"id":999,"state":{}}`)
		case "reject":
			fmt.Printf("{\"id\":%d,\"error\":\"unsupported\"}\n", q.ID)
		default:
			fmt.Printf("{\"id\":%d,\"state\":{\"available\":true,\"position\":%d}}\n", q.ID, n)
		}
	}
	os.Exit(0)
}
func fakeMediaWorker(t *testing.T, ctx context.Context) *mediaWorker {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestMediaWorkerHelper$")
	cmd.Env = append(os.Environ(), "AIRLINK_TEST_WORKER=1")
	w, e := startWorker(ctx, cmd)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		w.stop()
		select {
		case <-w.done:
		case <-time.After(3 * time.Second):
			t.Error("worker not reaped")
		}
	})
	return w
}
func TestPersistentMediaWorkerTransport(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := fakeMediaWorker(t, ctx)
	for i := 1; i <= 2; i++ {
		s, e := w.exchange(ctx, uint64(i), command{Kind: "status"})
		if e != nil || s.Position != i {
			t.Fatalf("reuse failed %v %v", s, e)
		}
	}
	if _, e := w.exchange(ctx, 3, command{Kind: "reject"}); e != errMedia {
		t.Fatal(e)
	}
	if s, e := w.exchange(ctx, 4, command{Kind: "status"}); e != nil || s.Position != 4 {
		t.Fatal("rejection killed worker", s, e)
	}
	if _, e := w.exchange(ctx, 5, command{Kind: "bad"}); e != errWorkerTransport {
		t.Fatal("mismatched reply accepted", e)
	}
}
func TestWorkerTimeoutAndCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := fakeMediaWorker(t, ctx)
	deadline, stop := context.WithTimeout(ctx, 120*time.Millisecond)
	defer stop()
	if _, e := w.exchange(deadline, 1, command{Kind: "hang"}); e != errWorkerTransport {
		t.Fatal(e)
	}
	w.stop()
	select {
	case <-w.done:
	case <-time.After(time.Second):
		t.Fatal("timed out worker not reaped")
	}
	w2 := fakeMediaWorker(t, ctx)
	if _, e := w2.exchange(ctx, 2, command{Kind: "status"}); e != nil {
		t.Fatal("restart", e)
	}
	cancel()
	select {
	case <-w2.done:
	case <-time.After(time.Second):
		t.Fatal("revoked worker alive")
	}
}
