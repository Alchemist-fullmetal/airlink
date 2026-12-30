package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestQRReference(t *testing.T) {
	// Independent byte-mode v1-L vector generated with ReportLab qrencoder.
	want := []byte{64, 84, 132, 84, 196, 196, 240, 236, 17, 236, 17, 236, 17, 236, 17, 236, 17, 236, 17, 77, 42, 211, 187, 159, 32, 132}
	if got := qrWords([]byte("HELLO"), qrSpecs[0]); !bytes.Equal(got, want) {
		t.Fatalf("reference codewords: %v", got)
	}
	for i, s := range qrSpecs {
		p := strings.Repeat("x", s.data-2)
		a, e := qrEncode(p)
		if e != nil || len(a) != 21+4*i {
			t.Fatal("version capacity", i)
		}
		n := len(a)
		for _, xy := range [][2]int{{3, 3}, {n - 4, 3}, {3, n - 4}, {8, n - 8}} {
			if !a[xy[1]][xy[0]] {
				t.Fatal("missing pattern", i, xy)
			}
		}
		if a[3][5] || a[3][7] || a[6][9] {
			t.Fatal("finder separator or light timing module")
		}
		if i > 0 && (!a[n-7][n-7] || a[n-7][n-6]) {
			t.Fatal("alignment pattern")
		}
	}
	if _, e := qrEncode(strings.Repeat("z", 135)); e == nil {
		t.Fatal("accepted oversized")
	}
	if _, e := qrEncode(strings.Repeat("界", 45)); e == nil {
		t.Fatal("counted chars not bytes")
	}
}
func TestQRRenderAndFixtures(t *testing.T) {
	dir := os.Getenv("AIRLINK_QR_FIXTURES")
	for i, p := range []string{"HELLO", "https://127.0.0.1:9090/", strings.Repeat("C", 41), "https://127.0.0.1:9090/0123456789abcdef0123456789abcdef/#code=0011ffee", strings.Repeat("E", 105), strings.Repeat("F", 134)} {
		a, _ := qrEncode(p)
		for _, ascii := range []bool{false, true} {
			render := qrRender(a, ascii)
			lines := strings.Split(strings.TrimSuffix(render, "\n"), "\n")
			if ascii && len(lines) != len(a)+8 || !ascii && len(lines) != (len(a)+9)/2 {
				t.Fatal("quiet zone/rows")
			}
			if dir != "" {
				if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d-%t.txt", i, ascii)), []byte(render), 0600); err != nil {
					t.Fatal(err)
				}
			}
		}
		if dir != "" {
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d.payload", i)), []byte(p), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestQRPairCodeLifecycle(t *testing.T) {
	g := &guard{enabled: true, scoped: true, permissions: permMouse, desktopOK: func() bool { return true }}
	one := g.pairCode()
	if len(one) != 8 {
		t.Fatal("code length")
	}
	two := g.pairCode()
	if _, ok := g.pairPeer(one, "local"); ok && one != two {
		t.Fatal("old code active")
	}
	if one == two {
		two = g.pairCode()
	} // a random collision does not change the TTL/single-use rules.
	if _, ok := g.pairPeer(two, "local"); !ok {
		t.Fatal("current code not accepted")
	}
	if _, ok := g.pairPeer(two, "local"); ok {
		t.Fatal("reuse")
	}
	_ = g.pairCode()
	g.codeUntil = time.Now().Add(-time.Second)
	if _, ok := g.pairPeer(g.code, "local"); ok {
		t.Fatal("expired")
	}
	code := g.pairCode()
	for i := 0; i < 5; i++ {
		g.pairPeer("not-a-code", "local")
	}
	if _, ok := g.pairPeer(code, "local"); ok {
		t.Fatal("attempt limit")
	}
}
