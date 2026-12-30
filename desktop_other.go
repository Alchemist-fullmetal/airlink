//go:build !windows

package main

import (
	"errors"
	"image"
)

func captureDesktop(int) (image.Image, error) { return nil, errors.New("Windows only") }

func newCaptureSession() *captureSession { return nil }
