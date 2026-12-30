# 0.8.2 — Smart Remote
- Scan the console-only startup address; QRPAIR opens a fresh two-minute one-time code but never submits it automatically.
- Optional host permission 11 shares a broad app category on Remote, powering a pin-able fixed shortcut deck.
- iPhone gyro aiming requires an explicit permission and a continuously held clutch; staged/queued unsent moves expire on release. Native pointer listeners work on the bundled React 16.0 build.
- No codecs, frontend bundler, new Go module or additional audio samples.

# 0.8.1 — Performance & Hardening
- Opt-in DXGI stages a second texture, uses nonblocking readback, retains one scaled RGBA per capture owner; serialized JPEG output buffer is wiped between uses. No additional codecs.
- Chunk hashing cooperatively yields, finished receipts are installed before job removal, uncertain final acknowledgement can resume the same upload; wrong scope returns no receipt data.
- Desktop pacing/geometry work reduced; static frames survive portal remount. Stream-audio placeholder removed. Notifications do not intercept touch and give way to modal prompts.
- React duplicates are served through aliases; removed unclear audio everywhere and retained two sourced Kenney CC0 recordings and differentiated feedback.
- Fixed a cold-start gesture issue in the legacy controller: optional audio cannot consume the first tap window before dispatch.
- Added controlled readback, receipt revocation, decode and browser recovery tests; dual-architecture build and verification tooling. For numbers and limitations use release BENCHMARKS.md, not this list.

## v0.8.0 Native Performance

- Added opt-in DXGI desktop duplication with per-epoch ownership, primary-output validation, protected-frame withholding, bounded retries and GDI fallback. One staged texture, bounded CPU readback and changed-frame responses; no H.264/WebRTC claim.
- Sculpt adapts its polling to engine and unchanged frames; canceled gestures clear pending work. Existing visual identity, rotation and fit mapping preserved.
- Per-job bounded reusable buffers, negotiated 512 KiB Bluetooth parts/2 MiB default and unchanged SHA-256/manifest verification, publication and resume scopes.
- Suspend the 100 ms host watchdog timer while unpaired; pairing wakes it and held drags keep the tick active. The safety interval is unchanged.
- Require successful keep ACK to refresh healthy heartbeat; close and recover the same endpoint on a missed ACK. Move command/guard lifecycle out of main.go into controller.go.
- Schema 1 rev 4 capture timings/counters, real local TLS/disk benchmark, loaded-control fixture, native pixel/lifecycle tests, GPU/physical acceptance guide, Windows inventory and process measurement tools. No third-party Go module or runtime DLL added.

## v0.7.1 Sculpt Engineering

- Fullscreen portal, visual viewport and stage observers, rotate/fit/pinch bounds and pointer mapping fixes. Frame pacing now counts fetch time; Auto adjusts JPEG size under sustained load.
- Scope- and epoch-bound input admission, bounded queues, authenticated recovery and jittered reconnects. No automatic replay of uncertain control actions.
- Upload parts and final manifest validated before publication; healthy path removes redundant status requests. Idempotent commit receipts. Added pinned, resumable and verified file downloads with backed storage when supported, including pause/cancel and timeout cleanup. Legacy transfer APIs preserved.
- Actual lock command with the system grant; no global media-key fallback for missing sessions. Playback state updates ignore stale polls.
- Opt-in trace schema 1 revision 3, new regression and performance fixtures, architecture and physical acceptance documentation. Delivered Windows x64/ARM64 cross-builds; native hardware pipeline and sensitive controls are not implemented.

## v0.6.4 Orbit Edition

- Integrate Orbit v5 glass buttons, spring and ripple feedback, shared-element transitions, and quiet filtered-noise tactile sound engine.
- Four-tab navigation: Home, Remote, Control Centre, Files; direct workspace entry, editable favourites and live connection details.
- Remote: full-size touchpad, optional expanded mode, smart keyboard and explicitly unavailable desktop-streaming workspace.
- Control Centre: Media, Display, Power, Network, Monitoring, Applications, Custom Studio. Supported Windows shortcuts use the existing authorized command engine; no new hardware controls or arbitrary execution endpoints.
- Preserve file manager and recordings. Unsupported controls are disabled; confirm sensitive lock and close-window actions.
- Cancel stale queued input across workspace changes. Retain certificate trust and all backend permissions; no new Go modules.

## v0.6.4 Fluid Edition

- Port Fluid v2 spring, optical highlights, morphing hero ribbon, selection lenses and transfer shimmer into real application.
- Add permission-aware quick actions for media keys, Explorer and Desktop. All use the original validated command path.
- Route Control to an authorized module and show host-granted capabilities in Devices.
- Preserve drag geometry, TLS, authorization, file limits and existing file operations; no demo-only actions.
- Add scoped browser integration regression.

# Changelog — v0.6.4 completion + audit fixes

- Correct secure-transport UI descriptions; WSS only with authenticated HTTPS fallback.
- Preserve the native file input and session token through brief picker hides, clear input, and revalidate the session before continuing.
- Canonicalize literal-IP HTTPS authorities and Origin allowlists for implicit/explicit port 443; reject malformed and duplicate origins.
- Ensure permission-menu EOF performs the same idempotent shutdown as Exit/Ctrl+C.
- Format frontend sources without a build step; update browser mocks and replace unnecessary sleeps with state-based waits. Add picker/resume, default-port and CLI EOF regression coverage.


