//go:build darwin || linux

package main

import (
	"errors"
	"os/exec"
	"os/signal"
	"syscall"
)

// ignoreBackgroundIO ignores the signal the kernel sends when a background
// process group tries to take the terminal.
//
// Taking the foreground from a background group raises SIGTTOU, and the
// default disposition of SIGTTOU stops the process that does it. Ignoring it
// is the whole point of the tool.
func ignoreBackgroundIO() {
	signal.Ignore(syscall.SIGTTOU)
}

// exitCode returns the code a program that failed to run should be reported
// with, and whether there is one.
//
// A program killed by a signal is reported the way a shell reports it: 128
// plus the number of the signal.
func exitCode(err error) (int, bool) {
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return 0, false
	}

	if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal()), true
	}

	return exit.ExitCode(), true
}
