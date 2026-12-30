> Updated native readback/transfer ownership: see [0.8.1 architecture](ARCHITECTURE-081.md). The native section below describes the v0.8.0 baseline.

# How your phone controls your laptop

Start at main.go > main. This process is the Windows host, not a browser wrapper. Choose the permitted adapter(s) and grants at the laptop; iPhone Safari loads the embedded Sculpt UI from the selected HTTPS origin. No cloud service, codec download or external signaling is needed. The laptop recognizes a paired, live session on its approved connection, not a phone simply joining Wi-Fi.

    Windows console ── explicit adapter/grants ──────┐
    iPhone Safari ─── HTTPS + trusted local cert ───┤
                                                 secureBoundary
                                                      |
                      secret route + authority/origin + paired session/peer
                                                      |
             ┌────────────────────┬───────────────────┼─────────────────┐
             ▼                    ▼                   ▼                 ▼
        ws.go /input          desktopRoute        fileEngine       media worker
        guard.admit        desktop-start epoch   root+job+scope    bounded context
             |                    |                   |
       scoped OS action   one in-flight frame    short-lived jobs
       or no OS on lock    JPEG over HTTPS      verified disk I/O

## Read the paths in this order

1. **Startup and trust:** main.go enumerates and validates adapters, starts TLS, mounts the embedded UI, reads local STOP/permissions commands and tears down listeners. tls.go creates/loads trust material; security.go enforces network and permission boundaries. Do not print, import or transmit a pairing token from another app.
2. **Pair and control:** controller.go holds the command vocabulary, session/peer/expiry, rate windows, drag lease, sequence admission and revocation (moved from main.go to make this boundary reviewable). ws.go authenticates and handles acknowledgments. Both WSS and HTTPS reach the same guard; a lost ACK is ambiguous, so motion/clicks are not automatically replayed. input_windows.go is the only normal path to Windows input; the lock check remains authoritative. Read guard_test.go and ws_test.go alongside these functions.
3. **Frontend:** web/index.html mounts the original React 16 Sculpt UI. web/legacy.js owns probes, WSS+HTTPS fallback and keepalives. web/sculpt/client.js adapts components to those routes, bounds command admission, independently runs transfer jobs, and rejects stale epochs. A keep is not a success until the host actually acknowledges it; a failed in-flight keep can only affect its original session/generation. New endpoints require their own pairing.
4. **Screens:** web/sculpt/desktop.js owns fit/rotation/pan/zoom and inverse point mapping. One component owns fetch→blob URL→image→cleanup. It only reports a presentation on image load (this is not physical display scan-out). Resize uses the live stage bounds. 204 retains the image; canceled pointer sequences drop pending motion/release drag. Slow/no-change polling doesn't queue more frames.
5. **Capture:** desktop.go checks scope, live epoch and rate; it rechecks authorization, epoch, context and Windows lock after encoding. capture_session.go is an epoch-owned request/stop channel; authorization does not depend on an engine reporting success. In native mode, capture_dxgi_windows.go creates D3D11 hardware device → DXGI adapter → primary attached unrotated output → duplication. A single OS-thread owner acquires one frame, copies to a reusable staging texture, maps using row pitch, scales directly to bounded RGBA and unmaps/releases before returning. There is no retained CPU fallback screenshot. A three-second idle timer releases GPU resources; STOP closes the lease without waiting under the guard mutex for the GPU. An outstanding driver call may complete later; its frame is discarded. Native acquisition is *not* hardware encoding.
6. **Files:** chunk_upload.go approves a destination, creates an isolated temporary file, validates each verified part before appending, then synchronizes and atomically publishes without overwriting. upload_receipt.go bounds idempotent completion receipts. download_parts.go pins identity and revalidates the authorized path, handle, size, timestamp and link count. A final disk pass independently verifies every digest, rather than trusting cached part results. part_buffer.go strictly bounds per-job scratch memory and negotiation; scratch is not shared between sessions and is released when a job closes. One part at a time per job, max two host jobs per direction and two Sculpt jobs total, by design: more parallel I/O isn't a proven improvement for this phone. Disk time and TLS RTT remain real costs.
7. **Recovery:** a live same-session job may continue after authenticated reconnection and offset reconciliation. Grants, peer changes, STOP, lock, session expiry, changed root or a host restart cannot issue a replacement authority from a part ID. An iOS background suspension can outlive the 15-second session timeout. Large downloads still require OPFS quota/support; otherwise the UI refuses rather than silently allocating the full file. A process/browser crash can leave temp files. Do not delete an unrelated file in response.
8. **Observability:** schema 1 revision 4 adds only engine label, capture/encode duration, unchanged response and failed heartbeat. Existing transfer and input timing events do not become hardware latency data. The offline analyzer never performs actions. Do not share raw sensitive files, endpoints or screen recordings when a timing summary is sufficient.

## Resource ownership

| Resource | Owner | Release/pressure policy |
|---|---|---|
| Active controller | Guard mutex | Guard expiry, STOP, local lock/grant change; drain/close old socket |
| DXGI device, context, duplication, staging texture | One per active native lease | Acquire/release pairing, idle expiry, loss/retry, stop/revoke; no global shared texture |
| Browser image blob URL | Desktop view generation | Replacement or detach/unmount; no frame queue |
| File scratch and SHA state | Per-job lock | Bounded part buffer; release at close, cancel, authorization expiry |
| Input | Bounded frontend command tail + host guard | Reject outdated intent, no replay, no file/frame bytes on WSS |
| Disk/transfer response | Independent HTTP handler | Per-part bounds, existing read/write limits, incremental validation, no unbounded work list |

Windows native code uses a manually bound subset of the public Microsoft COM ABI. The test checks native structure sizes; do not update vtable slots without comparing the Windows SDK declarations and then running a physical smoke test. The safe stock path remains the default.

The host watchdog waits without a recurring timer before pairing or after a session is entirely revoked. Successful pairing sends a bounded wake signal; the 100 ms validation and drag-release loop continues while a session or outstanding drag exists. Shutdown closes the watchdog channel. Authenticated route checks are independent of this housekeeping timer. File integrity/timing headers are exposed on actual approved-Origin responses, not just preflight; unapproved Host/Origin, changed peer, missing grant/session or plaintext requests remain rejected.
