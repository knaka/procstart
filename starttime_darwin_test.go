package main

import (
	"os"
	"testing"
	"time"
)

// TestProcessStartTime_Unit checks that the value is in microseconds since the Unix epoch.
func TestProcessStartTime_Unit(t *testing.T) {
	now := uint64(time.Now().UnixMicro())
	startTime, err := processStartTime(uint32(os.Getpid()))
	if err != nil {
		t.Fatalf("processStartTime: %v", err)
	}
	if startTime > now {
		t.Errorf("start time %d is after now %d", startTime, now)
	}
	if now-startTime > uint64(time.Hour/time.Microsecond) {
		t.Errorf("start time %d is more than an hour before now %d", startTime, now)
	}
	// A child started now has a start time near now, allowing a second for a coarser clock.
	before := uint64(time.Now().UnixMicro())
	child, err := processStartTime(startChild(t))
	if err != nil {
		t.Fatalf("processStartTime: %v", err)
	}
	if child+1_000_000 < before {
		t.Errorf("child start time %d is before the child was started at %d", child, before)
	}
}
