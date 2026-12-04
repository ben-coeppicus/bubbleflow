// Command ttyrun runs a program on the terminal.
//
// Air runs the program it starts in a process group of its own, and that
// group is in the *background* of the terminal: the terminal belongs to
// whoever started air. A program that reads the terminal from a background
// process group is stopped by the kernel with SIGTTIN, and never sees a key.
// That is what stops a Bubble Tea program from working under air.
//
// ttyrun takes the foreground of the terminal for its own process group
// before it starts the program, hands the terminal to the program as its
// standard input, output and error, and gives the foreground back when the
// program ends.
//
// Usage:
//
//	ttyrun <program> [args...]
//
// It is a development tool. It is not part of the library, and the library
// does not depend on it: a program that runs in the foreground — from a
// shell, or from a terminal multiplexer — needs none of this.
//
// See docs/design/development.md for the whole development loop.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
)

// errUnsupported says that this platform cannot hand the foreground of a
// terminal to a process group.
//
// It is not a failure: there is no portable way to do it, so the program
// runs with the terminal it inherited, which is what a program run from a
// shell needs anyway.
var errUnsupported = errors.New("not supported on this platform")

func main() {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		// There is no terminal to take. The program gets what it gets.
		tty = nil
	}

	os.Exit(run(os.Args[1:], tty))
}

// run runs the program on the given terminal and reports the code it should
// exit with.
//
// A nil terminal means there is none: the program runs with the standard
// streams it inherited.
func run(argv []string, tty *os.File) int {
	if len(argv) == 0 {
		fmt.Fprintln(os.Stderr, "usage: ttyrun <program> [args...]")
		return 2
	}

	if tty == nil {
		return start(argv, nil)
	}
	defer tty.Close()

	// Taking the foreground from a background group raises SIGTTOU, which
	// stops the process that does it. Ignoring it is the whole point.
	ignoreBackgroundIO()

	// The signals that stop the program must not stop us: we are the one
	// that gives the terminal back when the program is done.
	//
	// The channel is never read — that is the point. A Go handler is reset
	// to the default in the child, so the program still sees the default
	// disposition of SIGINT.
	stopped := make(chan os.Signal, 1)
	signal.Notify(stopped, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(stopped)

	restore, took, err := takeForeground(tty)
	if err != nil && !errors.Is(err, errUnsupported) {
		fmt.Fprintf(os.Stderr, "ttyrun: cannot take the foreground: %v\n", err)
	}
	if took {
		defer restore()

		// A program that was killed leaves the terminal in a state it
		// cannot draw in: the alternate screen is still up, and the input
		// is still raw. Put the terminal back before the program starts.
		resetTerminal(tty)
	}

	return start(argv, tty)
}

// start runs the program and reports the code it exited with.
//
// The program stays in the process group of ttyrun, which is the foreground
// group of the terminal: that is what lets it read the keys.
func start(argv []string, tty *os.File) int {
	cmd := exec.Command(argv[0], argv[1:]...)
	if tty != nil {
		cmd.Stdin = tty
		cmd.Stdout = tty
		cmd.Stderr = tty
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{}

	err := cmd.Run()
	if err == nil {
		return 0
	}

	if code, ok := exitCode(err); ok {
		return code
	}

	fmt.Fprintf(os.Stderr, "ttyrun: %v\n", err)
	return 1
}

// resetTerminal puts the terminal back into a state a program can draw in.
//
// The escape sequences leave the alternate screen and show the cursor. The
// `stty sane` puts the input modes back — canonical input, echo, and the
// signals Ctrl-C raises — which is what a program that was killed leaves
// behind.
//
// Both are best effort: a terminal that is already fine does not mind.
func resetTerminal(tty *os.File) {
	_, _ = tty.WriteString("\x1b[?1049l\x1b[?25h")

	stty := exec.Command("stty", "sane")
	stty.Stdin = tty
	_ = stty.Run()
}

// touch

// touch

// touch

// touch
