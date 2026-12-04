//go:build !darwin && !linux

package main

import (
	"errors"
	"os/exec"
)

// ignoreBackgroundIO does nothing on this platform.
//
// The kernel's terminal-foreground rules are a Unix thing; there is no
// equivalent signal to ignore elsewhere.
func ignoreBackgroundIO() {}

// exitCode returns the code a program that failed to run should be reported
// with, and whether there is one.
//
// A program killed by a signal is not reported the way a shell reports it
// here: there is no signal number to add to 128.
func exitCode(err error) (int, bool) {
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		return 0, false
	}

	return exit.ExitCode(), true
}
