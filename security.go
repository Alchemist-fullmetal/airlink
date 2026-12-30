package main

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type permission uint16

const (
	permMouse permission = 1 << iota
	permKeyboard
	permMedia
	permRead
	permUpload
	permManage
	permDesktop
	permMonitor
	permSystem
	permApps
	permContext
	permAll = permContext | permMonitor | permSystem | permApps | permDesktop | permMouse | permKeyboard | permMedia | permRead | permUpload | permManage
)

func commandPermission(c command) permission {
	switch c.Kind {
	case "absolute":
		return permMouse | permDesktop
	case "move", "scroll", "left", "right", "double", "double-right", "drag-start", "drag-keep", "drag-end":
		return permMouse
	case "key":
		if len(c.Mods) == 0 {
			switch c.Key {
			case "play", "next", "previous", "mute", "volumeup", "volumedown":
				return permMedia
			}
		}
		return permKeyboard
	case "text":
		return permKeyboard
	case "volume", "mute-set", "seek", "media-action":
		return permMedia
	}
	return 0
}
func (g *guard) allowsLocked(p permission) bool {
	return p != 0 && (!g.scoped || g.sessionPermissions&p == p)
}
func (g *guard) allowed(s string, p permission) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.active(s) && g.allowsLocked(p)
}
func (g *guard) setPermissions(p permission) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.invalidateLocked()
	g.session = ""
	g.code = ""
	g.permissions = p
}
func (g *guard) peerOK(peer string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return !g.scoped || g.session == "" || g.peer == peer
}
func (g *guard) granted(s string) map[string]bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := map[string]bool{}
	for k, p := range map[string]permission{"mouse": permMouse, "keyboard": permKeyboard, "media": permMedia, "read": permRead, "upload": permUpload, "manage": permManage, "desktop": permDesktop, "monitor": permMonitor, "system": permSystem, "apps": permApps, "context": permContext} {
		out[k] = (p != permContext || g.scoped) && g.active(s) && g.allowsLocked(p)
	}
	return out
}
func remoteIP(r *http.Request) string {
	host, _, e := net.SplitHostPort(r.RemoteAddr)
	if e != nil {
		return ""
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return ""
	}
	return ip.String()
}

// All listeners are HTTPS. Compare canonical authorities, never suffixes or
// forwarded headers. Only the implicit HTTPS port is treated as equivalent.
func canonicalAuthority(raw string) string {
	if raw == "" || strings.ContainsAny(raw, " /\\?#@\t\r\n,") {
		return ""
	}
	host, port, err := net.SplitHostPort(raw)
	if err != nil {
		if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
			host = raw[1 : len(raw)-1]
			if net.ParseIP(host) == nil {
				return ""
			}
		} else if strings.ContainsAny(raw, ":[]") {
			return ""
		} else {
			host = raw
		}
		port = "443"
	}
	// AirLink binds literal IP addresses; reject ambiguous authority syntax.
	ip := net.ParseIP(host)
	if ip == nil {
		return ""
	}
	n, e := strconv.Atoi(port)
	if e != nil || n < 1 || n > 65535 || strconv.Itoa(n) != port {
		return ""
	}
	if n == 443 {
		if strings.Contains(ip.String(), ":") {
			return "[" + ip.String() + "]"
		}
		return ip.String()
	}
	return net.JoinHostPort(ip.String(), port)
}
func canonicalOrigin(raw string) string {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(raw, "#") || u.Opaque != "" {
		return ""
	}
	h := canonicalAuthority(u.Host)
	if h == "" {
		return ""
	}
	return "https://" + h
}
func approvedOrigin(raw string, origins map[string]bool) bool {
	o := canonicalOrigin(raw)
	if o == "" {
		return false
	}
	for a, ok := range origins {
		if ok && canonicalOrigin(a) == o {
			return true
		}
	}
	return false
}
func secureBoundary(r *http.Request, origin string, origins map[string]bool) bool {
	h := canonicalAuthority(r.Host)
	expected := canonicalOrigin(origin)
	if r.TLS == nil || h == "" || expected != "https://"+h {
		return false
	}
	values := r.Header.Values("Origin")
	if len(values) == 0 {
		return true
	}
	return len(values) == 1 && approvedOrigin(values[0], origins)
}
func parsePermissions(line string) (permission, bool) {
	var p permission
	for _, v := range strings.Fields(line) {
		switch v {
		case "1":
			p |= permMouse
		case "2":
			p |= permKeyboard
		case "3":
			p |= permMedia
		case "4":
			p |= permRead
		case "5":
			p |= permUpload
		case "6":
			p |= permManage
		case "7":
			p |= permDesktop
		case "8":
			p |= permMonitor
		case "9":
			p |= permSystem
		case "11":
			p |= permContext
		case "10":
			p |= permApps
		default:
			return 0, false
		}
	}
	return p, true
}
func prohibitedRoot(path string) bool {
	if strings.HasPrefix(path, `\\`) {
		return true
	} // no UNC or device paths
	home, _ := os.UserHomeDir()
	if home != "" && (strings.EqualFold(filepath.Clean(home), path) || strings.HasPrefix(strings.ToLower(filepath.Clean(home)), strings.ToLower(path)+string(os.PathSeparator))) {
		return true
	}
	for _, name := range []string{"WINDIR", "ProgramFiles", "ProgramFiles(x86)", "ProgramData", "APPDATA", "LOCALAPPDATA"} {
		root := os.Getenv(name)
		if root == "" {
			continue
		}
		root = strings.ToLower(filepath.Clean(root))
		p := strings.ToLower(path)
		if p == root || strings.HasPrefix(p, root+string(os.PathSeparator)) || strings.HasPrefix(root, p+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}
