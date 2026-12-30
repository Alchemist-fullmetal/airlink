package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"net"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestScopedSessions(t *testing.T) {
	desktop := true
	calls := 0
	g := &guard{enabled: true, scoped: true, desktopOK: func() bool { return desktop }, execute: func(command) error { calls++; return nil }}
	if _, ok := g.pairPeer(g.pairCode(), "192.168.1.2"); ok {
		t.Fatal("default allow")
	}
	g.setPermissions(permRead)
	s, ok := g.pairPeer(g.pairCode(), "192.168.1.2")
	if !ok {
		t.Fatal("pair failed")
	}
	if g.peerOK("192.168.1.3") || !g.peerOK("192.168.1.2") || !g.allowed(s, permRead) || g.allowed(s, permUpload) {
		t.Fatal("wrong scope or peer")
	}
	for i, c := range []command{{Kind: "move"}, {Kind: "left"}, {Kind: "key", Key: "a"}, {Kind: "key", Key: "play"}, {Kind: "volume", DY: 80}, {Kind: "text", Text: "hi"}} {
		c.Seq = uint64(i + 1)
		if g.action(s, c) != 403 {
			t.Fatal("cross-feature", c)
		}
	}
	if calls != 0 {
		t.Fatal("denied command executed")
	}
	g.setPermissions(permMouse)
	if g.authorized(s) {
		t.Fatal("old scope survived")
	}
	s, _ = g.pairPeer(g.pairCode(), "192.168.1.2")
	if g.action(s, command{Kind: "drag-start", Seq: 1}) != 200 {
		t.Fatal("drag denied")
	}
	desktop = false
	g.expireDrag()
	if g.authorized(s) || g.session != "" || g.dragHeld {
		t.Fatal("desktop lock did not revoke")
	}
	desktop = true
	if g.authorized(s) {
		t.Fatal("unlock revived old session")
	}
	g.setPermissions(permMedia)
	s, _ = g.pairPeer(g.pairCode(), "192.168.1.2")
	if g.action(s, command{Kind: "key", Key: "play", Seq: 1}) != 200 || g.action(s, command{Kind: "key", Key: "a", Seq: 2}) != 403 || g.action(s, command{Kind: "key", Key: "play", Mods: []string{"ctrl"}, Seq: 3}) != 403 {
		t.Fatal("media scope")
	}
}
func TestSecureCertificateAndBoundary(t *testing.T) {
	d := t.TempDir()
	ip := net.ParseIP("127.0.0.1")
	cfg, path, fp, e := secureConfig(d, []net.IP{ip})
	if e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	root, e := x509.ParseCertificate(raw)
	if e != nil {
		t.Fatal(e)
	}
	pool := x509.NewCertPool()
	pool.AddCert(root)
	leaf, e := x509.ParseCertificate(cfg.Certificates[0].Certificate[0])
	if e != nil {
		t.Fatal(e)
	}
	if _, e = leaf.Verify(x509.VerifyOptions{Roots: pool, DNSName: ip.String()}); e != nil {
		t.Fatal(e)
	}
	if _, e = leaf.Verify(x509.VerifyOptions{Roots: pool, DNSName: "127.0.0.2"}); e == nil {
		t.Fatal("unapproved IP trusted")
	}
	if cfg.MinVersion != tls.VersionTLS12 {
		t.Fatal("TLS version")
	}
	_, _, fp2, e := secureConfig(d, []net.IP{net.ParseIP("127.0.0.2")})
	if e != nil || fp2 != fp {
		t.Fatal("authority not stable", e)
	}
	o := "https://127.0.0.1:8765"
	origins := map[string]bool{o: true}
	r := httptest.NewRequest("GET", o+"/", nil)
	if !secureBoundary(r, o, origins) {
		t.Fatal("TLS denied")
	}
	r.TLS = nil
	if secureBoundary(r, o, origins) {
		t.Fatal("plaintext accepted")
	}
	r.TLS = &tls.ConnectionState{}
	r.Header.Set("Origin", "https://evil.example")
	if secureBoundary(r, o, origins) {
		t.Fatal("bad origin")
	}
	r.Header.Del("Origin")
	r.Host = "evil.example"
	if secureBoundary(r, o, origins) {
		t.Fatal("bad host")
	}
}
func TestFileScopesAndHardlink(t *testing.T) {
	d := shareTestDir(t)
	outside := shareTestDir(t)
	os.WriteFile(filepath.Join(outside, "secret"), []byte("secret"), 0600)
	if e := os.Link(filepath.Join(outside, "secret"), filepath.Join(d, "linked")); e != nil {
		t.Fatal(e)
	}
	f := newFileEngine()
	if e := f.approve(d); e != nil {
		t.Fatal(e)
	}
	g := &guard{enabled: true, scoped: true, execute: func(command) error { return nil }}
	g.setPermissions(permRead)
	s, _ := g.pairPeer(g.pairCode(), "127.0.0.1")
	call := func(route, query string, b []byte) int {
		r := httptest.NewRequest("POST", "https://localhost/"+route+query, bytes.NewReader(b))
		r.Header.Set("X-AirLink-Session", s)
		w := httptest.NewRecorder()
		f.handle(w, r, route, g)
		return w.Code
	}
	p, _ := json.Marshal(filePath{Generation: f.snapshot().generation})
	q := "?" + url.Values{"target": {string(p)}, "name": {"x.txt"}}.Encode()
	if call("files-upload", q, []byte("x")) != 403 || call("files-list", "", p) != 200 {
		t.Fatal("read-only scope")
	}
	linked, _ := json.Marshal(filePath{Generation: f.snapshot().generation, Path: []string{"linked"}})
	if call("files-download", "", linked) == 200 {
		t.Fatal("hardlink exposed")
	}
	g.setPermissions(permUpload)
	s, _ = g.pairPeer(g.pairCode(), "127.0.0.1")
	if call("files-list", "", p) != 403 || call("files-download", "", linked) != 403 || call("files-upload", q, []byte("x")) != 200 {
		t.Fatal("upload-only scope")
	}
	bad := "?" + url.Values{"target": {`{"generation":1,"path":[],"extra":true}`}, "name": {"bad.txt"}}.Encode()
	if call("files-upload", bad, []byte("x")) != 400 {
		t.Fatal("unknown field allowed")
	}
}

