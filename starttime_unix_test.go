//go:build !windows

package main

import (
	"errors"
	"syscall"
	"testing"
)

// findUnusedPID returns a PID that has no process.
func findUnusedPID(t *testing.T) uint32 {
	t.Helper()
	// Below PID_MAX of macOS, 99999, and the default pid_max of Linux.
	for pid := 99998; pid > 1; pid-- {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			return uint32(pid)
		}
	}
	t.Fatal("no unused PID")
	return 0
}
