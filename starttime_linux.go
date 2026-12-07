package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"
)

// processStartTime returns the 22nd field of /proc/<pid>/stat: the start time of the process in clock ticks since boot.
func processStartTime(pid uint32) (uint64, error) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if errors.Is(err, fs.ErrNotExist) {
		return 0, fmt.Errorf("no process with PID %d", pid)
	}
	if err != nil {
		return 0, err
	}
	// The 2nd field, the command name in parentheses, can contain spaces and parentheses, so count the fields from after its last ")".
	stat := string(data)
	i := strings.LastIndexByte(stat, ')')
	if i < 0 {
		return 0, fmt.Errorf("unexpected format of /proc/%d/stat", pid)
	}
	// Fields from the 3rd on.
	fields := strings.Fields(stat[i+1:])
	const startTimeIndex = 22 - 3
	if len(fields) <= startTimeIndex {
		return 0, fmt.Errorf("unexpected format of /proc/%d/stat", pid)
	}
	return strconv.ParseUint(fields[startTimeIndex], 10, 64)
}
