//go:build !windows

package main

import "errors"

func selectFolder() (string, error) {
	return "", errors.New("native folder picker requires Windows; use option 2 to enter a path")
}

func openFolder(path string) error { return errors.New("Explorer requires Windows") }
