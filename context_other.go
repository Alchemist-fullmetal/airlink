//go:build !windows

package main

func foregroundCategory() (string, error) { return "other", nil }