func TestDefaultHTTPSPort(t *testing.T) {
	for _, origin := range []string{"https://127.0.0.1", "https://127.0.0.1:443"} {
		allowed := map[string]bool{origin: true, "https://127.0.0.2:443": true}
		for _, c := range []struct {
			host, source string
			want         bool
		}{
			{"127.0.0.1", "https://127.0.0.1", true}, {"127.0.0.1:443", "https://127.0.0.1:443", true},
			{"127.0.0.1", "https://127.0.0.2", true}, {"127.0.0.1:8765", "https://127.0.0.1", false},
			{"127.0.0.1", "http://127.0.0.1", false}, {"127.0.0.1", "https://127.0.0.1:444", false},
			{"127.0.0.1", "https://127.0.0.1/path", false}, {"127.0.0.1", "https://evil@127.0.0.1", false},
			{"127.0.0.1", "https://127.0.0.1?", false}, {"127.0.0.1", "null", false},
			{"127.0.0.1:0443", "https://127.0.0.1", false}, {"127.0.0.1.evil", "https://127.0.0.1", false},
		} {
			r := httptest.NewRequest("GET", origin+"/", nil)
			r.Host = c.host
			r.Header.Set("Origin", c.source)
			if secureBoundary(r, origin, allowed) != c.want {
				t.Errorf("%s %+v", origin, c)
			}
		}
	}
	r := httptest.NewRequest("GET", "https://127.0.0.1/", nil)
	r.Header.Add("Origin", "https://127.0.0.1")
	r.Header.Add("Origin", "https://127.0.0.1")
	if secureBoundary(r, "https://127.0.0.1", map[string]bool{"https://127.0.0.1": true}) {
		t.Fatal("duplicate origins")
	}
}
