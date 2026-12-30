package main

import (
	"testing"
	"time"
)

func TestGuard(t *testing.T) {
	n := 0
	g := &guard{enabled: true, execute: func(c command) error { n++; return nil }}
	c := command{Kind: "move", DX: 2, Seq: 1}
	if g.action("", c) != 403 {
		t.Fatal("unauthenticated")
	}
	code := g.pairCode()
	if _, ok := g.pair("wrong"); ok {
		t.Fatal("wrong code")
	}
	s, ok := g.pair(code)
	if !ok {
		t.Fatal("valid pair")
	}
	if _, ok = g.pair(code); ok {
		t.Fatal("reused code")
	}
	if g.action(s, c) != 200 || g.action(s, c) != 400 || n != 1 {
		t.Fatal("command/replay")
	}
	c.Seq = 2
	c.DX = 151
	if g.action(s, c) != 400 {
		t.Fatal("bounds")
	}
	if g.action(s, command{Kind: "shell", Seq: 3}) != 400 {
		t.Fatal("shell")
	}
	g.last = time.Now().Add(-16 * time.Second)
	if g.keep(s) || g.action(s, command{Kind: "left", Seq: 4}) != 403 {
		t.Fatal("expired")
	}
	code = g.pairCode()
	s, _ = g.pair(code)
	g.revoke()
	if g.keep(s) {
		t.Fatal("revoked")
	}
}
func TestRateAndPairLimit(t *testing.T) {
	g := &guard{enabled: true, execute: func(c command) error { return nil }}
	code := g.pairCode()
	for i := 0; i < 5; i++ {
		g.pair("wrong")
	}
	if _, ok := g.pair(code); ok {
		t.Fatal("attempt cap")
	}
	s, _ := g.pair(g.pairCode())
	for i := 1; i <= 45; i++ {
		if g.action(s, command{Kind: "left", Seq: uint64(i)}) != 200 {
			t.Fatal("rate too early")
		}
	}
	if g.action(s, command{Kind: "left", Seq: 46}) != 429 {
		t.Fatal("rate cap")
	}
}
func TestKeyboard(t *testing.T) {
	for _, k := range []string{"a", "z", "0", "9", "f1", "f12", "delete", "home", "num9", "numdiv", "backslash"} {
		if !(command{Kind: "key", Key: k, Mods: []string{"ctrl", "shift"}}).valid() {
			t.Fatal(k)
		}
	}
	for _, c := range []command{{Kind: "key", Key: "unknown"}, {Kind: "key", Key: "a", Mods: []string{"ctrl", "ctrl"}}, {Kind: "key", Key: "a", Mods: []string{"bogus"}}, {Kind: "text", Text: "hello", Mods: []string{"alt"}}} {
		if c.valid() {
			t.Fatal(c)
		}
	}
}

func TestGestureMediaCommands(t *testing.T) {
	for _, c := range []command{{Kind: "double-right"}, {Kind: "scroll", DX: -5, DY: 5}, {Kind: "volume", DY: 0}, {Kind: "volume", DY: 100}, {Kind: "mute-set", DY: 1}, {Kind: "seek", DY: 90, MediaID: "player|track"}} {
		if !c.valid() {
			t.Fatalf("valid command rejected: %+v", c)
		}
	}
	for _, c := range []command{{Kind: "scroll", DX: 6}, {Kind: "volume", DY: -1}, {Kind: "volume", DY: 101}, {Kind: "mute-set", DY: 2}, {Kind: "seek", DY: 90}, {Kind: "seek", DY: -1, MediaID: "x"}, {Kind: "seek", DY: 604801, MediaID: "x"}, {Kind: "volume", DY: 30, Mods: []string{"ctrl"}}} {
		if c.valid() {
			t.Fatalf("invalid command accepted: %+v", c)
		}
	}
}

func TestDragLease(t *testing.T) {
	var calls []string
	g := &guard{enabled: true, execute: func(c command) error { calls = append(calls, c.Kind); return nil }}
	s, _ := g.pair(g.pairCode())
	if g.action(s, command{Kind: "drag-start", Seq: 1}) != 200 || !g.dragHeld {
		t.Fatal("start")
	}
	if g.action(s, command{Kind: "drag-keep", Seq: 2}) != 200 {
		t.Fatal("keep")
	}
	if g.action(s, command{Kind: "left", Seq: 3}) != 409 {
		t.Fatal("click during drag")
	}
	if g.action(s, command{Kind: "move", Seq: 4, DX: 3}) != 200 {
		t.Fatal("move")
	}
	g.dragUntil = time.Now().Add(-time.Millisecond)
	g.expireDrag()
	if g.dragHeld || calls[len(calls)-1] != "drag-end" {
		t.Fatal("lease release")
	}
	if g.action(s, command{Kind: "drag-keep", Seq: 5}) != 409 {
		t.Fatal("expired keep")
	}
	if g.action(s, command{Kind: "drag-start", Seq: 6}) != 200 {
		t.Fatal("second start")
	}
	g.revoke()
	if g.dragHeld || calls[len(calls)-1] != "drag-end" {
		t.Fatal("revoke release")
	}
	if g.action(s, command{Kind: "drag-start", Seq: 7}) != 403 {
		t.Fatal("unauth drag")
	}
}
func TestDragExplicitReleaseAndPair(t *testing.T) {
	g := &guard{enabled: true, execute: func(c command) error { return nil }}
	s, _ := g.pair(g.pairCode())
	g.action(s, command{Kind: "drag-start", Seq: 1})
	g.count = 45
	if g.action(s, command{Kind: "drag-end", Seq: 2}) != 200 || g.dragHeld {
		t.Fatal("release rate limited")
	}
	g.count = 0
	g.action(s, command{Kind: "drag-start", Seq: 3})
	g.pairCode()
	if g.dragHeld {
		t.Fatal("new pairing did not release")
	}
}
