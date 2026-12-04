//go:build darwin || linux

package main

import (
	"os"
	"syscall"
	"unsafe"
)

// takeForeground gives the terminal to the process group of this process,
// and returns the function that gives it back.
//
// The terminal has one foreground process group: the one whose members may
// read the keys, and whose members are stopped when they try to. Air starts
// the program it runs in a group of its own, which is in the background, so
// the program would be stopped by SIGTTIN the moment it reads the terminal.
//
// Giving the foreground to our own group — the group the program inherits —
// is what makes the program usable.
//
// It reports whether it took the foreground. When the process group is
// already the foreground group — which is the case when the program is run
// from a shell — there is nothing to take, and the terminal is left alone.
func takeForeground(tty *os.File) (restore func(), took bool, err error) {
	fd := int(tty.Fd())

	previous, err := foregroundGroup(fd)
	if err != nil {
		return nil, false, err
	}

	if previous == syscall.Getpgrp() {
		return func() {}, false, nil
	}

	if err := setForegroundGroup(fd, syscall.Getpgrp()); err != nil {
		return nil, false, err
	}

	return func() {
		_ = setForegroundGroup(fd, previous)
	}, true, nil
}

// foregroundGroup returns the process group that owns the terminal.
func foregroundGroup(fd int) (int, error) {
	var group int

	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TIOCGPGRP),
		uintptr(unsafe.Pointer(&group)),
	)
	if errno != 0 {
		return 0, errno
	}

	return group, nil
}

// setForegroundGroup gives the terminal to the process group.
//
// The process group is passed by pointer: the kernel copies it out of the
// address space of the caller, on Linux and on Darwin alike.
func setForegroundGroup(fd, group int) error {
	value := group

	_, _, errno := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(fd),
		uintptr(syscall.TIOCSPGRP),
		uintptr(unsafe.Pointer(&value)),
	)
	if errno != 0 {
		return errno
	}

	return nil
}
