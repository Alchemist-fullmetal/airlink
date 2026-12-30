package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func masked(op byte, b []byte) []byte {
	h := []byte{op}
	n := len(b)
	if n < 126 {
		h = append(h, 128|byte(n))
	} else {
		h = append(h, 254, byte(n>>8), byte(n))
	}
	m := []byte{1, 2, 3, 4}
	h = append(h, m...)
	for i, x := range b {
		h = append(h, x^m[i%4])
	}
	return h
}
func wsRead(t *testing.T, r *bufio.Reader) map[string]any {
	t.Helper()
	for {
		h := make([]byte, 2)
		if _, e := io.ReadFull(r, h); e != nil {
			t.Fatal(e)
		}
		n := int(h[1])
		if n == 126 {
			var x uint16
			binary.Read(r, binary.BigEndian, &x)
			n = int(x)
		}
		b := make([]byte, n)
		if _, e := io.ReadFull(r, b); e != nil {
			t.Fatal(e)
		}
		if h[0] == 0x89 {
			continue
		}
		var m map[string]any
		if e := json.Unmarshal(b, &m); e != nil {
			t.Fatalf("bad reply %s: %v", b, e)
		}
		return m
	}
}
func wsDial(t *testing.T, srv *httptest.Server) (net.Conn, *bufio.Reader) {
	t.Helper()
	addr := strings.TrimPrefix(strings.TrimPrefix(srv.URL, "http://"), "https://")
	var c net.Conn
	var e error
	if strings.HasPrefix(srv.URL, "https://") {
		cfg := srv.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
		c, e = tls.Dial("tcp", addr, cfg)
	} else {
		c, e = net.Dial("tcp", addr)
	}
	if e != nil {
		t.Fatal(e)
	}
	c.SetDeadline(time.Now().Add(4 * time.Second))
	fmt.Fprintf(c, "GET / HTTP/1.1\r\nHost: %s\r\nOrigin: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n\r\n", addr, srv.URL)
	r := bufio.NewReader(c)
	line, e := r.ReadString('\n')
	if e != nil || !strings.Contains(line, "101") {
		t.Fatalf("upgrade %s %v", line, e)
	}
	for {
		line, e = r.ReadString('\n')
		if e != nil {
			t.Fatal(e)
		}
		if line == "\r\n" {
			break
		}
	}
	return c, r
}
func wsJSON(t *testing.T, c net.Conn, v any) {
	t.Helper()
	b, _ := json.Marshal(v)
	if _, e := c.Write(masked(0x81, b)); e != nil {
		t.Fatal(e)
	}
}
func TestWSRateReplayAndDisconnect(t *testing.T) {
	released := make(chan struct{}, 4)
	g := &guard{enabled: true, execute: func(c command) error {
		if c.Kind == "drag-end" {
			released <- struct{}{}
		}
		return nil
	}}
	s, _ := g.pair(g.pairCode())
	srv := httptest.NewServer(http.HandlerFunc(g.serveWS))
	defer srv.Close()
	c, r := wsDial(t, srv)
	defer c.Close()
	wsJSON(t, c, map[string]any{"session": s, "seq": 1})
	if wsRead(t, r)["type"] != "ready" {
		t.Fatal("auth")
	}
	for i := 2; i <= 121; i++ {
		wsJSON(t, c, command{Kind: "move", Seq: uint64(i), DX: 1})
		if wsRead(t, r)["status"] != float64(200) {
			t.Fatal("motion cap early", i)
		}
	}
	wsJSON(t, c, command{Kind: "move", Seq: 122, DX: 1})
	if wsRead(t, r)["status"] != float64(429) {
		t.Fatal("motion cap")
	}
	if g.action(s, command{Kind: "move", Seq: 122}) != 400 {
		t.Fatal("cross transport replay")
	}
	if g.action(s, command{Kind: "move", Seq: 123}) != 429 {
		t.Fatal("cross transport cap")
	}
	wsJSON(t, c, command{Kind: "drag-start", Seq: 124})
	if wsRead(t, r)["status"] != float64(200) {
		t.Fatal("drag")
	}
	c.Close()
	select {
	case <-released:
	case <-time.After(300 * time.Millisecond):
		t.Fatal("drag not released on socket close")
	}
}
func TestWSOldSocketAndRevoke(t *testing.T) {
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	srv := httptest.NewServer(http.HandlerFunc(g.serveWS))
	defer srv.Close()
	a, ar := wsDial(t, srv)
	defer a.Close()
	wsJSON(t, a, map[string]any{"session": s, "seq": 1})
	wsRead(t, ar)
	b, br := wsDial(t, srv)
	defer b.Close()
	wsJSON(t, b, map[string]any{"session": s, "seq": 2})
	wsRead(t, br)
	wsJSON(t, b, command{Kind: "drag-start", Seq: 3})
	wsRead(t, br)
	a.Close()
	time.Sleep(30 * time.Millisecond)
	g.mu.Lock()
	held := g.dragHeld
	g.mu.Unlock()
	if !held {
		t.Fatal("old socket released new drag")
	}
	g.revoke()
	if g.authorized(s) {
		t.Fatal("still active")
	}
	if _, e := br.ReadByte(); e == nil {
		t.Fatal("socket remained open")
	}
}
func TestWSInvalidFrames(t *testing.T) {
	for _, b := range [][]byte{{0x81, 0x01, 'x'}, {0xC1, 0x80, 1, 2, 3, 4}, {0x81, 254, 8, 1, 1, 2, 3, 4}, {0x09, 0x80, 1, 2, 3, 4}} {
		a, c := net.Pipe()
		go func() { defer a.Close(); a.Write(b) }()
		w := &wsConn{conn: c, r: bufio.NewReader(c)}
		_, _, _, e := w.frame()
		c.Close()
		if e == nil {
			t.Fatalf("accepted %v", b)
		}
	}
}
func TestSlowMediaDoesNotBlockSafety(t *testing.T) {
	started := make(chan struct{})
	finished := make(chan int, 1)
	g := &guard{enabled: true, execute: func(command) error { return nil }, executeMedia: func(ctx context.Context, c command) error { close(started); <-ctx.Done(); return ctx.Err() }}
	s, _ := g.pair(g.pairCode())
	go func() { finished <- g.action(s, command{Kind: "seek", MediaID: "x", Seq: 1}) }()
	<-started
	done := make(chan struct{})
	go func() {
		if g.action(s, command{Kind: "drag-start", Seq: 2}) != 200 {
			t.Error("drag blocked")
		}
		g.revoke()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(300 * time.Millisecond):
		t.Fatal("safety blocked by media")
	}
	select {
	case st := <-finished:
		if st != 403 {
			t.Fatal(st)
		}
	case <-time.After(300 * time.Millisecond):
		t.Fatal("media not cancelled")
	}
}

