//go:build !darwin && !linux

package main

import (
	"errors"
	"os"
)

// takeForeground is not implemented on this platform: there is no portable
// way to hand the foreground of a terminal to a process group.
//
// The program still runs, with the terminal it inherited, which is what a
// program run from a shell needs anyway.
func takeForeground(_ *os.File) (restore func(), took bool, err error) {
	return nil, false, errors.New("not supported on this platform")
}
