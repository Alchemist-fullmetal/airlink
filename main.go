package main

import (
	"bufio"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type endpoint struct {
	Name string `json:"adapter"`
	IP   string `json:"ip"`
	Mode string `json:"mode"`
	URL  string `json:"url"`
}

func vpnIP(ip net.IP) bool {
	v := ip.To4()
	return v != nil && v[0] == 100 && v[1] >= 64 && v[1] <= 127
}

func addresses() []endpoint {
	var out []endpoint
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		aa, _ := i.Addrs()
		for _, a := range aa {
			ip, _, e := net.ParseCIDR(a.String())
			if e == nil && ip.To4() != nil && (ip.IsPrivate() || (vpnIP(ip) && strings.Contains(strings.ToLower(i.Name), "tailscale"))) {
				n := strings.ToLower(i.Name)
				mode := "other"
				if strings.Contains(n, "tailscale") && vpnIP(ip) {
					mode = "vpn"
				} else if strings.Contains(n, "bluetooth") {
					mode = "bluetooth"
				} else if strings.Contains(n, "wi-fi") || strings.Contains(n, "wifi") || strings.Contains(n, "wireless") || strings.Contains(n, "wlan") {
					mode = "wifi-router"
				}
				out = append(out, endpoint{Name: i.Name, IP: ip.String(), Mode: mode})
			}
		}
	}
	return out
}
func secret(n int) string {
	b := make([]byte, n)
	if _, e := rand.Read(b); e != nil {
		log.Fatal(e)
	}
	return hex.EncodeToString(b)
}
func equal(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		return false
	}
	return d.Decode(new(any)) == io.EOF
}
func main() {
	bind := flag.String("listen", "", "Explicit local IPv4 (diagnostic testing)")
	port := flag.Int("port", 8765, "HTTPS port")
	mode := flag.String("mode", "other", "Explicit adapter label")
	diagnostic := flag.Bool("diagnostic", false, "Disable all input")
	flag.Parse()
	fmt.Println("AIRLINK | v0.8.2 — Smart Remote\nHTTPS/WSS only. Use the AirLink trust certificate.")
	r := bufio.NewReader(os.Stdin)
	var selected []endpoint
	var vpnPeer string
	if *bind != "" {
		ip := net.ParseIP(*bind)
		if ip == nil || ip.To4() == nil || (!ip.IsPrivate() && !ip.IsLoopback()) {
			log.Fatal("Specific private or loopback IPv4 required")
		}
		selected = []endpoint{{Name: "Explicit address", IP: *bind, Mode: *mode}}
	} else {
		for len(selected) == 0 {
			aa := addresses()
			fmt.Println("\nAvailable local IPv4 adapters:")
			for i, a := range aa {
				fmt.Printf(" %d. %s [%s]\n", i+1, a.Name, a.IP)
			}
			fmt.Print("Select approved adapters (e.g. 1,2), R refresh, Q quit: ")
			s, e := r.ReadString('\n')
			if e != nil {
				return
			}
			s = strings.TrimSpace(s)
			if strings.EqualFold(s, "q") {
				return
			}
			seen := map[string]bool{}
			for _, part := range strings.Split(s, ",") {
				i, e := strconv.Atoi(strings.TrimSpace(part))
				if e != nil || i < 1 || i > len(aa) {
					selected = nil
					break
				}
				a := aa[i-1]
				if !seen[a.IP] {
					selected = append(selected, a)
					seen[a.IP] = true
				}
			}
		}
	}
	for _, a := range selected {
		if a.Mode == "vpn" {
			if len(selected) != 1 {
				log.Fatal("Select Tailscale alone for encrypted internet testing.")
			}
			fmt.Print("Enter your iPhone Tailscale IPv4 (100.x.x.x): ")
			line, e := r.ReadString('\n')
			if e != nil {
				return
			}
			ip := net.ParseIP(strings.TrimSpace(line))
			if !vpnIP(ip) || ip.String() == a.IP {
				log.Fatal("Valid iPhone Tailscale IPv4 required")
			}
			vpnPeer = ip.String()
		}
	}
	base := "/" + secret(16) + "/"
	origins := map[string]bool{}
	var listeners []net.Listener
	var eps []endpoint
	for _, a := range selected {
		ln, e := net.Listen("tcp4", net.JoinHostPort(a.IP, strconv.Itoa(*port)))
		if e != nil {
			fmt.Println("Cannot bind", a.Name, e)
			continue
		}
		origin := "https://" + canonicalAuthority(ln.Addr().String())
		origins[origin] = true
		a.URL = origin + base
		listeners = append(listeners, ln)
		eps = append(eps, a)
	}
	if len(eps) == 0 {
		log.Fatal("No listeners")
	}
	var ips []net.IP
	for _, a := range eps {
		ips = append(ips, net.ParseIP(a.IP))
	}
	dir, err := authorityDir()
	if err != nil {
		log.Fatal(err)
	}
	if *diagnostic {
		dir, err = os.MkdirTemp("", "airlink-diagnostic-")
		if err != nil {
			log.Fatal(err)
		}
		defer os.RemoveAll(dir)
	}
	tlsCfg, certPath, fingerprint, err := secureConfig(dir, ips)
	if err != nil {
		log.Fatal("Secure startup failed: ", err)
	}
	fmt.Println("Trust certificate (copy ONLY this .cer to your iPhone):", certPath)
	fmt.Println("Optional iPhone trust profile:", filepath.Join(dir, "AirLink-Trust.mobileconfig"))
	fmt.Println("SHA-256:", fingerprint)
	fmt.Println("Install the certificate via iPhone Settings, then enable full trust. See README. Never share authority.dat.")
	audit := newAudit(dir)
	audit.event("secure-server-start")
	files := newFileEngine()
	g := &guard{enabled: !*diagnostic && inputAvailable(), execute: executeInput, executeMedia: mediaActionContext, scoped: true, desktopOK: unlocked}
	g.watchWake = make(chan struct{}, 1)
	watchdogDone := make(chan struct{})
	go g.watchdog(watchdogDone)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	var shutdownOnce sync.Once
	shutdown := func() {
		shutdownOnce.Do(func() {
			close(watchdogDone)
			g.revoke()
			audit.event("server-stop")
			files.disable()
			stopMediaWorker()
			for _, ln := range listeners {
				ln.Close()
			}
		})
	}
	go func() { <-sig; shutdown() }()
	fmt.Println("\nOpen any of these exact URLs in Safari:")
	for _, a := range eps {
		fmt.Println(a.Name, a.URL)
		printConsoleQR(a.URL)
	}
	fmt.Println("Keep CMD open. Allow only approved trusted firewall networks; do not disable firewall.")
	if !g.enabled {
		fmt.Println("Diagnostic mode: input unavailable or disabled.")
	} else {
		fmt.Println("Choose permissions before pairing.")
	}
	stopAccess := func() {
		g.revoke()
		files.disable()
		stopMediaWorker()
		audit.event("session-revoked")
		fmt.Println("All remote controls and file access revoked.")
	}
	go func() {
		printMenu()
		for {
			fmt.Print("AirLink> ")
			line, e := r.ReadString('\n')
			if e != nil {
				shutdown()
				return
			}
			line = strings.TrimSpace(line)
			lower := strings.ToLower(line)
			switch lower {
			case "1":
				lower = "pair"
			case "2":
				fmt.Println("Choose allowed features: 1 Mouse, 2 Keyboard, 3 Media, 4 Read files, 5 Upload files, 6 Create/copy files, 7 Desktop viewing, 8 System monitoring, 9 Power/display controls, 10 Built-in application launcher, 11 App context. Empty = deny all. STOP = revoke.")
				choices, e := r.ReadString('\n')
				if e != nil {
					shutdown()
					return
				}
				if emergency(choices) {
					stopAccess()
					continue
				}
				p, ok := parsePermissions(choices)
				if !ok {
					fmt.Println("Invalid selection; unchanged.")
					continue
				}
				g.setPermissions(p)
				audit.event("permissions-changed")
				fmt.Println("Permissions updated; previous pairing revoked.")
				continue
			case "3":
				lower = "files"
			case "4":
				if g.enabled {
					manageFolders(r, files, audit, stopAccess)
				} else {
					fmt.Println("File access unavailable in diagnostic mode.")
				}
				continue
			case "5":
				lower = "files off"
			case "6":
				lower = "status"
			case "7":
				lower = "stop"
			case "0", "exit":
				shutdown()
				return
			case "help", "menu":
				printMenu()
				continue
			}
			if lower == "files where" {
				showFolders(files)
				continue
			}
			if lower == "files off" {
				files.disable()
				audit.event("folder-revoked")
				fmt.Println("File access disabled.")
				continue
			}
			if lower == "files" || strings.HasPrefix(lower, "files ") {
				if !g.enabled {
					fmt.Println("File access unavailable in diagnostic mode.")
					continue
				}
				var folder string
				if lower == "files" {
					home, err := os.UserHomeDir()
					if err != nil {
						fmt.Println("Cannot locate home folder.")
						continue
					}
					if err = files.approveWorkspace(home); err != nil {
						fmt.Println("Cannot approve workspace:", err)
					} else {
						audit.event("workspace-approved")
						showFolders(files)
					}
					continue
				} else {
					folder = strings.Trim(strings.TrimSpace(line[6:]), "\"")
				}
				if err := files.approveFolder(folder, false); err != nil {
					fmt.Println("File approval failed:", err)
				} else {
					audit.event("folder-approved")
					showFolders(files)
				}
				continue
			}
			switch lower {
			case "pair", "qrpair":
				if g.enabled {
					g.mu.Lock()
					configured := g.permissions != 0
					g.mu.Unlock()
					if !configured {
						fmt.Println("Choose permissions (2) first.")
						continue
					}
					if lower == "qrpair" && !qrConsoleAttached() {
						fmt.Println("QRPAIR needs a local interactive console (output must not be redirected).")
						continue
					}
					code := g.pairCode()
					if lower == "qrpair" {
						for _, a := range eps {
							fmt.Println("Scan privately, then tap Pair securely:", a.Name)
							printConsoleQR(a.URL + "#code=" + code)
						}
					} else {
						fmt.Println("One-time pairing code (2 minutes):", code)
					}
					audit.event("pairing-opened")
				}
			case "stop":
				stopAccess()
			case "status":
				g.mu.Lock()
				fmt.Printf("HTTPS server running | Paired: %t | Approved capability mask: %011b\n", g.active(g.session), g.permissions)
				g.mu.Unlock()
				fmt.Println("Restart if adapter IP changes. FILES WHERE shows the current folder.")
			}
		}
	}()
	var wg sync.WaitGroup
	for i, ln := range listeners {
		a := eps[i]
		origin := strings.TrimSuffix(a.URL, base)
		mux := http.NewServeMux()
		mux.HandleFunc(base, func(w http.ResponseWriter, r *http.Request) {
			if vpnPeer != "" {
				host, _, err := net.SplitHostPort(r.RemoteAddr)
				if err != nil || host != vpnPeer {
					w.WriteHeader(403)
					return
				}
			}
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Referrer-Policy", "no-referrer")
			all := []string{}
			for o := range origins {
				all = append(all, o, "wss://"+strings.TrimPrefix(o, "https://"))
			}
			w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'self'; script-src 'self'; img-src 'self' data: blob:; media-src 'self' blob: data:; manifest-src 'self'; connect-src 'self' "+strings.Join(all, " ")+"; base-uri 'none'; frame-ancestors 'none'")
			if !secureBoundary(r, origin, origins) {
				w.WriteHeader(403)
				return
			}
			o := r.Header.Get("Origin")
			if o != "" && !approvedOrigin(o, origins) {
				w.WriteHeader(403)
				return
			}
			if o != "" {
				w.Header().Set("Access-Control-Allow-Origin", o)
				w.Header().Set("Vary", "Origin")
				// CORS exposes response headers on the actual response, never on preflight alone.
				w.Header().Set("Access-Control-Expose-Headers", "Content-Length, X-AirLink-File-Size, X-AirLink-Chunk-SHA256, X-AirLink-Capture, X-AirLink-Capture-Ms, X-AirLink-Encode-Ms")
			}
			path := strings.TrimPrefix(r.URL.Path, base)
			peer := remoteIP(r)
			if peer == "" || (path != "pair" && !g.peerOK(peer)) {
				w.WriteHeader(403)
				return
			}
			if r.Method == "OPTIONS" && o != "" && (path == "ping" || path == "pair" || path == "keep" || path == "input" || path == "context-status" || path == "audio-status" || path == "playback-status" || path == "desktop-monitors" || path == "desktop-start" || path == "desktop-stop" || path == "desktop-frame" || strings.HasPrefix(path, "files-")) {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-AirLink-Session, X-AirLink-Chunk-SHA256")
				w.WriteHeader(204)
				return
			}
			if r.Method == "POST" && o != "" && strings.HasPrefix(path, "files-chunk-") {
				if (path == "files-chunk-write" && r.Header.Get("Content-Type") != "application/octet-stream") || (path != "files-chunk-write" && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")) {
					w.WriteHeader(415)
					return
				}
				files.chunkUpload(w, r, path, g)
				return
			}
			if r.Method == "POST" && o != "" && fileRoute(path) {
				if (path == "files-upload" && r.Header.Get("Content-Type") != "application/octet-stream") || (path != "files-upload" && !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")) {
					w.WriteHeader(415)
					return
				}
				if !g.enabled {
					w.WriteHeader(403)
					return
				}
				files.handle(w, r, path, g)
				return
			}
			send := func(v any) { w.Header().Set("Content-Type", "application/json"); json.NewEncoder(w).Encode(v) }
			if r.Method == "GET" {
				switch path {
				case "ws":
					if o == "" || r.URL.RawQuery != "" {
						w.WriteHeader(403)
						return
					}
					g.serveWS(w, r)
					return
				case "ping":
					send(map[string]any{"ok": true, "mode": a.Mode, "adapter": a.Name, "serverIP": a.IP})
					return
				case "endpoints":
					send(map[string]any{"endpoints": eps, "controls": g.enabled})
					return
				}
				if mime, ok := publicAssets[path]; ok {
					if path == "" {
						path = "index.html"
					}
					w.Header().Set("Content-Type", mime)
					w.Write(webFile(path))
					return
				}
			}
			if r.Method == "POST" && o != "" && strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				session := r.Header.Get("X-AirLink-Session")
				switch path {
				case "pair":
					var p struct {
						Code string `json:"code"`
					}
					if !decode(w, r, &p) {
						w.WriteHeader(400)
						return
					}
					s, ok := g.pairPeer(p.Code, peer)
					if !ok {
						w.WriteHeader(403)
						return
					}
					audit.event("pairing-accepted")
					send(map[string]any{"session": s, "permissions": g.granted(s)})
					return
				case "context-status":
					g.contextStatus(w, session, peer, foregroundCategory)
					return
				case "disconnect":
					if !g.authorized(session) {
						w.WriteHeader(403)
						return
					}
					g.revoke()
					send(map[string]bool{"ok": true})
					return
				case "system-status", "system-action":
					g.systemRoute(w, r, path, session)
					return
				case "desktop-start", "desktop-stop", "desktop-frame", "desktop-monitors":
					g.desktopRoute(w, r, path, session)
					return
				case "keep":
					if !g.keep(session) {
						w.WriteHeader(403)
						return
					}
					send(map[string]bool{"ok": true})
					return
				case "audio-status", "playback-status":
					if !g.allowed(session, permMedia) || !g.keep(session) {
						w.WriteHeader(403)
						return
					}
					var payload any
					if path == "audio-status" {
						payload = audioStatus()
					} else {
						ctx, ok := g.contextFor(session)
						if !ok {
							w.WriteHeader(403)
							return
						}
						payload = playbackStatusContext(ctx)
					}
					if !g.allowed(session, permMedia) {
						w.WriteHeader(403)
						return
					}
					send(payload)
					return
				case "input":
					var c command
					if !decode(w, r, &c) {
						w.WriteHeader(400)
						return
					}
					status := g.action(session, c)
					if status != 200 {
						w.WriteHeader(status)
						return
					}
					send(map[string]bool{"ok": true})
					return
				}
			}
			http.NotFound(w, r)
		})
		srv := &http.Server{Handler: mux, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 8 * time.Second, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 8192}
		wg.Add(1)
		go func(listener net.Listener) {
			defer wg.Done()
			log.Println(srv.Serve(tls.NewListener(listener, tlsCfg)))
		}(ln)
	}
	wg.Wait()
	shutdown()
}

//go:embed web
var webFS embed.FS

func webFile(name string) []byte {
	switch name {
	case "react.js":
		name = "sculpt/vendor/react.min.js"
	case "react-dom.js":
		name = "sculpt/vendor/react-dom.min.js"
	}
	b, e := webFS.ReadFile("web/" + name)
	if e != nil {
		panic(e)
	}
	return b
}
