//go:build !windows

package main

// Non-Windows builds are diagnostic only. Test authorities use private temp dirs.
func protectAuthority(b []byte, decrypt bool) ([]byte, error) { return append([]byte(nil), b...), nil }
