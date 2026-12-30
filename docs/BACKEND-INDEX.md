# Go backend map

Primary module responsibilities and request flows: [architecture](ARCHITECTURE-081.md). Line numbers refer to this exact source snapshot. Includes OS-specific implementations but not _test fixtures. Functions are listed, not executed.

## audit.go

- [`auditLog.event`](../audit.go#L17)
- [`newAudit`](../audit.go#L36)

## bulk_work.go

- [`bulkHash`](../bulk_work.go#L11)
- [`bulkDigest`](../bulk_work.go#L20)

## capture_dxgi_windows.go

- [`duplicator.close`](../capture_dxgi_windows.go#L55)
- [`query`](../capture_dxgi_windows.go#L67)
- [`duplicator.open`](../capture_dxgi_windows.go#L73)
- [`duplicator.next`](../capture_dxgi_windows.go#L129)
- [`duplicator.read`](../capture_dxgi_windows.go#L189)
- [`newCaptureSession`](../capture_dxgi_windows.go#L216)
- [`captureSession.ownDXGI`](../capture_dxgi_windows.go#L224)

## capture_legacy_windows.go

- [`newCaptureSession`](../capture_legacy_windows.go#L5)

## capture_session.go

- [`captureSession.close`](../capture_session.go#L32)
- [`captureSession.frame`](../capture_session.go#L37)

## chunk_upload.go

- [`chunkJob.close`](../chunk_upload.go#L44)
- [`chunkJob.valid`](../chunk_upload.go#L56)
- [`chunkJob.cleanup`](../chunk_upload.go#L63)
- [`fileEngine.chunkUpload`](../chunk_upload.go#L88)

## console.go

- [`printMenu`](../console.go#L10)
- [`showFolders`](../console.go#L14)
- [`emergency`](../console.go#L31)
- [`manageFolders`](../console.go#L32)

## console_other.go

- [`selectFolder`](../console_other.go#L7)
- [`openFolder`](../console_other.go#L11)

## console_windows.go

- [`selectFolder`](../console_windows.go#L12)
- [`openFolder`](../console_windows.go#L35)

## controller.go

- [`isLockShortcut`](../controller.go#L22)
- [`command.valid`](../controller.go#L26)
- [`init`](../controller.go#L67)
- [`guard.pairCode`](../controller.go#L115)
- [`guard.releaseDragLocked`](../controller.go#L125)
- [`guard.expireDrag`](../controller.go#L136)
- [`guard.invalidateLocked`](../controller.go#L145)
- [`guard.contextFor`](../controller.go#L162)
- [`guard.expireDragLocked`](../controller.go#L168)
- [`guard.revoke`](../controller.go#L173)
- [`guard.pair`](../controller.go#L180)
- [`guard.pairPeer`](../controller.go#L181)
- [`guard.active`](../controller.go#L209)
- [`guard.authorized`](../controller.go#L212)
- [`guard.keep`](../controller.go#L213)
- [`guard.action`](../controller.go#L222)
- [`guard.admit`](../controller.go#L232)
- [`guard.watchdog`](../controller.go#L346)

## desktop.go

- [`resetJPEG`](../desktop.go#L14)
- [`guard.desktopRoute`](../desktop.go#L29)

## desktop_other.go

- [`captureDesktop`](../desktop_other.go#L10)
- [`newCaptureSession`](../desktop_other.go#L12)

## desktop_windows.go

- [`captureDesktop`](../desktop_windows.go#L17)

## download_parts.go

- [`readJob.closeLocked`](../download_parts.go#L35)
- [`readJob.valid`](../download_parts.go#L46)
- [`readJob.expire`](../download_parts.go#L57)
- [`fileEngine.readParts`](../download_parts.go#L78)

## file_manage.go

- [`fileEngine.manage`](../file_manage.go#L19)

## files.go

- [`newFileEngine`](../files.go#L40)
- [`fileEngine.approveFolder`](../files.go#L44)
- [`fileEngine.approve`](../files.go#L86)
- [`fileEngine.disable`](../files.go#L88)
- [`fileEngine.snapshot`](../files.go#L94)
- [`fileEngine.current`](../files.go#L99)
- [`safeName`](../files.go#L104)
- [`fileRoot.resolve`](../files.go#L125)
- [`fileJSON`](../files.go#L163)
- [`fileError`](../files.go#L167)
- [`fileEngine.handle`](../files.go#L172)
- [`min64`](../files.go#L425)
- [`fileEngine.publish`](../files.go#L433)

## files_other.go

- [`unsafeFile`](../files_other.go#L10)
- [`singleLink`](../files_other.go#L11)

## files_windows.go

- [`unsafeFile`](../files_windows.go#L10)
- [`singleLink`](../files_windows.go#L17)

## input_other.go

- [`inputAvailable`](../input_other.go#L7)
- [`executeInput`](../input_other.go#L8)
- [`unlocked`](../input_other.go#L9)

## input_windows.go

- [`inputAvailable`](../input_windows.go#L35)
- [`unlocked`](../input_windows.go#L36)
- [`mouse`](../input_windows.go#L47)
- [`key`](../input_windows.go#L52)
- [`executeInput`](../input_windows.go#L57)
- [`physicalKey`](../input_windows.go#L151)

## library.go

- [`fileRoute`](../library.go#L18)
- [`fileEngine.destinations`](../library.go#L26)
- [`fileEngine.configureFolder`](../library.go#L41)
- [`previewFile`](../library.go#L71)
- [`searchFiles`](../library.go#L97)
- [`fileEngine.approveWorkspace`](../library.go#L156)

## main.go

- [`vpnIP`](../main.go#L33)
- [`addresses`](../main.go#L38)
- [`secret`](../main.go#L64)
- [`equal`](../main.go#L71)
- [`decode`](../main.go#L73)
- [`main`](../main.go#L82)
- [`webFile`](../main.go#L535)

## media.go


## media_other.go

- [`audioStatus`](../media_other.go#L7)
- [`playbackStatusContext`](../media_other.go#L8)
- [`mediaAction`](../media_other.go#L9)
- [`mediaActionContext`](../media_other.go#L11)

## media_windows.go

- [`hrOK`](../media_windows.go#L31)
- [`method`](../media_windows.go#L34)
- [`release`](../media_windows.go#L43)
- [`endpointAudio`](../media_windows.go#L48)
- [`activate`](../media_windows.go#L68)
- [`audioStatus`](../media_windows.go#L75)
- [`mediaAction`](../media_windows.go#L98)
- [`mediaActionContext`](../media_windows.go#L99)
- [`playbackStatusContext`](../media_windows.go#L134)
- [`startMediaWorker`](../media_windows.go#L207)
- [`mediaPS`](../media_windows.go#L219)

## media_worker.go

- [`mediaWorker.stop`](../media_worker.go#L31)
- [`stopMediaWorker`](../media_worker.go#L32)
- [`startWorker`](../media_worker.go#L41)
- [`mediaWorker.exchange`](../media_worker.go#L86)

## native_pixels.go

- [`scaledBGRA`](../native_pixels.go#L10)
- [`scaledBGRAInto`](../native_pixels.go#L15)
- [`marker`](../native_pixels.go#L50)

## part_buffer.go

- [`partBuffer`](../part_buffer.go#L4)
- [`negotiatedPart`](../part_buffer.go#L15)

## profile.go

- [`writeTrustProfile`](../profile.go#L11)

## readback.go

- [`nativeOutputEligible`](../readback.go#L25)

- [`readbackQueue.submit`](../readback.go#L10)
- [`readbackQueue.mask`](../readback.go#L16)
- [`readbackQueue.consume`](../readback.go#L17)

## sculpt_assets.go


## security.go

- [`commandPermission`](../security.go#L29)
- [`guard.allowsLocked`](../security.go#L50)
- [`guard.allowed`](../security.go#L53)
- [`guard.setPermissions`](../security.go#L58)
- [`guard.peerOK`](../security.go#L66)
- [`guard.granted`](../security.go#L71)
- [`remoteIP`](../security.go#L80)
- [`canonicalAuthority`](../security.go#L94)
- [`canonicalOrigin`](../security.go#L129)
- [`approvedOrigin`](../security.go#L140)
- [`secureBoundary`](../security.go#L152)
- [`parsePermissions`](../security.go#L164)
- [`prohibitedRoot`](../security.go#L194)

## system_controls.go

- [`guard.systemRoute`](../system_controls.go#L8)

## system_controls_other.go

- [`hostMetrics`](../system_controls_other.go#L7)
- [`hostSystemAction`](../system_controls_other.go#L8)

## system_controls_windows.go

- [`hostMetrics`](../system_controls_windows.go#L18)
- [`hostSystemAction`](../system_controls_windows.go#L64)

## tls.go

- [`serialNumber`](../tls.go#L22)
- [`secureConfig`](../tls.go#L25)
- [`authorityDir`](../tls.go#L120)

## tls_other.go

- [`protectAuthority`](../tls_other.go#L6)

## tls_windows.go

- [`protectAuthority`](../tls_windows.go#L19)

## upload_receipt.go

- [`storeReceipt`](../upload_receipt.go#L21)
- [`lookupReceipt`](../upload_receipt.go#L40)

## ws.go

- [`headerToken`](../ws.go#L34)
- [`strictJSON`](../ws.go#L42)
- [`wsConn.frame`](../ws.go#L50)
- [`wsConn.write`](../ws.go#L87)
- [`wsConn.json`](../ws.go#L106)
- [`wsConn.closeCode`](../ws.go#L113)
- [`wsConn.message`](../ws.go#L120)
- [`guard.attachWS`](../ws.go#L172)
- [`guard.attachWSPeer`](../ws.go#L173)
- [`guard.detachWS`](../ws.go#L190)
- [`guard.socketActive`](../ws.go#L198)
- [`guard.serveWS`](../ws.go#L203)
