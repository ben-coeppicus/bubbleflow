package main

import (
	"os"
	"strings"
	"testing"
)

// main_test.go — the ttyrun command: the usage, the exit code and the signal.

// TestTheUsageIsReportedWhenThereIsNoProgram checks that ttyrun says what it
// expects and does not run anything.
func TestTheUsageIsReportedWhenThereIsNoProgram(t *testing.T) {
	stderr, code := capture(t, func() int {
		return run(nil, nil)
	})

	if code != 2 {
		t.Errorf("the exit code is %d, want 2", code)
	}
	if !strings.Contains(stderr, "usage: ttyrun") {
		t.Errorf("the usage is not reported: %q", stderr)
	}
}

// TestTheExitCodeOfTheProgramIsReported checks that the code the program
// exits with is the code ttyrun exits with.
func TestTheExitCodeOfTheProgramIsReported(t *testing.T) {
	_, code := capture(t, func() int {
		return run([]string{"/bin/sh", "-c", "exit 7"}, nil)
	})

	if code != 7 {
		t.Errorf("the exit code is %d, want 7", code)
	}
}

// TestAProgramKilledByASignalIsReported checks that a program killed by a
// signal is reported the way a shell reports it.
func TestAProgramKilledByASignalIsReported(t *testing.T) {
	_, code := capture(t, func() int {
		return run([]string{"/bin/sh", "-c", "kill -9 $$"}, nil)
	})

	// 128 + SIGKILL.
	if code != 137 {
		t.Errorf("the exit code is %d, want 137", code)
	}
}

// TestAProgramThatCannotBeRunIsReported checks that a program that is not
// there is an error, not a crash.
func TestAProgramThatCannotBeRunIsReported(t *testing.T) {
	stderr, code := capture(t, func() int {
		return run([]string{"/nonexistent/program"}, nil)
	})

	if code != 1 {
		t.Errorf("the exit code is %d, want 1", code)
	}
	if !strings.Contains(stderr, "ttyrun:") {
		t.Errorf("the failure is not reported: %q", stderr)
	}
}

// capture runs f with the standard error captured, and reports what f
// wrote and the code it returned.
func capture(t *testing.T, f func() int) (string, int) {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}

	original := os.Stderr
	os.Stderr = w

	done := make(chan string, 1)
	go func() {
		var b strings.Builder
		buf := make([]byte, 1024)
		for {
			n, err := r.Read(buf)
			if n > 0 {
				b.Write(buf[:n])
			}
			if err != nil {
				break
			}
		}
		done <- b.String()
	}()

	code := f()

	os.Stderr = original
	_ = w.Close()
	out := <-done
	_ = r.Close()

	return out, code
}
