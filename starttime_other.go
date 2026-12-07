//go:build !windows && !linux && !darwin

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// The format of `lstart` of ps(1) in the C locale, such as "Mon Dec  7 09:15:32 2026".
const lstartLayout = "Mon Jan _2 15:04:05 2006"

// processStartTime returns the start time of the process in seconds since the Unix epoch, from `ps -o lstart= -p <pid>`. ps(1) of BSD, such as that of macOS, has no long options.
func processStartTime(pid uint32) (uint64, error) {
	cmd := exec.Command("ps", "-o", "lstart=", "-p", strconv.FormatUint(uint64(pid), 10))
	// For the day and month names in English.
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	// ps(1) exits with a non-zero status and prints nothing for a PID with no process.
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && len(bytes.TrimSpace(out)) == 0 {
		return 0, fmt.Errorf("no process with PID %d", pid)
	}
	if err != nil {
		return 0, fmt.Errorf("ps(1) for PID %d on %s: %w", pid, runtime.GOOS, err)
	}
	lstart := strings.TrimSpace(string(out))
	startTime, err := time.ParseInLocation(lstartLayout, lstart, time.Local)
	if err != nil {
		return 0, fmt.Errorf("unexpected lstart %q of ps(1) on %s: %w", lstart, runtime.GOOS, err)
	}
	return uint64(startTime.Unix()), nil
}
