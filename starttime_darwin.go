package main

import (
	"errors"
	"fmt"

	"golang.org/x/sys/unix"
)

// processStartTime returns the start time of the process in microseconds since the Unix epoch, from `p_starttime` of the `kinfo_proc` that sysctl(3) gives for kern.proc.pid.<pid>.
func processStartTime(pid uint32) (uint64, error) {
	kinfo, err := unix.SysctlKinfoProc("kern.proc.pid", int(pid))
	// For a PID with no process, sysctl(3) succeeds with no data, which SysctlKinfoProc reports as EIO.
	if errors.Is(err, unix.EIO) {
		return 0, fmt.Errorf("no process with PID %d", pid)
	}
	if err != nil {
		return 0, fmt.Errorf("sysctl kern.proc.pid.%d: %w", pid, err)
	}
	startTime := kinfo.Proc.P_starttime
	return uint64(startTime.Sec)*1_000_000 + uint64(startTime.Usec), nil
}
