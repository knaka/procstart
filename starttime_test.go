package main

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

// The environment variable that makes the test binary a child process that only sleeps.
const sleepChildEnv = "PROCSTART_TEST_SLEEP_CHILD"

func TestMain(m *testing.M) {
	if os.Getenv(sleepChildEnv) != "" {
		time.Sleep(time.Minute)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// startChild starts a child process that sleeps until the test ends. It runs the test binary itself, so that no external command is needed.
func startChild(t *testing.T) uint32 {
	t.Helper()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), sleepChildEnv+"=1")
	err := cmd.Start()
	if err != nil {
		t.Fatalf("start child: %v", err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	return uint32(cmd.Process.Pid)
}

// startTimeResolution returns how far apart two processes must start to get different start times.
func startTimeResolution() time.Duration {
	switch runtime.GOOS {
	case "darwin":
		// Microseconds.
		return time.Millisecond
	case "linux":
		// Clock ticks, usually 1/100 seconds.
		return 50 * time.Millisecond
	case "windows":
		// 100 nanoseconds, but updated with the system timer, about 1/64 seconds.
		return 50 * time.Millisecond
	default:
		// Seconds of ps(1).
		return 1100 * time.Millisecond
	}
}

func TestProcessStartTime_Self(t *testing.T) {
	startTime, err := processStartTime(uint32(os.Getpid()))
	if err != nil {
		t.Fatalf("processStartTime: %v", err)
	}
	if startTime == 0 {
		t.Fatal("got 0")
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
	// Start the child late enough to get a start time different from that of this process.
	time.Sleep(startTimeResolution())
	child, err := processStartTime(startChild(t))
	if err != nil {
		t.Fatalf("processStartTime: %v", err)
	}
	if child <= self {
		t.Errorf("child start time %d is not after self %d", child, self)
	}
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
