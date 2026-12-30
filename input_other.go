//go:build !windows

package main

import "errors"

func inputAvailable() bool       { return false }
func executeInput(command) error { return errors.New("Windows only") }
func unlocked() bool             { return false }
