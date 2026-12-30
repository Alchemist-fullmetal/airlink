package main

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const wsMax = 2048

var wsSlots = make(chan struct{}, 8)
var errWS = errors.New("invalid websocket frame")
var errPeerClose = errors.New("websocket peer close")

type wsConn struct {
	conn          net.Conn
	r             *bufio.Reader
	mu            sync.Mutex
	authenticated bool
	closePayload  []byte
}

func headerToken(h, v string) bool {
	for _, s := range strings.Split(h, ",") {
		if strings.EqualFold(strings.TrimSpace(s), v) {
			return true
		}
	}
	return false
}
func strictJSON(b []byte, v any) bool {
	if !utf8.Valid(b) {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v) == nil && d.Decode(new(any)) == io.EOF
}
func (w *wsConn) frame() (byte, bool, []byte, error) {
	var h [2]byte
	if _, e := io.ReadFull(w.r, h[:]); e != nil {
		return 0, false, nil, e
	}
	op := h[0] & 15
	fin := h[0]&128 != 0
	n := int(h[1] & 127)
	if h[0]&112 != 0 || h[1]&128 == 0 || (op != 0 && op != 1 && op != 8 && op != 9 && op != 10) || (op >= 8 && (!fin || n > 125)) {
		return 0, false, nil, errWS
	}
	if n == 126 {
		var x [2]byte
		if _, e := io.ReadFull(w.r, x[:]); e != nil {
			return 0, false, nil, e
		}
		n = int(binary.BigEndian.Uint16(x[:]))
		if n < 126 {
			return 0, false, nil, errWS
		}
	}
	if n == 127 || n > wsMax {
		return 0, false, nil, errWS
	}
	var mask [4]byte
	if _, e := io.ReadFull(w.r, mask[:]); e != nil {
		return 0, false, nil, e
	}
	b := make([]byte, n)
	if _, e := io.ReadFull(w.r, b); e != nil {
		return 0, false, nil, e
	}
	for i := range b {
		b[i] ^= mask[i%4]
	}
	return op, fin, b, nil
}
func (w *wsConn) write(op byte, b []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(b) > 65535 {
		return errWS
	}
	h := []byte{128 | op}
	if len(b) < 126 {
		h = append(h, byte(len(b)))
	} else {
		h = append(h, 126, byte(len(b)>>8), byte(len(b)))
	}
	w.conn.SetWriteDeadline(time.Now().Add(time.Second))
	_, e := w.conn.Write(append(h, b...))
	if e != nil {
		w.conn.Close()
	}
	return e
}
func (w *wsConn) json(v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	return w.write(1, b)
}
func (w *wsConn) closeCode(code uint16) {
	var b [2]byte
	binary.BigEndian.PutUint16(b[:], code)
	_ = w.write(8, b[:])
}

// Reads bounded text messages including fragmented messages and interleaved controls.
func (w *wsConn) message() ([]byte, error) {
	var acc []byte
	fragment := false
	for {
		op, fin, b, e := w.frame()
		if e != nil {
			return nil, e
		}
		switch op {
		case 8:
			if len(b) == 1 {
				return nil, errWS
			}
			if len(b) >= 2 {
				code := binary.BigEndian.Uint16(b)
				if code < 1000 || code >= 5000 || code == 1004 || code == 1005 || code == 1006 || code == 1015 || (code >= 1016 && code < 3000) || !utf8.Valid(b[2:]) {
					return nil, errWS
				}
			}
			w.closePayload = b
			return nil, errPeerClose
		case 9:
			if e = w.write(10, b); e != nil {
				return nil, e
			}
			continue
		case 10:
			if w.authenticated {
				w.conn.SetReadDeadline(time.Now().Add(12 * time.Second))
			}
			continue
		case 1:
			if fragment {
				return nil, errWS
			}
			acc = b
			fragment = !fin
		case 0:
			if !fragment || len(acc)+len(b) > wsMax {
				return nil, errWS
			}
			acc = append(acc, b...)
			fragment = !fin
		}
		if fin {
			if !utf8.Valid(acc) {
				return nil, errWS
			}
			return acc, nil
		}
	}
}
func (g *guard) attachWS(s string, seq uint64, w *wsConn) bool { return g.attachWSPeer(s, seq, w, "") }
func (g *guard) attachWSPeer(s string, seq uint64, w *wsConn, peer string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.active(s) || seq <= g.seq || (g.scoped && g.peer != peer) {
		return false
	}
	g.seq = seq
	if g.socket != nil {
		g.socket.conn.Close()
	}
	if !g.releaseDragLocked() {
		return false
	}
	g.socket = w
	g.last = time.Now()
	return true
}
func (g *guard) detachWS(w *wsConn) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.socket == w {
		g.socket = nil
		g.releaseDragLocked()
	}
}
func (g *guard) socketActive(s string, w *wsConn) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.socket == w && g.active(s)
}
func (g *guard) serveWS(rw http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Sec-WebSocket-Key")
	decoded, e := base64.StdEncoding.DecodeString(key)
	if r.Method != "GET" || r.ProtoMajor != 1 || !headerToken(r.Header.Get("Connection"), "upgrade") || !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") || r.Header.Get("Sec-WebSocket-Version") != "13" || e != nil || len(decoded) != 16 {
		rw.WriteHeader(400)
		return
	}
	select {
	case wsSlots <- struct{}{}:
		defer func() { <-wsSlots }()
	default:
		rw.WriteHeader(429)
		return
	}
	hj, ok := rw.(http.Hijacker)
	if !ok {
		rw.WriteHeader(503)
		return
	}
	conn, buf, e := hj.Hijack()
	if e != nil {
		return
	}
	w := &wsConn{conn: conn, r: buf.Reader}
	defer conn.Close()
	defer g.detachWS(w)
	conn.SetDeadline(time.Now().Add(2 * time.Second))
	sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	buf.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + base64.StdEncoding.EncodeToString(sum[:]) + "\r\n\r\n")
	if buf.Flush() != nil {
		return
	}
	var a struct {
		Session string `json:"session"`
		Seq     uint64 `json:"seq"`
	}
	b, e := w.message()
	if e != nil || !strictJSON(b, &a) || !g.attachWSPeer(a.Session, a.Seq, w, remoteIP(r)) {
		w.closeCode(1008)
		return
	}
	if w.json(map[string]any{"type": "ready", "seq": a.Seq}) != nil {
		return
	}
	w.authenticated = true
	done := make(chan struct{})
	defer close(done)
	go func() {
		t := time.NewTicker(4 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				if !g.socketActive(a.Session, w) {
					conn.Close()
					return
				}
				if w.write(9, nil) != nil {
					return
				}
			}
		}
	}()
	for {
		conn.SetReadDeadline(time.Now().Add(12 * time.Second))
		b, e = w.message()
		if e != nil {
			g.detachWS(w)
			if e == errPeerClose {
				_ = w.write(8, w.closePayload)
			} else if e == errWS {
				w.closeCode(1002)
			}
			return
		}
		var c command
		if !strictJSON(b, &c) {
			g.detachWS(w)
			w.closeCode(1007)
			return
		}
		status, run := g.admit(a.Session, c, w)
		ack := func(seq uint64, status int) { _ = w.json(map[string]any{"type": "ack", "seq": seq, "status": status}) }
		if run != nil {
			go func(seq uint64, run func() int) { ack(seq, run()) }(c.Seq, run)
		} else {
			if w.json(map[string]any{"type": "ack", "seq": c.Seq, "status": status}) != nil {
				return
			}
		}
		if status == 403 {
			return
		}
	}
}
