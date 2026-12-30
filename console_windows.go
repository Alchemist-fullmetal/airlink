package main

import (
	"encoding/base64"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func selectFolder() (string, error) {
	const script = `Add-Type -AssemblyName System.Windows.Forms
$dialog = New-Object Windows.Forms.FolderBrowserDialog
$dialog.Description = 'Select a local folder to share with AirLink'
$dialog.ShowNewFolderButton = $false
try {
    if ($dialog.ShowDialog() -eq 'OK') {
        [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($dialog.SelectedPath))
    }
} finally { $dialog.Dispose() }`
	windows := os.Getenv("SystemRoot")
	if !filepath.IsAbs(windows) {
		return "", errors.New("Windows installation directory unavailable")
	}
	command := exec.Command(filepath.Join(windows, "System32", "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-STA", "-Command", script)
	b, err := command.Output()
	if err != nil {
		return "", err
	}
	path, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	return string(path), err
}

func openFolder(path string) error {
	windows := os.Getenv("SystemRoot")
	if !filepath.IsAbs(windows) {
		return errors.New("Windows directory unavailable")
	}
	return exec.Command(filepath.Join(windows, "explorer.exe"), path).Start()
}
