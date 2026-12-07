package main

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestProcessStartTime_Self(t *testing.T) {
	before := uint64(time.Now().UnixMicro())
	startTime, err := processStartTime(uint32(os.Getpid()))
	if err != nil {
		t.Fatalf("processStartTime: %v", err)
	}
	if startTime == 0 {
		t.Fatal("got 0")
	}
	// The test process started before the test, but not long ago.
	if startTime > before {
		t.Errorf("start time %d is after now %d", startTime, before)
	}
	if before-startTime > uint64(time.Hour/time.Microsecond) {
		t.Errorf("start time %d is more than an hour before now %d", startTime, before)
	}
	// The value stays the same while the process runs.
	again, err := processStartTime(uint32(os.Getpid()))
	if err != nil {
		t.Fatalf("processStartTime: %v", err)
	}
	if again != startTime {
		t.Errorf("got %d, then %d", startTime, again)
	}
}

func TestProcessStartTime_Child(t *testing.T) {
	self, err := processStartTime(uint32(os.Getpid()))
	if err != nil {
		t.Fatalf("processStartTime: %v", err)
	}
	before := uint64(time.Now().UnixMicro())
	cmd := exec.Command("sleep", "10")
	err = cmd.Start()
	if err != nil {
		t.Fatalf("start child: %v", err)
	}
	defer (func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})()
	child, err := processStartTime(uint32(cmd.Process.Pid))
	if err != nil {
		t.Fatalf("processStartTime: %v", err)
	}
	if child == self {
		t.Errorf("child and self have the same start time %d", child)
	}
	if child < self {
		t.Errorf("child start time %d is before self %d", child, self)
	}
	// Allow a second for the coarser clock that the kernel may use.
	if child+1_000_000 < before {
		t.Errorf("child start time %d is before the child was started at %d", child, before)
	}
}

// findUnusedPID returns a PID that has no process.
func findUnusedPID(t *testing.T) uint32 {
	t.Helper()
	// PID_MAX of macOS is 99999.
	for pid := 99998; pid > 1; pid-- {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			return uint32(pid)
		}
	}
	t.Fatal("no unused PID")
	return 0
}

func TestProcessStartTime_NoProcess(t *testing.T) {
	pid := findUnusedPID(t)
	_, err := processStartTime(pid)
	if err == nil {
		t.Fatalf("no error for PID %d with no process", pid)
	}
	if !strings.Contains(err.Error(), "no process with PID") {
		t.Errorf("unexpected error: %v", err)
	}
}
