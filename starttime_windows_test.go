package main

import (
	"errors"
	"os"
	"syscall"
	"testing"
	"time"
)

// findUnusedPID returns a PID that has no process.
func findUnusedPID(t *testing.T) uint32 {
	t.Helper()
	// PIDs of Windows are multiples of 4, and OpenProcess ignores the lower 2 bits.
	for pid := uint32(4 * 99999); pid > 4; pid -= 4 {
		handle, err := syscall.OpenProcess(processQueryLimitedInformation, false, pid)
		if err == nil {
			_ = syscall.CloseHandle(handle)
			continue
		}
		if errors.Is(err, errorInvalidParameter) {
			return pid
		}
	}
	t.Fatal("no unused PID")
	return 0
}

// The FILETIME of the Unix epoch.
const unixEpochFiletime = 116_444_736_000_000_000

// TestProcessStartTime_Unit checks that the value is a FILETIME: 100-nanosecond intervals since 1601-01-01 UTC.
func TestProcessStartTime_Unit(t *testing.T) {
	now := uint64(time.Now().UnixNano()/100) + unixEpochFiletime
	startTime, err := processStartTime(uint32(os.Getpid()))
	if err != nil {
		t.Fatalf("processStartTime: %v", err)
	}
	if startTime > now {
		t.Errorf("start time %d is after now %d", startTime, now)
	}
	if now-startTime > uint64(time.Hour/100) {
		t.Errorf("start time %d is more than an hour before now %d", startTime, now)
	}
}
