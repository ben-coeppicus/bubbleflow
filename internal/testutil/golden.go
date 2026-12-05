package testutil

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/exp/golden"
	"github.com/charmbracelet/x/vttest"
)

// maxSnapshotDifferences is how many differing cells a snapshot failure
// reports before it stops.
//
// A snapshot holds thousands of cells, and a wholesale difference would print
// thousands of lines. The report says how many cells differ and shows the
// first few, which is what a human needs (REQ-REC-031).
const maxSnapshotDifferences = 20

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
// Use this for a small JSON value. For a terminal snapshot use
// [RequireSnapshot], which reports the cells that differ instead of printing
// the whole document.
func RequireGoldenJSON(tb testing.TB, v any) {
	tb.Helper()

	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		tb.Fatalf("testutil: marshal golden: %v", err)
	}
	golden.RequireEqual(tb, b)
}

// RequireSnapshot compares a terminal snapshot against the golden file
// belonging to the running test.
//
// The golden file is the JSON of the snapshot, exactly as before, so the
// committed files stay valid. What changes is the *report*: a snapshot is a
// hundred kilobytes of JSON, and the generic golden helper prints the whole
// document twice — which fills a console, and a CI log, with megabytes of
// noise.
//
// This one names the cells that differ instead: "cell (12, 40): content '·'
// != ' '". That is what a cell-level snapshot is for — it says *what* changed,
// not just that something changed (REQ-REC-030, REQ-REC-031).
func RequireSnapshot(tb testing.TB, snap vttest.Snapshot) {
	tb.Helper()

	got, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		tb.Fatalf("testutil: marshal golden: %v", err)
	}

	// The golden package owns the -update flag and the file format, so the
	// regeneration is left to it.
	if updating() {
		golden.RequireEqual(tb, string(got))
		return
	}

	path := filepath.Join("testdata", tb.Name()+".golden")

	want, err := os.ReadFile(path)
	if err != nil {
		tb.Fatalf("testutil: read golden %s: %v (run 'task test-update' to create it)", path, err)
	}

	// A checkout on Windows gives the golden file CRLF line endings.
	want = bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))

	if bytes.Equal(want, got) {
		return
	}

	tb.Fatalf("testutil: %s does not match:\n\n%s", path, snapshotDifference(want, got))
}

// updating reports whether the golden files are to be regenerated.
//
// The flag belongs to the golden package, which registers it; this reads it
// rather than registering a second one with the same name.
func updating() bool {
	f := flag.Lookup("update")
	return f != nil && f.Value.String() == "true"
}

// snapshotDifference describes how two snapshots differ.
//
// The report is bounded: it names the cells that differ, up to a limit, and
// says how many there are in total.
func snapshotDifference(want, got []byte) string {
	var w, g vttest.Snapshot
	if err := json.Unmarshal(want, &w); err != nil {
		return fmt.Sprintf("the golden file is not a snapshot: %v", err)
	}
	if err := json.Unmarshal(got, &g); err != nil {
		return fmt.Sprintf("the snapshot is not valid JSON: %v", err)
	}

	var b strings.Builder

	if w.Rows != g.Rows || w.Cols != g.Cols {
		fmt.Fprintf(&b, "size: %d×%d != %d×%d\n", w.Rows, w.Cols, g.Rows, g.Cols)
	}
	if w.AltScreen != g.AltScreen {
		fmt.Fprintf(&b, "alt screen: %t != %t\n", w.AltScreen, g.AltScreen)
	}
	if w.Cursor.Position != g.Cursor.Position {
		fmt.Fprintf(&b, "cursor: %v != %v\n", w.Cursor.Position, g.Cursor.Position)
	}
	if w.Cursor.Visible != g.Cursor.Visible {
		fmt.Fprintf(&b, "cursor visible: %t != %t\n", w.Cursor.Visible, g.Cursor.Visible)
	}

	cells, shown := cellDifferences(w.Cells, g.Cells)

	if cells == 0 {
		b.WriteString("the cells are the same; something else differs\n")
		return b.String()
	}

	fmt.Fprintf(&b, "%d of %d cells differ\n", cells, len(g.Cells)*maxCols(g.Cells))
	for _, d := range shown {
		b.WriteString("  " + d + "\n")
	}
	if cells > len(shown) {
		fmt.Fprintf(&b, "  ... and %d more\n", cells-len(shown))
	}

	return b.String()
}

// cellDifferences reports the cells that differ between two cell grids.
//
// The report is bounded by [maxSnapshotDifferences]; the first return value is
// the *total* number of differing cells.
func cellDifferences(want, got [][]vttest.Cell) (int, []string) {
	total := 0
	var shown []string

	for row := range got {
		for col := range got[row] {
			var w vttest.Cell
			if row < len(want) && col < len(want[row]) {
				w = want[row][col]
			}

			diff := describeCellDifference(w, got[row][col])
			if diff == "" {
				continue
			}

			total++
			if len(shown) < maxSnapshotDifferences {
				shown = append(shown, fmt.Sprintf("cell (%d, %d): %s", row, col, diff))
			}
		}
	}

	return total, shown
}

// describeCellDifference describes how two cells differ, or returns the empty
// string when they are the same.
func describeCellDifference(want, got vttest.Cell) string {
	var parts []string

	if want.Content != got.Content {
		parts = append(parts, fmt.Sprintf("content %q != %q", want.Content, got.Content))
	}
	if want.Width != got.Width {
		parts = append(parts, fmt.Sprintf("width %d != %d", want.Width, got.Width))
	}
	if a, b := colorText(want.Style.Fg), colorText(got.Style.Fg); a != b {
		parts = append(parts, fmt.Sprintf("fg %s != %s", a, b))
	}
	if a, b := colorText(want.Style.Bg), colorText(got.Style.Bg); a != b {
		parts = append(parts, fmt.Sprintf("bg %s != %s", a, b))
	}
	if a, b := colorText(want.Style.UnderlineColor), colorText(got.Style.UnderlineColor); a != b {
		parts = append(parts, fmt.Sprintf("underline colour %s != %s", a, b))
	}
	if want.Style.Underline != got.Style.Underline {
		parts = append(parts, fmt.Sprintf("underline %d != %d", want.Style.Underline, got.Style.Underline))
	}
	if want.Style.Attrs != got.Style.Attrs {
		parts = append(parts, fmt.Sprintf("attrs %d != %d", want.Style.Attrs, got.Style.Attrs))
	}
	if want.Link != got.Link {
		parts = append(parts, fmt.Sprintf("link %+v != %+v", want.Link, got.Link))
	}

	return strings.Join(parts, ", ")
}

// colorText is the text form of a colour: the number for an ANSI colour, the
// hex for a true-colour one, and "none" for no colour at all.
func colorText(c vttest.Color) string {
	b, err := json.Marshal(c)
	if err != nil {
		return "?"
	}

	text := strings.Trim(string(b), `"`)
	if text == "" {
		return "none"
	}

	return text
}

// maxCols is the width of the widest row of a cell grid.
func maxCols(cells [][]vttest.Cell) int {
	cols := 0
	for _, row := range cells {
		if len(row) > cols {
			cols = len(row)
		}
	}
	return cols
}
