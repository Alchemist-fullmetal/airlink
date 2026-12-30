package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

type command struct {
	Kind    string   `json:"kind"`
	DX      int      `json:"dx"`
	DY      int      `json:"dy"`
	Text    string   `json:"text"`
	Key     string   `json:"key"`
	Seq     uint64   `json:"seq"`
	Mods    []string `json:"mods,omitempty"`
	MediaID string   `json:"mediaId,omitempty"`
}

func isLockShortcut(c command) bool {
	return c.Kind == "key" && c.Key == "l" && len(c.Mods) == 1 && c.Mods[0] == "win"
}

func (c command) valid() bool {
	if len(c.Mods) > 4 || (c.Kind != "key" && len(c.Mods) != 0) {
		return false
	}
	seen := map[string]bool{}
	for _, m := range c.Mods {
		if modifiers[m] == 0 || seen[m] {
			return false
		}
		seen[m] = true
	}
	switch c.Kind {
	case "absolute":
		return c.DX >= 0 && c.DX <= 65535 && c.DY >= 0 && c.DY <= 65535
	case "move":
		return c.DX >= -150 && c.DX <= 150 && c.DY >= -150 && c.DY <= 150
	case "scroll":
		return c.DY >= -5 && c.DY <= 5 && c.DX >= -5 && c.DX <= 5
	case "volume":
		return c.DY >= 0 && c.DY <= 100
	case "mute-set":
		return c.DY == 0 || c.DY == 1
	case "media-action":
		return len(c.MediaID) > 0 && len(c.MediaID) <= 1024 && (c.Key == "play" || c.Key == "pause" || c.Key == "next" || c.Key == "previous")
	case "seek":
		return c.DY >= 0 && c.DY <= 604800 && len(c.MediaID) > 0 && len(c.MediaID) <= 1024
	case "left", "right", "double", "double-right", "drag-start", "drag-end", "drag-keep":
		return true
	case "text":
		return len(c.Text) > 0 && len([]rune(c.Text)) <= 80 && len(c.Text) <= 320 && strings.IndexFunc(c.Text, func(r rune) bool { return r < 32 || r == 127 }) < 0
	case "key":
		return keys[c.Key] != 0
	default:
		return false
	}
}

var keys = map[string]uint16{"enter": 0x0d, "backspace": 0x08, "tab": 0x09, "escape": 0x1b, "space": 0x20, "up": 0x26, "down": 0x28, "left": 0x25, "right": 0x27, "play": 0xb3, "next": 0xb0, "previous": 0xb1, "mute": 0xad, "volumeup": 0xaf, "volumedown": 0xae}

var modifiers = map[string]uint16{"ctrl": 0x11, "shift": 0x10, "alt": 0x12, "win": 0x5b}

func init() {
	for c := 'a'; c <= 'z'; c++ {
		keys[string(c)] = uint16(c - 'a' + 'A')
	}
	for c := '0'; c <= '9'; c++ {
		keys[string(c)] = uint16(c)
	}
	for i := 1; i <= 12; i++ {
		keys[fmt.Sprintf("f%d", i)] = uint16(0x6f + i)
	}
	for i := 0; i <= 9; i++ {
		keys[fmt.Sprintf("num%d", i)] = uint16(0x60 + i)
	}
	for k, v := range map[string]uint16{"delete": 0x2e, "insert": 0x2d, "home": 0x24, "end": 0x23, "pageup": 0x21, "pagedown": 0x22, "capslock": 0x14, "numlock": 0x90, "printscreen": 0x2c, "scrolllock": 0x91, "pause": 0x13, "minus": 0xbd, "equals": 0xbb, "lbracket": 0xdb, "rbracket": 0xdd, "backslash": 0xdc, "semicolon": 0xba, "quote": 0xde, "comma": 0xbc, "period": 0xbe, "slash": 0xbf, "grave": 0xc0, "numadd": 0x6b, "numsub": 0x6d, "nummul": 0x6a, "numdiv": 0x6f, "numdecimal": 0x6e, "win-key": 0x5b, "menu": 0x5d, "numenter": 0x0d} {
		keys[k] = v
	}
}

