//go:build !windows

package main

import (
	"os"
	"strings"
)

func qrUTF8() bool {
	return strings.Contains(strings.ToLower(os.Getenv("LC_ALL")+" "+os.Getenv("LC_CTYPE")+" "+os.Getenv("LANG")), "utf")
}

func qrConsoleAttached() bool {
	st, e := os.Stdout.Stat()
	return e == nil && st.Mode()&os.ModeCharDevice != 0
}
