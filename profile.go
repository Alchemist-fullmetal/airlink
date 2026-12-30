package main

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

func writeTrustProfile(dir string, cert []byte, hash []byte) error {
	if len(hash) < 32 {
		return fmt.Errorf("invalid fingerprint")
	}
	uuid := func(b []byte) string {
		v := hex.EncodeToString(b[:16])
		return v[:8] + "-" + v[8:12] + "-" + v[12:16] + "-" + v[16:20] + "-" + v[20:]
	}
	id, child := uuid(hash), uuid(hash[16:])
	payload := base64.StdEncoding.EncodeToString(cert)
	profile := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>PayloadType</key><string>Configuration</string><key>PayloadVersion</key><integer>1</integer>
<key>PayloadIdentifier</key><string>local.airlink.trust.%s</string><key>PayloadUUID</key><string>%s</string>
<key>PayloadDisplayName</key><string>AirLink Local Trust</string><key>PayloadDescription</key><string>Installs only the local AirLink root certificate. Remove after testing if no longer needed.</string>
<key>PayloadContent</key><array><dict><key>PayloadType</key><string>com.apple.security.root</string><key>PayloadVersion</key><integer>1</integer>
<key>PayloadIdentifier</key><string>local.airlink.root.%s</string><key>PayloadUUID</key><string>%s</string><key>PayloadDisplayName</key><string>AirLink Local Authority</string><key>PayloadCertificateFileName</key><string>AirLink-Trust.cer</string><key>PayloadContent</key><data>%s</data></dict></array></dict></plist>`, id, id, child, child, payload)
	return os.WriteFile(filepath.Join(dir, "AirLink-Trust.mobileconfig"), []byte(profile), 0644)
}
