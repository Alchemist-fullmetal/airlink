//go:build windows && !amd64 && !arm64

package main

func newCaptureSession() *captureSession { return nil }