type guard struct {
	watchWake                       chan struct{}
	mu                              sync.Mutex
	code, session                   string
	codeUntil, expires, last        time.Time
	attempts                        int
	seq                             uint64
	window                          time.Time
	count                           int
	enabled                         bool
	execute                         func(command) error
	dragHeld                        bool
	dragUntil                       time.Time
	motionCount, httpCount          int
	socket                          *wsConn
	sessionCtx                      context.Context
	cancelSession                   context.CancelFunc
	mediaBusy                       bool
	capture                         *captureSession
	desktopStreaming                bool
	desktopEpoch                    uint64
	desktopFrameAt                  time.Time
	lastSystemAction                time.Time
	scoped                          bool
	permissions, sessionPermissions permission
	peer                            string
	desktopOK                       func() bool
	executeMedia                    func(context.Context, command) error
}

func (g *guard) pairCode() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.invalidateLocked()
	g.session = ""
	g.code = secret(4)
	g.codeUntil = time.Now().Add(2 * time.Minute)
	g.attempts = 0
	return g.code
}
func (g *guard) releaseDragLocked() bool {
	if !g.dragHeld {
		return true
	}
	if err := g.execute(command{Kind: "drag-end"}); err != nil {
		return false
	}
	g.dragHeld = false
	g.dragUntil = time.Time{}
	return true
}
func (g *guard) expireDrag() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.expireDragLocked()
	if g.session != "" && !g.active(g.session) {
		g.invalidateLocked()
		g.session = ""
	}
}
func (g *guard) invalidateLocked() {
	if g.desktopStreaming {
		fmt.Println("AirLink: Desktop viewing revoked.")
	}
	g.capture.close()
	g.capture = nil
	g.desktopStreaming = false
	if g.cancelSession != nil {
		g.cancelSession()
		g.cancelSession = nil
	}
	if g.socket != nil {
		g.socket.conn.Close()
		g.socket = nil
	}
	g.releaseDragLocked()
}
func (g *guard) contextFor(s string) (context.Context, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.sessionCtx, g.active(s)
}

func (g *guard) expireDragLocked() {
	if g.dragHeld && (time.Now().After(g.dragUntil) || g.session == "" || !g.active(g.session)) {
		g.releaseDragLocked()
	}
}
func (g *guard) revoke() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.session = ""
	g.code = ""
	g.invalidateLocked()
}
func (g *guard) pair(code string) (string, bool) { return g.pairPeer(code, "") }
func (g *guard) pairPeer(code, peer string) (string, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.enabled || (g.desktopOK != nil && !g.desktopOK()) || (g.scoped && (peer == "" || g.permissions == 0)) || g.code == "" || time.Now().After(g.codeUntil) || g.attempts >= 5 {
		return "", false
	}
	g.attempts++
	if !equal(code, g.code) {
		return "", false
	}
	g.code = ""
	g.sessionCtx, g.cancelSession = context.WithCancel(context.Background())
	g.session = secret(24)
	g.peer = peer
	g.sessionPermissions = g.permissions
	g.expires = time.Now().Add(30 * time.Minute)
	g.last = time.Now()
	g.seq = 0
	g.count = 0
	g.motionCount = 0
	g.httpCount = 0
	g.window = time.Now()
	select {
	case g.watchWake <- struct{}{}:
	default:
	}
	return g.session, true
}
func (g *guard) active(s string) bool {
	return g.enabled && (g.desktopOK == nil || g.desktopOK()) && g.session != "" && equal(s, g.session) && time.Now().Before(g.expires) && time.Since(g.last) < 15*time.Second
}
func (g *guard) authorized(s string) bool { g.mu.Lock(); defer g.mu.Unlock(); return g.active(s) }
func (g *guard) keep(s string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.active(s) {
		return false
	}
	g.last = time.Now()
	return true
}
func (g *guard) action(s string, c command) int {
	status, run := g.admit(s, c, nil)
	if run != nil {
		return run()
	}
	return status
}

