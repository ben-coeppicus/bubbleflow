package testutil

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/vttest"
)

// golden_test.go — the golden helpers: the text one, the JSON one, and the
// snapshot one.

// TestRequireSnapshotMatchesTheGoldenFile checks that a snapshot that matches
// its golden file passes.
func TestRequireSnapshotMatchesTheGoldenFile(t *testing.T) {
	t.Chdir(t.TempDir())

	snap := vttest.Snapshot{
		Rows: 2,
		Cols: 3,
		Cells: [][]vttest.Cell{
			{{Content: "a"}, {Content: "b"}, {Content: "c"}},
			{{Content: "d"}, {Content: "e"}, {Content: "f"}},
		},
	}

	writeGolden(t, t.Name(), string(snapshotJSON(t, snap)))

	RequireSnapshot(t, snap)
}

// TestSnapshotDifferenceNamesTheCellsThatDiffer checks that the report names
// the cells that differ.
//
// The report is the point of the helper: a snapshot is a hundred kilobytes of
// JSON, and printing the whole document twice fills the console (REQ-REC-031).
func TestSnapshotDifferenceNamesTheCellsThatDiffer(t *testing.T) {
	want := vttest.Snapshot{
		Rows: 2,
		Cols: 3,
		Cells: [][]vttest.Cell{
			{{Content: "a"}, {Content: "b"}, {Content: "c"}},
			{{Content: "d"}, {Content: "e"}, {Content: "f"}},
		},
	}

	got := want
	got.Cells = [][]vttest.Cell{
		{{Content: "a"}, {Content: "X"}, {Content: "c"}},
		{{Content: "d"}, {Content: "e"}, {Content: "f"}},
	}

	report := snapshotDifference(snapshotJSON(t, want), snapshotJSON(t, got))

	for _, want := range []string{"1 of 6 cells differ", `cell (0, 1): content "b" != "X"`} {
		if !strings.Contains(report, want) {
			t.Errorf("the report does not mention %q:\n%s", want, report)
		}
	}
}

// TestSnapshotDifferenceReportsEveryKindOfDifference checks that a difference
// in the size, the cursor or a cell's style is reported too.
func TestSnapshotDifferenceReportsEveryKindOfDifference(t *testing.T) {
	want := vttest.Snapshot{
		Rows: 1,
		Cols: 2,
		Cells: [][]vttest.Cell{
			{{Content: "a"}, {Content: "b"}},
		},
	}

	got := want
	got.Rows = 2
	got.Cursor.Position.X = 4
	got.Cells = [][]vttest.Cell{
		{{Content: "a", Style: vttest.Style{Fg: vttest.Color{Color: ansi.IndexedColor(240)}}}},
	}

	report := snapshotDifference(snapshotJSON(t, want), snapshotJSON(t, got))

	for _, want := range []string{"size: 1×2 != 2×2", "cursor: {0 0} != {4 0}", "fg none != 240"} {
		if !strings.Contains(report, want) {
			t.Errorf("the report does not mention %q:\n%s", want, report)
		}
	}
}

// TestSnapshotDifferenceIsBounded checks that a wholesale difference does not
// produce a report with a line per cell.
func TestSnapshotDifferenceIsBounded(t *testing.T) {
	want := vttest.Snapshot{Rows: 40, Cols: 120}
	got := want

	want.Cells = make([][]vttest.Cell, 40)
	got.Cells = make([][]vttest.Cell, 40)
	for row := range want.Cells {
		want.Cells[row] = make([]vttest.Cell, 120)
		got.Cells[row] = make([]vttest.Cell, 120)
		for col := range want.Cells[row] {
			want.Cells[row][col] = vttest.Cell{Content: "a"}
			got.Cells[row][col] = vttest.Cell{Content: "b"}
		}
	}

	report := snapshotDifference(snapshotJSON(t, want), snapshotJSON(t, got))

	if !strings.Contains(report, "4800 of 4800 cells differ") {
		t.Errorf("the report does not count the cells:\n%s", report)
	}
	if !strings.Contains(report, "and 4780 more") {
		t.Errorf("the report does not bound the list of cells:\n%s", report)
	}
	if lines := strings.Count(report, "\n"); lines > maxSnapshotDifferences+5 {
		t.Errorf("the report has %d lines, which is not bounded:\n%s", lines, report)
	}
}

// writeGolden writes a golden file for a test.
func writeGolden(t *testing.T, name, content string) {
	t.Helper()

	path := filepath.Join("testdata", name+".golden")
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// snapshotJSON is the JSON form of a snapshot: the golden file holds exactly
// this.
func snapshotJSON(t *testing.T, snap vttest.Snapshot) []byte {
	t.Helper()

	b, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		t.Fatal(err)
	}

	return b
}
