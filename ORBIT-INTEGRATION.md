# Orbit v5 integration and capability matrix

The supplied kit is a UI prototype. The runtime does not load its app.js, backend.js, seed files, fake transfer worker, sample monitoring or mock connection. Instead, the production app uses the kit's reusable glass components, optical style rules, transitions and sound generator, adapted to the production App and FileBrowser. All assets remain embedded, with the existing React 16 and no npm/build step. The existing SVG ribbon remains on the touch surface without continuous animation; continuous WebGL/Canvas optics were not shipped to preserve responsiveness. The backend source is unchanged except the edition banner. New controls use the existing strict command schema, sequence and session guard, not arbitrary shell execution. No permission is granted on the phone. Sensitive close-window and lock actions in Control Centre require confirmation; confirmation is a usability guard, not the server security boundary.

| Area | Live implementation | Deferred |
|---|---|---|
| Home | Connection and RTT from host; five default favourite shortcuts; optional lock, snipping and app switching; recent browser transfer history | Permanent device identity, notification feed |
| Remote | Mouse, scroll, drag lease, fullscreen workspace; native typing, full keys and custom shortcuts | Live desktop, monitors and streaming quality |
| Control / Media | Existing system volume/mute, supported playback/seek, audio peak meter | Audio output device switching |
| Control / Display | Win+Shift+S opens Windows snipping tool | Brightness, night light, display off, screenshot transfer |
| Control / Power | Win+L maps to existing LockWorkStation implementation; confirmation and local session reset | Sleep, shutdown, restart |
| Control / Network | Real adapter/connection details, range test and results | Wi-Fi/Bluetooth toggles |
| Control / Monitoring | RTT, successful probes | CPU/RAM/GPU/battery/temperature/storage metrics |
| Control / Applications | Win+E, Win+D, Alt+Tab, Alt+F4 (confirm), Win+arrow window shortcuts | Approved app launcher; exact window inventory/state |
| Control / Studio | Existing custom shortcut editor and F5/arrow/B/Esc presentation key shortcuts (focused app only) | Clipboard access, macros, custom layout builder |
| Files | Approved folder browsing, search, supported previews, transfer, receipts, multiple roots, non-overwriting create/copy, recording destination | Rename/move/delete, resumable/large transfers, arbitrary iPhone filesystem access |
| Settings | Granted permissions, sound texture/intensity/mute, favourites, diagnostics, recording and storage entry points | Persistent trusted devices, theme editor |

All new command buttons are scoped by existing keyboard or media permission and online pairing state. Acknowledged commands mean the host accepted them, not that the foreground app necessarily performed the intended visual action. No new backend feature or security capability is implied. Source retains the original 128 MiB file limit, certificate storage, anti-replay, idle timeout, desktop checks, rate limits and safety watchdog. Physical Windows/iOS and actual sound/animation performance remain to be tested.

## Verification commands

```
go test -race -v ./...
node --check web/app.js
node tests/metrics.test.js
python tests/browser_mock.py --ws
python tests/browser_mock.py
python tests/files_browser.py
python tests/http_boundary.py
python tests/liquid_visual.py
python tests/orbit_integration.py
python tests/replay.py tests/example.airtrace.json --report tests/example-replay-report.json
```

The browser fixtures use mocks exclusively. Actual TLS boundary and Go file/security tests run locally on Linux. Windows amd64 binary is cross-compiled; native Windows APIs and iPhone hardware require the physical checklist.
