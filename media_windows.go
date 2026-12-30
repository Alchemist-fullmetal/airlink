package main

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

var ole = syscall.NewLazyDLL("ole32.dll")
var coInit = ole.NewProc("CoInitializeEx")
var coUninit = ole.NewProc("CoUninitialize")
var coCreate = ole.NewProc("CoCreateInstance")
var clsAudio = syscall.GUID{Data1: 0xbcde0395, Data2: 0xe52f, Data3: 0x467c, Data4: [8]byte{0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}}
var iidEnum = syscall.GUID{Data1: 0xa95664d2, Data2: 0x9614, Data3: 0x4f35, Data4: [8]byte{0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}}
var iidVolume = syscall.GUID{Data1: 0x5cdf2c82, Data2: 0x841e, Data3: 0x4546, Data4: [8]byte{0x97, 0x22, 0x0c, 0xf7, 0x40, 0x78, 0x22, 0x9a}}
var iidMeter = syscall.GUID{Data1: 0xc02216f6, Data2: 0x8c67, Data3: 0x4b5b, Data4: [8]byte{0x9d, 0x00, 0xd0, 0x08, 0xe7, 0x3e, 0x00, 0x64}}

func hrOK(v uintptr) bool { return int32(v) >= 0 }

//go:uintptrescapes
func method(o uintptr, n int, args ...uintptr) uintptr {
	if o == 0 {
		return 0x80004005
	}
	vt := *(*uintptr)(unsafe.Pointer(o))
	f := *(*uintptr)(unsafe.Pointer(vt + uintptr(n)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(f, append([]uintptr{o}, args...)...)
	return r
}
func release(o uintptr) {
	if o != 0 {
		method(o, 2)
	}
}
func endpointAudio(f func(uintptr) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := coInit.Call(0, 0)
	if !hrOK(hr) {
		return errMedia
	}
	defer coUninit.Call()
	var en, dev uintptr
	hr, _, _ = coCreate.Call(uintptr(unsafe.Pointer(&clsAudio)), 0, 23, uintptr(unsafe.Pointer(&iidEnum)), uintptr(unsafe.Pointer(&en)))
	if !hrOK(hr) || en == 0 {
		return errMedia
	}
	defer release(en)
	if !hrOK(method(en, 4, 0, 1, uintptr(unsafe.Pointer(&dev)))) || dev == 0 {
		return errMedia
	}
	defer release(dev)
	return f(dev)
}
func activate(dev uintptr, id *syscall.GUID) uintptr {
	var o uintptr
	if !hrOK(method(dev, 3, uintptr(unsafe.Pointer(id)), 23, 0, uintptr(unsafe.Pointer(&o)))) {
		return 0
	}
	return o
}
func audioStatus() (s audioState) {
	if !unlocked() {
		return
	}
	_ = endpointAudio(func(dev uintptr) error {
		v := activate(dev, &iidVolume)
		defer release(v)
		var vol float32
		var muted int32
		if v != 0 && hrOK(method(v, 9, uintptr(unsafe.Pointer(&vol)))) && hrOK(method(v, 15, uintptr(unsafe.Pointer(&muted)))) {
			s.Available = true
			s.Volume = int(math.Round(float64(vol) * 100))
			s.Muted = muted != 0
		}
		m := activate(dev, &iidMeter)
		defer release(m)
		if m != 0 && hrOK(method(m, 3, uintptr(unsafe.Pointer(&s.Peak)))) {
			s.Meter = true
		}
		return nil
	})
	return
}
func mediaAction(c command) error { return mediaActionContext(context.Background(), c) }
func mediaActionContext(ctx context.Context, c command) error {
	if ctx.Err() != nil || !unlocked() {
		return errMedia
	}
	if c.Kind == "volume" || c.Kind == "mute-set" {
		return endpointAudio(func(dev uintptr) error {
			v := activate(dev, &iidVolume)
			defer release(v)
			if v == 0 || ctx.Err() != nil || !unlocked() {
				return errMedia
			}
			var hr uintptr
			if c.Kind == "volume" {
				hr = method(v, 7, uintptr(math.Float32bits(float32(c.DY)/100)), 0)
			} else {
				hr = method(v, 14, uintptr(c.DY), 0)
			}
			if !hrOK(hr) {
				return errMedia
			}
			return nil
		})
	}
	_, err := mediaPS(ctx, c)
	playbackRevision.Add(1)
	return err
}

var playbackMu sync.Mutex
var lastPlaybackAt time.Time
var lastPlayback playbackState
var lastPlaybackContext context.Context
var playbackRevision atomic.Uint64
var lastPlaybackRevision uint64

func playbackStatusContext(ctx context.Context) playbackState {
	if ctx.Err() != nil || !unlocked() {
		return playbackState{Error: "Windows input desktop unavailable"}
	}
	if !playbackMu.TryLock() {
		return playbackState{Error: "Media query busy"}
	}
	defer playbackMu.Unlock()
	revision := playbackRevision.Load()
	if time.Since(lastPlaybackAt) < time.Second && lastPlaybackContext == ctx && lastPlaybackRevision == revision {
		return lastPlayback
	}
	s, e := mediaPS(ctx, command{Kind: "status"})
	if e != nil {
		s = playbackState{Error: e.Error()}
	}
	lastPlaybackAt = time.Now()
	lastPlayback = s
	lastPlaybackContext = ctx
	lastPlaybackRevision = revision
	return s
}

// The fixed script only accepts structured status/seek requests. No user-supplied script execution.
const psMedia = `
$ErrorActionPreference='Stop'
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
[Console]::InputEncoding = [System.Text.UTF8Encoding]::new($false)
Add-Type -AssemblyName System.Runtime.WindowsRuntime
$null=[Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager,Windows.Media.Control,ContentType=WindowsRuntime]
$null=[Windows.Media.Control.GlobalSystemMediaTransportControlsSessionMediaProperties,Windows.Media.Control,ContentType=WindowsRuntime]
$asTask=([System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq 'AsTask' -and $_.IsGenericMethod -and $_.GetGenericArguments().Count -eq 1 -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name.StartsWith('IAsyncOperation') } | Select-Object -First 1)
function Await($op,[Type]$type){$task=$asTask.MakeGenericMethod($type).Invoke($null,@($op));if(-not $task.Wait(1800)){throw 'timeout'};return $task.Result}
$m=Await ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager]::RequestAsync()) ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionManager])
function ProcessRequest($q){
$s=$m.GetCurrentSession()
if($null -eq $s){$sessions=@($m.GetSessions());$s=$sessions | Where-Object { [string]$_.GetPlaybackInfo().PlaybackStatus -eq 'Playing' } | Select-Object -First 1;if($null -eq $s){$s=$sessions | Select-Object -First 1}}
if($null -eq $s){if($q.kind -ne 'status'){throw 'no session'};return @{available=$false}}
$p=$s.GetPlaybackInfo();$t=$s.GetTimelineProperties();$props=Await ($s.TryGetMediaPropertiesAsync()) ([Windows.Media.Control.GlobalSystemMediaTransportControlsSessionMediaProperties]);$source=[string]$s.SourceAppUserModelId
$id=$source+'|'+[string]$props.Title+'|'+[string]$props.Artist
$start=$t.StartTime.TotalSeconds;$duration=[Math]::Max(0,$t.EndTime.TotalSeconds-$start);$position=$t.Position.TotalSeconds-$start
if([string]$p.PlaybackStatus -eq 'Playing'){$rate=1;if($null -ne $p.PlaybackRate){$rate=[double]$p.PlaybackRate};$position+=([DateTimeOffset]::Now-$t.LastUpdatedTime).TotalSeconds*$rate}
$seek=($p.Controls.IsPlaybackPositionEnabled -and $duration -gt 0 -and $duration -le 604800)
if($q.kind -eq 'seek'){if(-not $seek -or $q.mediaId -cne $id){throw 'session changed or seek unsupported'};$lo=$t.MinSeekTime.TotalSeconds;$hi=$t.MaxSeekTime.TotalSeconds;if($hi -le $lo){$lo=$start;$hi=$start+$duration};$target=[Math]::Max($lo,[Math]::Min($hi,$start+[Math]::Min($duration,[double]$q.dy)));if(-not (Await ($s.TryChangePlaybackPositionAsync([long]($target*10000000))) ([bool]))){throw 'seek rejected'}}
elseif($q.kind -eq 'media-action'){
 if($q.mediaId -cne $id){throw 'session changed'}
 $ok=$false
 switch($q.key){
 'play' {if($p.Controls.IsPlayEnabled){$ok=Await ($s.TryPlayAsync()) ([bool])}elseif($p.Controls.IsPlayPauseToggleEnabled -and [string]$p.PlaybackStatus -ne 'Playing'){$ok=Await ($s.TryTogglePlayPauseAsync()) ([bool])}}
 'pause' {if($p.Controls.IsPauseEnabled){$ok=Await ($s.TryPauseAsync()) ([bool])}elseif($p.Controls.IsPlayPauseToggleEnabled -and [string]$p.PlaybackStatus -eq 'Playing'){$ok=Await ($s.TryTogglePlayPauseAsync()) ([bool])}}
 'next' {if($p.Controls.IsNextEnabled){$ok=Await ($s.TrySkipNextAsync()) ([bool])}}
 'previous' {if($p.Controls.IsPreviousEnabled){$ok=Await ($s.TrySkipPreviousAsync()) ([bool])}}
 };if(-not $ok){throw 'media action unsupported or rejected'}
}
elseif($q.kind -ne 'status'){throw 'bad command'}
@{available=$true;title=[string]$props.Title;artist=[string]$props.Artist;source=$source;id=$id;status=[string]$p.PlaybackStatus;next=[bool]$p.Controls.IsNextEnabled;previous=[bool]$p.Controls.IsPreviousEnabled;canPlay=[bool]$p.Controls.IsPlayEnabled;canPause=[bool]$p.Controls.IsPauseEnabled;toggle=[bool]$p.Controls.IsPlayPauseToggleEnabled;playing=([string]$p.PlaybackStatus -eq 'Playing');seekable=$seek;position=[int][Math]::Max(0,[Math]::Min($duration,$position));duration=[int]$duration}
}
while($null -ne ($line=[Console]::ReadLine())){
 $rid=0
 try {
  $envelope=ConvertFrom-Json $line
  $rid=$envelope.id
  # Retain the fixed structured request boundary, never evaluate input as script.
  $env:AIRLINK_MEDIA_REQUEST=ConvertTo-Json $envelope.request -Compress -Depth 8
  $q=ConvertFrom-Json $env:AIRLINK_MEDIA_REQUEST
  $result=ProcessRequest $q
  $response=@{id=$rid;state=$result}
 } catch { $response=@{id=$rid;error='Windows media request rejected'} }
 finally { Remove-Item Env:AIRLINK_MEDIA_REQUEST -ErrorAction SilentlyContinue }
 [Console]::WriteLine((ConvertTo-Json $response -Compress -Depth 8))
}
`

func startMediaWorker(ctx context.Context) (*mediaWorker, error) {
	u := utf16.Encode([]rune(psMedia))
	b := make([]byte, 2*len(u))
	for i, x := range u {
		binary.LittleEndian.PutUint16(b[2*i:], x)
	}
	path := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.Command(path, "-NoLogo", "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(b))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	cmd.Stderr = io.Discard
	return startWorker(ctx, cmd)
}
func mediaPS(session context.Context, c command) (s playbackState, err error) {
	ctx, cancel := context.WithTimeout(session, 4500*time.Millisecond)
	defer cancel()
	select {
	case workerGate <- struct{}{}:
		defer func() { <-workerGate }()
	case <-ctx.Done():
		return s, fmt.Errorf("Media request timed out or revoked")
	}
	if ctx.Err() != nil || !unlocked() {
		return s, errMedia
	}
	workerMu.Lock()
	w := worker
	if w != nil {
		select {
		case <-w.done:
			worker = nil
			w = nil
		default:
			if w.ctx != session {
				w.stop()
				worker = nil
				w = nil
			}
		}
	}
	if w == nil && ctx.Err() == nil {
		w, err = startMediaWorker(session)
		worker = w
	}
	workerMu.Unlock()
	if err != nil || w == nil {
		return s, fmt.Errorf("Windows media worker failed to start")
	}
	fail := func() (playbackState, error) {
		w.stop()
		workerMu.Lock()
		if worker == w {
			worker = nil
		}
		workerMu.Unlock()
		return s, fmt.Errorf("Windows media worker failed, timed out or was revoked")
	}
	workerID++
	if ctx.Err() != nil || !unlocked() {
		return s, errMedia
	}
	s, err = w.exchange(ctx, workerID, c)
	if err == errWorkerTransport {
		return fail()
	}
	return s, err
}
