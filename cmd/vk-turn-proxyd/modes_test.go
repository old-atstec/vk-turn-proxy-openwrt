package main

import (
	"runtime"
	"testing"
)

// Windows has no mode bits — os.FileMode shows 0666 or 0444 — and the daemon
// reads the ACL there instead (os_windows.go, os_windows_test.go).
var hasUnixModes = runtime.GOOS != "windows"

func unixModes(t *testing.T) {
	t.Helper()
	if !hasUnixModes {
		t.Skip("no mode bits on Windows: the ACL is checked instead (os_windows_test.go)")
	}
}
