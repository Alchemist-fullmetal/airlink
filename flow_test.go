package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A real HTTP handler with a deliberately short default response deadline.
// A progressing upload must still receive its verified save receipt.
func TestFlowSlowUploadResponse(t *testing.T) {
	root := shareTestDir(t)
	f := newFileEngine()
	if err := f.approve(root); err != nil {
		t.Fatal(err)
	}
	g := &guard{enabled: true, execute: func(command) error { return nil }}
	session, _ := g.pair(g.pairCode())
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { f.handle(w, r, "files-upload", g) }))
	srv.Config.WriteTimeout = 100 * time.Millisecond
	srv.Config.ReadTimeout = time.Second
	srv.Start()
	defer srv.Close()
	target, _ := json.Marshal(filePath{Path: []string{}, Generation: f.snapshot().generation})
	data := bytes.Repeat([]byte{1, 2, 3, 4}, 32768)
	for _, tc := range []struct {
		name       string
		incomplete bool
		status     int
	}{{"slow.bin", false, 200}} {
		r, w := io.Pipe()
		req, err := http.NewRequest("POST", srv.URL+"/?"+url.Values{"target": {string(target)}, "name": {tc.name}}.Encode(), r)
		if err != nil {
			t.Fatal(err)
		}
		req.ContentLength = int64(len(data))
		req.Header.Set("X-AirLink-Session", session)
		go func() {
			defer w.Close()
			_, _ = w.Write(data[:65536])
			time.Sleep(250 * time.Millisecond)
			if !tc.incomplete {
				_, _ = w.Write(data[65536:])
			}
		}()
		// net/http's client may return an error for a deliberately short body before receiving
		// the server response. Use a raw HTTP request for that condition in the existing tests.
		resp, err := srv.Client().Do(req)
		if tc.incomplete {
			if resp != nil {
				resp.Body.Close()
			}
			if _, e := os.Stat(filepath.Join(root, tc.name)); !os.IsNotExist(e) {
				t.Fatal("partial published")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		var receipt struct {
			Ok    bool `json:"ok"`
			Bytes int  `json:"bytes"`
		}
		err = json.NewDecoder(resp.Body).Decode(&receipt)
		resp.Body.Close()
		if err != nil || resp.StatusCode != tc.status || !receipt.Ok || receipt.Bytes != len(data) {
			t.Fatalf("receipt %v %v", receipt, err)
		}
		got, err := os.ReadFile(filepath.Join(root, tc.name))
		if err != nil || !bytes.Equal(data, got) {
			t.Fatal("upload corrupted", err)
		}
	}
}