func TestWSFallbackTakesDragOwnership(t *testing.T) {
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	srv := httptest.NewServer(http.HandlerFunc(g.serveWS))
	defer srv.Close()
	c, r := wsDial(t, srv)
	defer c.Close()
	wsJSON(t, c, map[string]any{"session": s, "seq": 1})
	wsRead(t, r)
	wsJSON(t, c, command{Kind: "drag-start", Seq: 2})
	wsRead(t, r)
	if g.action(s, command{Kind: "drag-start", Seq: 3}) != 200 {
		t.Fatal("fallback cannot take over")
	}
	c.Close()
	time.Sleep(25 * time.Millisecond)
	g.mu.Lock()
	held := g.dragHeld
	g.mu.Unlock()
	if !held {
		t.Fatal("old connection released fallback drag")
	}
	g.revoke()
}
func TestWSAuthAndStrictJSON(t *testing.T) {
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	srv := httptest.NewServer(http.HandlerFunc(g.serveWS))
	defer srv.Close()
	for _, q := range []any{map[string]any{"session": "wrong", "seq": 1}, map[string]any{"session": s, "seq": 0}, map[string]any{"session": s, "seq": 1, "extra": true}} {
		c, r := wsDial(t, srv)
		wsJSON(t, c, q)
		b, e := r.ReadByte()
		if e != nil || b != 0x88 {
			t.Fatalf("expected policy close %x %v", b, e)
		}
		c.Close()
	}
	c, r := wsDial(t, srv)
	defer c.Close()
	wsJSON(t, c, map[string]any{"session": s, "seq": 1})
	wsRead(t, r)
	b := []byte(`{"kind":"left","seq":2,"unknown":true}`)
	c.Write(masked(0x81, b))
	if x, e := r.ReadByte(); e != nil || x != 0x88 {
		t.Fatalf("unknown fields accepted %x %v", x, e)
	}
}
func TestHTTPCombinedCap(t *testing.T) {
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	for i := 1; i <= 44; i++ {
		if g.action(s, command{Kind: "move", Seq: uint64(i)}) != 200 {
			t.Fatal(i)
		}
	}
	if g.action(s, command{Kind: "left", Seq: 45}) != 200 || g.action(s, command{Kind: "left", Seq: 46}) != 429 {
		t.Fatal("HTTP total cap not retained")
	}
}

func TestScopedWSS(t *testing.T) {
	g := &guard{enabled: true, scoped: true, execute: func(command) error { return nil }}
	g.setPermissions(permRead)
	s, _ := g.pairPeer(g.pairCode(), "127.0.0.1")
	srv := httptest.NewTLSServer(http.HandlerFunc(g.serveWS))
	defer srv.Close()
	c, r := wsDial(t, srv)
	defer c.Close()
	wsJSON(t, c, map[string]any{"session": s, "seq": 1})
	if wsRead(t, r)["type"] != "ready" {
		t.Fatal("WSS auth")
	}
	wsJSON(t, c, command{Kind: "left", Seq: 2})
	if wsRead(t, r)["status"] != float64(403) {
		t.Fatal("file scope escalated to input")
	}
	g.setPermissions(permMouse)
	s, _ = g.pairPeer(g.pairCode(), "127.0.0.2")
	other, rr := wsDial(t, srv)
	defer other.Close()
	wsJSON(t, other, map[string]any{"session": s, "seq": 1})
	if b, e := rr.ReadByte(); e != nil || b != 0x88 {
		t.Fatal("wrong peer accepted", b, e)
	}
}
