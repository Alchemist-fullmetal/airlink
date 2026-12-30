# v0.6.4 — physical test on Windows + iPhone

1. Close the old host. Extract ZIP, launch AirLink.exe without administrator rights, choose Wi-Fi. Open the new printed HTTPS URL in Safari. Existing v0.6.3 root should still be trusted if the same account and CA remain. Stop if certificate warnings appear.
2. In CMD: `2`, then `1 2 3 4 5 6`, then `3` to approve the dedicated folders, then `1` to pair. Use non-sensitive test data only.
3. Touchpad: compare slow precision motion and fast swipes with v0.6.3; test single/double/right click, two-finger scroll, hold left for 180ms and drag. Repeat with recording on and off. Report any stutter.
4. Keyboard: one-tap Copy/Paste, Alt+Tab, Close app (test in unsaved-free disposable Notepad), custom shortcut, typing and Full keys.
5. Files: browse approved folders, create a test folder, upload a disposable photo, preview an image or text, copy a file to another approved destination, download it, compare file bytes, and check Transfers. Try duplicate names (must not overwrite). Confirm exact Windows receipt.
6. CMD: option 4 > 1 selects another safe folder; 4 > 6 opens a listed folder. STOP typed at nested text prompts must revoke. In a separate session, test read-only and file-only permissions. Do not use sensitive folders.
7. Recording: enable auto-save in Remote settings, record normal use, mark any bugs, stop; find JSON in the approved Recordings folder. Export manually if automatic saving fails.
8. Safety tests last: use Lock PC (Win+L) from Shortcuts, verify Windows locks and further commands and file access fail; unlock locally and re-pair. Test physical Win+L separately. Test Wi-Fi interruption during dragging; lease should release when the OS allows. Test STOP, then exit with 0. Never bypass Windows security prompts.

Physical tests pending. File limit 128 MiB; no direct phone filesystem access, remote deletion, rename, overwriting, folder copy or resumable large transfers. The UI is browser-based, not native iOS Liquid Glass.

## Audit-specific physical tests

- Open the iOS Files/Photos picker, choose a small file quickly, and confirm transfer without re-pairing if the server session remains active. Repeat after leaving the picker open for more than 15 seconds: re-pairing is expected.
- With the picker open, type STOP on the laptop or lock Windows locally. Returning to AirLink must not restore access; re-pair only after local unlock/approval.
- Confirm the home and keyboard screens describe HTTPS/WSS and the local CA accurately. Never bypass a certificate warning.
- If port 443 is free, optionally launch with `-port 443` and use the printed URL. Do not elevate just for this test.
- For a native shutdown test, start media playback, exit the host via 0 or Ctrl+C, and verify its PowerShell worker is gone.

Existing v0.6.3 trust and transfers were user-reported working on the iPhone; the updated v0.6.4 build has not been physically tested.

## Flow physical test
- Choose a small file from Files, verify destination, explicitly Send; confirm the exact saved path and compare bytes.
- Try a 20–100 MiB file; note elapsed time, speed, and final receipt. Export diagnostic replay including transfers.
- Check iPhone Safari vs desktop at 100% zoom and test with Low Power Mode off; verify glass motion and touchpad responsiveness.
