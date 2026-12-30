# Physical validation checklist
Use a disposable approved folder, trusted LAN, normal Windows account, and existing trusted certificate.
- [ ] Pair with 1 2 3 only; confirm Desktop, system metrics and files cannot execute.
- [ ] Revoke, grant 7 + 1 + 2, pair. Start primary desktop, move the cursor, direct tap, type, rotate, pinch, drag lock and release, scroll. Try 5 and 10 FPS; record actual frame timing, bandwidth, CPU and battery.
- [ ] Test STOP and Windows lock during streaming; verify no subsequent frame/absolute movement and no held mouse state. Re-pair locally.
- [ ] Test 1 MiB and 100 MiB uploads, then 200 MiB or more. Pause after progress, resume within same session, verify exact size and SHA-256 on PC. Disconnect briefly, resume if authorization remains. Cancel and confirm no partial destination. Try an existing filename; it must not overwrite.
- [ ] Check download (128 MiB limit), approved roots, search, text/image previews, nested destination and create/copy.
- [ ] Test media seek in a player that reports seek support; verify actual resulting position. Test volume/mute, keyboard shortcuts and touchpad on iPhone 11 in standalone mode.
- [ ] Enable grant 8 and check actual Windows Task Manager CPU/RAM and battery against displayed metrics. Enable grant 10 and test only built-in launcher. Grant 9 only if ready to intentionally test power controls. Save all work first; test display off and sleep before restart/shutdown.
- [ ] Export diagnostics after tests; do not include session tokens or sensitive screenshot contents. Report hardware model, OS, iOS version and network mode.
