package testutil

import (
	"encoding/json"
	"testing"

	"github.com/charmbracelet/x/exp/golden"
)

// RequireGolden compares got against the golden file belonging to the running
// test.
//
// The golden file lives at testdata/<TestName>.golden and holds the raw bytes,
// so ANSI escape sequences are preserved and the comparison is exact. Control
// sequences are escaped when the comparison is reported, which keeps a failing
// diff readable in a terminal and reviewable in a pull request.
//
// Regenerate the golden files with:
//
//	task test-update
func RequireGolden(tb testing.TB, got string) {
	tb.Helper()
	golden.RequireEqual(tb, got)
}

// RequireGoldenJSON marshals v as indented JSON and compares the result
// against the golden file belonging to the running test.
//
// Use this for the cell-level terminal snapshots: the JSON is stable, diffable
// and reviewable, and it records the cursor position, the alt-screen flag and
// every cell's content, style and link.
func RequireGoldenJSON(tb testing.TB, v any) {
	tb.Helper()

	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		tb.Fatalf("testutil: marshal golden: %v", err)
	}
	golden.RequireEqual(tb, b)
}
