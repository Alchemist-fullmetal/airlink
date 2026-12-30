//go:build !windows

package main

import "errors"

func hostMetrics() map[string]string        { return map[string]string{} }
func hostSystemAction(string, string) error { return errors.New("Windows only") }