- Continue the Codex v0.6.4 worktree rather than rewriting the app.
- Refine the ice-blue, graphite and translucent visual system and launch surface.
- Add one-tap keyboard shortcuts, custom single-chord editor and typing mode; keep full keyboard.
- Map explicit left modifiers and scan codes; Win+L invokes LockWorkStation and revokes the session.
- Limit outstanding motion adaptively, smooth acceleration, reduce recording checkpoint frequency.
- Add visual file locations, file tabs, sorting, safe folder creation and non-overwriting regular-file copies.
- Create Received, Outgoing and Recordings directories upon local workspace approval; preserve old folder.
- Add independent create/copy permission (6), Explorer opening and STOP at nested console text prompts.
- Preserve certificate storage and all prior HTTPS/WSS, anti-replay, permission and drag-lease boundaries.
- Deferred: remote rename/move/delete/overwrite, OS-level containment, persistent device identity, large/resumable transfer, live desktop streaming. Physical Windows+iPhone verification is required.

---

## v0.6.4 — Files & Device Experience

- Approve up to 12 local folders, choose default and recording destinations, and remove individual approvals from the numbered Windows menu. Windows includes a native folder picker.
- Browse approved folders, search subfolders, preview common images and plain text, and queue batches of uploads or downloads. Existing files remain protected by non-overwriting publication.
- Keep a bounded browser transfer history and recent recording exports. Recording autosave uses the Windows recording destination and preserves local export on failure.
- Replace the mobile launch and pairing experience with a responsive workspace and shared glass surfaces across files and remote controls.

## v0.6.3 — Security Foundation

- Mandatory HTTPS/WSS; per-install local CA with Windows DPAPI-protected private state and optional public iPhone trust profile.
- Locally selected independent session permissions, source-IP binding, lock-screen revocation, numbered CMD menu, local audit, file hardlink/protected-directory checks and SHA-256 upload receipts.
- Existing controls and file transfer retained. No persistent device identity or OS-level sandbox yet.

# v0.6.2 — Transfer Receipts & Replay

- Show exact approved folder and verified upload destination; log saves in Windows console and add FILES WHERE.
- Retain recent transfers across screen navigation for the browser session; show ambiguous transfers as unconfirmed.
- Optional replay upload to the approved PC folder, including automatic save on stop; preserve local export.
- Record transfer IDs, durations, status and listing depth without filenames or paths. Accept valid large iOS pointer IDs in replay validation.
- Retain existing 128 MiB cap and safety restrictions.

# Changelog

## 0.6.1 — Transport & Precision
- Persistent authenticated WebSocket input, bounded RFC 6455 framing, HTTP fallback, explicit transport status and shared anti-replay/rate limits.
- Immediate best-effort drag release on socket loss, transport ownership changes, session cancellation and isolated slow media commands.
- Persistent hidden WinRT PowerShell worker with request IDs, deadline, cleanup and restart, preserving media capability schema.
- Fractional cursor accumulation and ordered clicks; 16 ms WebSocket movement pump, 32 ms HTTP fallback; no automatic replay of uncertain actions.
- Offline dual-transport browser tests, real loopback protocol and HTTP boundary tests, worker subprocess tests, deterministic replay timing and source/release packaging.
- v0.6.0 file engine retained, including its 128 MiB per-file cap.

## 0.6.0 — Files & Transfer
- Approved-folder explorer, upload/download, progress, cancellation and non-overwrite controls.

## 0.5.6 — Precision Surface
- Fullscreen touchpad, separate clicks, drag lease, adaptive sensitivity, landscape and settings.

## Earlier 0.5 releases
- Pairing, Windows input, full keyboard, media controls, Liquid Glass interface, network diagnostics and replay format.

## v0.6.4 — Liquid Glass edition (UI refresh)

- Restyle launch, pairing, workspace, touchpad, keyboard studio, media, file manager, settings and diagnostics with graphite/violet optical surfaces, translucent layers and restrained highlights.
- Add launch spring, page entrance, drifting glass shapes and press feedback; respect reduced-motion preferences. Keep the active gesture surface static and avoid extra JavaScript animation loops.
- Add recognizable shortcut icons and streamline hierarchy; preserve existing command handlers, TLS/WSS boundaries and local CA storage.
- CSS approximation of Liquid Glass, not Apple's native compositor. Physical iPhone rendering and performance remain unverified.

## v0.6.4 — Prism visual revision
- Reworked graphite/violet materials, specular rim gradients, optical ribbons, brand mark, laptop illustration, pill controls and compact folder tiles.
- Existing controls and permissions unchanged. Optical touchpad layer stays static; reduced-motion preferences respected.

## v0.6.4 GlassKit visual revision
- Ported SVG liquid ribbon, glass surface recipes and folder artwork from the supplied kit.
- Added real workspace navigation on Home and Files; transfer-busy navigation disabled.
- Touch-origin illumination uses React 16 mouse/touch handlers, with a static gesture surface and reduced-motion support.

## Orbit Flow patch (0.6.4)
- Explicit file selection and send review, destination chooser, clearer progress and history.
- Rolling upload response deadline and progress-based client watchdog.
- Stronger mobile glass contrast, type and decorative hero movement.

## v0.7.0-preview — Sculpt
Integrated supplied Sculpt v8.3 production UI; actual host adapter; GDI/JPEG desktop prototype and scoped absolute input; resumable same-session chunk uploads; Windows metrics, fixed system actions and built-in launcher. Kept Go/React and existing TLS/security foundation. No WebRTC/RustDesk or physical hardware verification yet.
