// Main package. procstart prints a value that identifies when the process with the given PID started, so that a reused PID gives another value. It is a sandbox for $INVOCATION_ID of .mise.toml, to get the value on Windows without MSYS2, PowerShell or wmic.
//
// Usage: procstart <pid>
package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
)

var appID = "procstart"

type entryParams struct {
	exeName string
	stdin   io.Reader
	stdout  io.Writer
	stderr  io.Writer
}

// procstartEntry is the entry point.
func procstartEntry(args []string, params *entryParams) (err error) {
	if len(args) != 1 {
		return fmt.Errorf("usage: %s <pid>", params.exeName)
	}
	pid, err := strconv.ParseUint(args[0], 10, 32)
	if err != nil {
		return fmt.Errorf("invalid PID %q: %w", args[0], err)
	}
	startTime, err := processStartTime(uint32(pid))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(params.stdout, startTime)
	return
}

func main() {
	err := procstartEntry(os.Args[1:], &entryParams{exeName: os.Args[0], stdin: os.Stdin, stdout: os.Stdout, stderr: os.Stderr})
	if err != nil {
		log.Fatalf("%s: %v\n", appID, err)
	}
}
