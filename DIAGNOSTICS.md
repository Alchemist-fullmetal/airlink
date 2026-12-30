# AirLink Sculpt — schema 1, revision 3

Current build: 0.7.1-sculpt-engineering. New optional events include network-transition, session-recovery, input-backpressure, stream-adapt and resources. Existing frame, geometry, file-stage and progress fields remain. Analyzer tolerates earlier recordings; absence of a field is not a zero. Do not interpret client decode/load markers as monitor scanout or end-to-end input latency. See docs/ENGINEERING.md. No new sensitive content is recorded.

## Historical notes: revision 2

This build changes diagnostics only, not desktop rendering or transfer protocols. Original schema 1 retained for old readers; new recordings identify meta.traceRevision=2 and meta.build=0.7.0-sculpt-diagnostics.1. Older logs will lack new events. The existing legacy replay tool is NOT a full Sculpt replay engine; use tests/analyze_trace.py to summarize new traces offline.

On the iPhone: Settings > Diagnostics & recordings > Start recording. Exercise one feature, return to Diagnostics to Mark bug if needed, Stop recording, Export recording (or Save recording to PC with approved recording folder and upload permission). Verify save status. Start a fresh trace per workspace; max 20,000 events per trace. Starting another test replaces the current in-memory recording (older archive is best effort). Local storage can run out; export important traces promptly. Keep the original release for rollback.

Suggested tests: desktop start/stop, portrait/landscape, fullscreen enter/exit, zoom/pan/reset, absolute touch and drag; file picker, small and large upload, pause/resume/cancel, download, nested folder and browse/search. Test concurrently after isolated tests. Note native iOS picker behavior and visual clipping separately with screenshots. Avoid private content. Use a disposable approved folder, and do not intentionally test power operations with unsaved work.

Event types: workspace, viewport, ui-action, action, api, desktop-frame, desktop-presented, desktop-geometry, pointer(surface), file-selection, file-chunk, file-progress, file-state, file-control, file-transfer, browser-error, mark, plus existing command/connection/media events. Action IDs and fixed fields only; no arbitrary request payloads or error text. Frame presented means image load, not a measured display refresh. Chunk timing includes request/response latency. File receipt verified means receipt checks succeeded, not an independent hash comparison. This format cannot observe native iOS dialogs or actual Windows execution beyond host acknowledgements.

`python tests/analyze_trace.py recording.airtrace.json` produces JSON analysis. Python is only needed for offline developer tools, not the Windows application.

## v0.8.0 schema 1 revision 4
The production Sculpt path adds desktop-frame.engine (gdi/dxgi), captureMs, encodeMs, desktop-unchanged and failed heartbeat status. No pixels, filenames, local paths, payloads or device IDs are needed for these fields. Sampling retained the bounded recording policy. Use tests/analyze_trace.py for offline aggregate results. Actual screenshot/display scan-out, one-way input latency and GPU consumption are not inferred. Historical rev1–3 inputs remain readable.
