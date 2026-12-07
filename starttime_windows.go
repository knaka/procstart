package main

import (
	"errors"
	"fmt"
	"syscall"
)

// The access right that GetProcessTimes needs at least. It is not defined in package syscall. Unlike PROCESS_QUERY_INFORMATION, it is granted for most processes of other users, too.
const processQueryLimitedInformation = 0x1000

// ERROR_INVALID_PARAMETER, which OpenProcess returns for a PID with no process. It is not defined in package syscall.
const errorInvalidParameter syscall.Errno = 87

// processStartTime returns the creation time of the process as a FILETIME: 100-nanosecond intervals since 1601-01-01 UTC.
func processStartTime(pid uint32) (uint64, error) {
	handle, err := syscall.OpenProcess(processQueryLimitedInformation, false, pid)
	if errors.Is(err, errorInvalidParameter) {
		return 0, fmt.Errorf("no process with PID %d", pid)
	}
	if err != nil {
		return 0, fmt.Errorf("OpenProcess(%d): %w", pid, err)
	}
	defer (func() { _ = syscall.CloseHandle(handle) })()
	var creation, exit, kernel, user syscall.Filetime
	err = syscall.GetProcessTimes(handle, &creation, &exit, &kernel, &user)
	if err != nil {
		return 0, fmt.Errorf("GetProcessTimes(%d): %w", pid, err)
	}
	return uint64(creation.HighDateTime)<<32 | uint64(creation.LowDateTime), nil
}