// Admission and native input remain ordered under the guard. Slow media work is
// admitted once, then executed outside the lock with a revocable session context.
func (g *guard) admit(s string, c command, socket *wsConn) (int, func() int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.expireDragLocked()
	if !g.active(s) || (socket != nil && g.socket != socket) {
		return 403, nil
	}
	if !c.valid() || c.Seq <= g.seq {
		return 400, nil
	}
	// Consume valid sequence numbers even when throttled: never replay rejected commands.
	g.seq = c.Seq
	if !g.allowsLocked(commandPermission(c)) {
		return 403, nil
	}
	if time.Since(g.window) >= time.Second {
		g.window = time.Now()
		g.count = 0
		g.motionCount = 0
		g.httpCount = 0
	}
	if socket == nil && g.httpCount >= 45 && c.Kind != "drag-end" {
		return 429, nil
	}
	if c.Kind == "absolute" && !g.desktopStreaming {
		return 403, nil
	}
	if c.Kind == "move" || c.Kind == "scroll" || c.Kind == "absolute" {
		if g.motionCount >= 120 {
			return 429, nil
		}
		g.motionCount++
	} else if c.Kind != "drag-end" {
		if g.count >= 45 {
			return 429, nil
		}
		g.count++
	}
	if socket == nil {
		if c.Kind != "drag-end" {
			g.httpCount++
		}
		// An admitted HTTP fallback takes ownership before executing any new input.
		if g.socket != nil {
			g.socket.conn.Close()
			g.socket = nil
			if !g.releaseDragLocked() {
				return 503, nil
			}
		}
	}
	g.last = time.Now()
	switch c.Kind {
	case "drag-start":
		if g.dragHeld {
			return 409, nil
		}
		g.dragHeld = true
		g.dragUntil = time.Now().Add(1600 * time.Millisecond)
		if g.execute(c) != nil {
			g.releaseDragLocked()
			return 503, nil
		}
		return 200, nil
	case "drag-keep":
		if !g.dragHeld {
			return 409, nil
		}
		g.dragUntil = time.Now().Add(1600 * time.Millisecond)
		return 200, nil
	case "drag-end":
		if !g.releaseDragLocked() {
			return 503, nil
		}
		return 200, nil
	}
	if g.dragHeld && c.Kind != "move" && c.Kind != "scroll" && c.Kind != "absolute" {
		return 409, nil
	}
	if g.executeMedia != nil && (c.Kind == "media-action" || c.Kind == "seek" || c.Kind == "volume" || c.Kind == "mute-set") {
		if g.mediaBusy {
			return 429, nil
		}
		g.mediaBusy = true
		ctx := g.sessionCtx
		return 200, func() int {
			defer func() { g.mu.Lock(); g.mediaBusy = false; g.mu.Unlock() }()
			if ctx.Err() != nil {
				return 403
			}
			err := g.executeMedia(ctx, c)
			if ctx.Err() != nil {
				return 403
			}
			if err != nil {
				return 503
			}
			return 200
		}
	}
	if g.execute(c) != nil {
		return 503, nil
	}
	if isLockShortcut(c) {
		// Revoke immediately even if the asynchronous desktop transition has not completed.
		g.session = ""
		g.code = ""
		g.invalidateLocked()
	}
	return 200, nil
}

// The active session/drag watchdog keeps its 100 ms safety interval. Before
// pairing (or after complete revocation) wait for a signal instead of polling.
func (g *guard) watchdog(done <-chan struct{}) {
	for {
		select {
		case <-done:
			return
		case <-g.watchWake:
		}
		tick := time.NewTicker(100 * time.Millisecond)
		active := true
		for active {
			select {
			case <-done:
				tick.Stop()
				return
			case <-tick.C:
				g.expireDrag()
				g.mu.Lock()
				active = g.session != "" || g.dragHeld
				g.mu.Unlock()
			}
		}
		tick.Stop()
	}
}
