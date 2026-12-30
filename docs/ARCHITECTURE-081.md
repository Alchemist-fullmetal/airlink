# Maintain AirLink 0.8.1

The host is a single Go process with explicitly approved local network adapters and grants. React 16 is loaded as ordinary scripts; the secret HTTPS prefix serves a fixed allowlist, not a filesystem. The allowlist is constructed once. See BACKEND-INDEX.md for actual function names, Maintainer-Walkthrough.md for legacy/control/media paths, and SECURITY.md for threat scope.

    Phone touch → Sculpt remote/desktop → client.js queue/coalescing
                                  → legacy.js sequence, WSS or HTTPS
                                  → ws.go / main.go → guard.action
                                  → input desktop check → injected Windows input
                                  ← ACK (not physical cursor movement)
    Phone video request → guard scope + epoch + rate + global captureSlot (capacity 1)
            → GDI directly OR captureSession.frame → single OS-thread duplicator
            → JPEG within captureSlot → recheck epoch/grants/context/unlocked → HTTP
            → Image src → load / geometry on resolution or viewport change → paint (not measured)
    File panel → valid same-session job ID → begin → part → digest → save offset
            → sync → atomic no-replace publication → scoped bounded receipt
            ↳ lost final reply: same job ID + manifest; never create another upload
    Scoped download → pinned file handle → bounded part + digest → verified disk reread
            → browser verification → OPFS or bounded Blob → user chooses save

## Native capture ownership

Only the duplication goroutine creates, maps and releases COM resources. AcquireNextFrame(0) inspects protection before reading any pending texture. A masked frame invalidates pending copies; no GDI fallback in response to masking. Queue two lazily allocated staging resources, at most one pending index plus an older copy to map. CopyResource submits the new texture; try previous slot (newest slot on cold start). Map READ with DO_NOT_WAIT; busy returns HTTP 204, not an error/retry storm. On no new frame, drain the last queued copy first. No GPU timestamp or completion guarantee is inferred from CopyResource alone. Cursor marker coordinates are saved per slot, not borrowed from the newest frame. Output/format validation remains before indexing; unsupported output rotation uses the existing GDI fallback. Native pixels are capped at 1920×1080 and staging storage at 128 MiB total; these are active working sets, not idle RAM estimates. Readback may trade one frame of age for not synchronously waiting. Benchmark physical input-to-visible latency as well as delivered FPS.

The RGBA destination belongs to the current capture owner, reused only at matching geometry. The global capture slot excludes a new caller while the old image is being encoded/written. On STOP/lock/new epoch the owner and staging textures are discarded; outstanding calls are not force-terminated under the controller lock. The JPEG output scratch belongs to that same exclusive slot, not a global concurrent pool: wipe retained capacity after response, discard buffers >4 MiB. Go image/jpeg's internal encoder workspace still allocates; this is not a reusable hardware encoder. GDI capture retains its existing lifecycle.

## What was investigated, not enabled

Dirty rects alone do not make a full-frame JPEG cheaper to deliver: a correct incremental compositor must apply move rectangles first, then dirties, include cursor damage, handle mode changes, and invalidate on revocation/masked surfaces. Reading a static screen now avoids encoding through 204 responses. Native pointer shape also requires monochrome/XOR, masked-color and color shape semantics and hotspot/scale/orientation handling. We retain the position marker and defer shape/dirty optimization pending physical fixtures. No copied SDK sample code. References: Microsoft [Desktop Duplication API](https://learn.microsoft.com/windows/win32/direct3ddxgi/desktop-dup-api), [Map](https://learn.microsoft.com/windows/win32/api/d3d11/nf-d3d11-id3d11devicecontext-map), [D3D11_MAP_FLAG](https://learn.microsoft.com/windows/win32/api/d3d11/ne-d3d11-d3d11_map_flag).

## Input responsiveness, transfers and locking

Pairing/auth/revocation remain on guard.mu. A transfer job has its own mutex and per-job scratch; bulk hashing/network reads do not hold guard.mu. For each chunk, equivalent digest/whole-file hashing cooperatively yields after 256 KiB before continuing. Upload offsets are unchanged on incomplete data. The independent read verification pass still reads/checks the entire saved file; no integrity work is skipped for a better graph. Never move Sync/file I/O into guard.mu. The short final no-overwrite link is ordered with root/session changes by taking guard then file-engine mutex. The receipt is recorded before the finished job is unregistered; this closes a race where identical finish retries could briefly see neither a job nor a receipt. Receipt lookup returns no payload on a scope mismatch. Disconnect is not permission to issue new credentials. A delayed user resume can expire; prompts reflect that and never promise persistence through a restart or iOS process suspension.

## Browser presentation and observability

The frame loop issues one request at a time, uses a deadline with a minimum spacing to avoid bursts, and holds the most recent image URL until replacement/STOP. Reattaching the fullscreen portal redisplays that same frame even on a static desktop. Geometry is measured on viewport/state changes or new frame dimensions, not after every JPEG of unchanged dimensions. Trace geometry is not constructed/stringified when recording is off. Keep opt-in event samples for every presented frame; their timestamps correspond to image load, not optical scanout. The synthetic decode lab compares feature-detected createImageBitmap+canvas vs Image.decode+canvas. Production stays with img so Safari retains its proven code path: a canvas swap changes presentation ownership, geometry and memory lifetime, and the isolated decode test does not establish iPhone wins. The unsupported stream-audio toggle is removed; read-only info states the limitation. A single non-intercepting transient notice gives way to confirmation/launch UI. Trace schema remains 1/rev4, no new sensitive fields.

## Debug without real device input

Start with a failing deterministic check: geometry.test.js for point transforms; Go TestReadbackRingTransitions for slot ownership; TestReceiptConcurrentRevocation and TestVerifiedTransferRoundTrip for file grants; recovery081.py for an uncertain final receipt through the production UI. Inspect the JSON/timing files instead of recording a real screen. See REPRODUCE.md. The legacy optional desktop screenshot fixtures in source/verification do not prove real GPU behavior.
