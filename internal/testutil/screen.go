package testutil

import (
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/vttest"
)

// The default canvas size, in cells.
//
// 120×40 is the size used by the library's performance benchmark
// (REQ-QUAL-010) and by every recording (REQ-REC-005), so a test that uses
// the default sees exactly what a GIF shows.
const (
	// DefaultCols is the default canvas width in cells.
	DefaultCols = 120
	// DefaultRows is the default canvas height in cells.
	DefaultRows = 40
)

// DefaultWait is how long WaitFor waits before giving up.
//
// It matches the default timeout of a VHS `Wait`, so a test and a tape fail
// at roughly the same moment.
const DefaultWait = 5 * time.Second

// Screen is a pseudo-terminal running a program under test, with a VT
// emulator behind it.
//
// The program believes it is talking to a terminal; the test inspects the
// resulting screen. Assertions are made on cells — "cell (10, 5) contains
// ┐" — which is exact and independent of the font metrics of the machine
// running the test (REQ-REC-031).
//
// The screen snapshots and the tape transcripts are the two halves of the
// visual regression suite: the snapshots assert on the *states* an
// interaction produces, and the tapes assert on the *journeys* (REQ-QUAL-024a,
// REQ-REC-033).
type Screen struct {
	*vttest.Terminal

	tb testing.TB
}

// NewScreen starts a virtual terminal of cols×rows cells.
//
// The terminal is closed when the test finishes.
//
// When the test fails, the screen is written to testdata/failures as a PNG,
// so that a human can see what went wrong (REQ-REC-032).
func NewScreen(tb testing.TB, cols, rows int) *Screen {
	tb.Helper()

	term, err := vttest.NewTerminal(tb, cols, rows)
	if err != nil {
		tb.Fatalf("testutil: new terminal: %v", err)
	}
	tb.Cleanup(func() { _ = term.Close() })

	screen := &Screen{Terminal: term, tb: tb}

	// The picture is written when the test fails, whatever failed it.
	tb.Cleanup(func() {
		if tb.Failed() {
			screen.WriteFailurePNG()
		}
	})

	return screen
}

// NewDefaultScreen starts a virtual terminal of the default 120×40 cells.
func NewDefaultScreen(tb testing.TB) *Screen {
	tb.Helper()
	return NewScreen(tb, DefaultCols, DefaultRows)
}

// Snapshot takes a cell-level snapshot of the screen.
//
// It reads the VT emulator directly rather than going through
// vttest.Terminal.Snapshot, because the two take their locks in opposite
// orders:
//
//   - vttest.Terminal.Snapshot takes the terminal's mutex, and then the
//     emulator's;
//   - the goroutine that feeds the emulator takes the emulator's lock, and
//     then the terminal's mutex — from the alternate-screen callback.
//
// A snapshot taken while the application switches to the alternate screen
// therefore deadlocks, and the test hangs until the Go test timeout. Reading
// the emulator on its own breaks the cycle: the emulator's lock is never
// held while the terminal's mutex is wanted.
//
// The snapshot is otherwise the same shape as vttest's: the cell grid, the
// cursor and the alt-screen flag.
func (s *Screen) Snapshot() vttest.Snapshot {
	emulator := s.Emulator

	cols := emulator.Width()
	rows := emulator.Height()

	snap := vttest.Snapshot{
		Rows:      rows,
		Cols:      cols,
		AltScreen: emulator.IsAltScreen(),
		Cursor: vttest.Cursor{
			Position: vttest.Position(emulator.CursorPosition()),
			Visible:  !emulator.CursorHidden(),
		},
		Cells: make([][]vttest.Cell, rows),
	}

	for y := range rows {
		snap.Cells[y] = make([]vttest.Cell, cols)
		for x := range cols {
			cell := emulator.CellAt(x, y)
			if cell == nil {
				continue
			}
			snap.Cells[y][x] = vttest.Cell{
				Content: cell.Content,
				Width:   cell.Width,
				Style: vttest.Style{
					Fg:             vttest.Color{Color: cell.Style.Fg},
					Bg:             vttest.Color{Color: cell.Style.Bg},
					UnderlineColor: vttest.Color{Color: cell.Style.UnderlineColor},
					Underline:      cell.Style.Underline,
					Attrs:          cell.Style.Attrs,
				},
				Link: vttest.Link(cell.Link),
			}
		}
	}

	return snap
}

// The environment the program under test is started with.
//
// The snapshot records the style of every cell, and the style depends on the
// terminal's colour profile: a program that detects "no colour" draws no
// colour at all, and the snapshot then differs from the committed one even
// though the *content* is identical. The environment is therefore pinned, so
// that the same snapshot is produced on every machine and in CI (REQ-REC-030).
//
// TERM=xterm-256color asks for 256 colours, which is the profile the theme is
// drawn for, and the variables that would override the detection are removed.
var programEnv = []string{
	"TERM=xterm-256color",
	"COLORTERM=",
	"NO_COLOR=",
	"CLICOLOR=",
	"CLICOLOR_FORCE=",
	"TTY_FORCE=",
}

// Run starts cmd attached to the screen and fails the test if it cannot be
// started.
//
// The command's standard streams are wired to the pseudo-terminal, so the
// program sees a TTY, and its environment is pinned so that the colour
// profile is the same everywhere.
func (s *Screen) Run(cmd *exec.Cmd) {
	s.tb.Helper()

	cmd.Env = append(os.Environ(), programEnv...)

	if err := s.Start(cmd); err != nil {
		s.tb.Fatalf("testutil: start %s: %v", cmd.Path, err)
	}

	s.tb.Cleanup(func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		// Reap the process. Without this it lingers as a zombie, and the
		// pseudo-terminal never sees the end of its output.
		_ = cmd.Wait()
	})
}

// Lines returns the screen contents as one string per row, with trailing
// spaces removed.
func (s *Screen) Lines() []string {
	snap := s.Snapshot()

	lines := make([]string, 0, len(snap.Cells))
	for _, row := range snap.Cells {
		var b strings.Builder
		for _, cell := range row {
			b.WriteString(cell.Content)
		}
		lines = append(lines, strings.TrimRight(b.String(), " "))
	}
	return lines
}

// Text returns the screen contents as plain text, one line per row.
func (s *Screen) Text() string {
	return strings.Join(s.Lines(), "\n")
}

// Cell returns the grapheme cluster at the given cell coordinates.
//
// The coordinates are zero-based, with the origin at the top-left of the
// screen.
func (s *Screen) Cell(x, y int) string {
	snap := s.Snapshot()
	if y < 0 || y >= len(snap.Cells) {
		return ""
	}
	row := snap.Cells[y]
	if x < 0 || x >= len(row) {
		return ""
	}
	return row[x].Content
}

// RequireCell fails the test unless the cell at (x, y) contains want.
//
// A cell may hold a wide grapheme cluster, so this compares with Contains
// rather than for equality.
func (s *Screen) RequireCell(x, y int, want string) {
	s.tb.Helper()

	got := s.Cell(x, y)
	if !strings.Contains(got, want) {
		s.tb.Errorf("testutil: cell (%d, %d) = %q, want it to contain %q", x, y, got, want)
	}
}

// RequireContains fails the test unless the screen contains want.
func (s *Screen) RequireContains(want string) {
	s.tb.Helper()

	if !strings.Contains(s.Text(), want) {
		s.tb.Errorf("testutil: screen does not contain %q\nscreen:\n%s", want, s.Text())
	}
}

// RequireNotContains fails the test if the screen contains want.
func (s *Screen) RequireNotContains(want string) {
	s.tb.Helper()

	if strings.Contains(s.Text(), want) {
		s.tb.Errorf("testutil: screen unexpectedly contains %q\nscreen:\n%s", want, s.Text())
	}
}

// RequireSnapshot compares the screen against the committed cell-level
// snapshot belonging to the running test.
//
// The snapshot is a JSON document of the screen's cells: the content, the
// style and the link of every cell, plus the cursor position and the
// alt-screen flag. It is cell-level rather than pixel-level, so it is exact
// and does not depend on the font metrics of the machine running the test
// (REQ-REC-030, REQ-REC-031).
//
// When the snapshot does not match, the report names the cells that differ
// rather than printing the document: a snapshot is a hundred kilobytes of
// JSON, and printing it twice fills the console. A picture of the screen is
// written to testdata/failures as well, so that a human can see what went
// wrong (REQ-REC-030, REQ-REC-031, REQ-REC-032).
func (s *Screen) RequireSnapshot() {
	s.tb.Helper()

	RequireSnapshot(s.tb, s.Snapshot())
}

// WaitFor polls the screen until it contains want, and fails the test if that
// has not happened by the timeout.
//
// This is the test-side equivalent of a VHS `Wait+Screen`: synchronising on
// application state rather than on a fixed sleep, so the test is neither
// flaky on a slow machine nor slow on a fast one.
func (s *Screen) WaitFor(want string, timeout time.Duration) {
	s.tb.Helper()

	deadline := time.Now().Add(timeout)
	for {
		if strings.Contains(s.Text(), want) {
			return
		}
		if time.Now().After(deadline) {
			s.tb.Fatalf("testutil: timed out after %s waiting for %q\nscreen:\n%s", timeout, want, s.Text())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// Type sends printable text to the program under test.
func (s *Screen) Type(text string) {
	s.tb.Helper()
	s.SendText(text)
}

// Draw writes text straight to the screen, as if the program under test had
// printed it.
//
// Use it to set up a screen state without running a program — for instance to
// give the focus indicator something to sit on.
func (s *Screen) Draw(text string) {
	s.tb.Helper()

	if _, err := s.Emulator.Write([]byte(text)); err != nil {
		s.tb.Errorf("testutil: draw %q: %v", text, err)
	}
}

// Press sends a special key press, such as uv.KeyRight or uv.KeyEnter.
func (s *Screen) Press(code rune) {
	s.tb.Helper()
	s.SendKey(uv.KeyPressEvent{Code: code})
}

// Click sends a left mouse click at the given cell coordinates.
func (s *Screen) Click(x, y int) {
	s.tb.Helper()
	s.SendMouse(uv.MouseClickEvent{X: x, Y: y, Button: uv.MouseLeft})
}

// Release sends a left mouse release at the given cell coordinates.
func (s *Screen) Release(x, y int) {
	s.tb.Helper()
	s.SendMouse(uv.MouseReleaseEvent{X: x, Y: y, Button: uv.MouseLeft})
}

// Drag sends a left mouse press at (fromX, fromY) followed by a motion event
// at (toX, toY).
func (s *Screen) Drag(fromX, fromY, toX, toY int) {
	s.tb.Helper()
	s.Click(fromX, fromY)
	s.Motion(toX, toY)
}

// Motion sends a mouse motion event at the given cell coordinates.
func (s *Screen) Motion(x, y int) {
	s.tb.Helper()
	s.SendMouse(uv.MouseMotionEvent{X: x, Y: y, Button: uv.MouseLeft})
}

// Wheel sends a mouse wheel event at the given cell coordinates.
func (s *Screen) Wheel(x, y int, up bool) {
	s.tb.Helper()

	button := uv.MouseWheelDown
	if up {
		button = uv.MouseWheelUp
	}
	s.SendMouse(uv.MouseWheelEvent{X: x, Y: y, Button: button})
}

// WriteFailurePNG writes the current screen to
// testdata/failures/<TestName>.png.
//
// A cell-level assertion says exactly what changed, but a picture is the
// fastest way for a human to see what went wrong (REQ-REC-032).
func (s *Screen) WriteFailurePNG() {
	s.tb.Helper()

	dir := filepath.Join("testdata", "failures")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		s.tb.Errorf("testutil: create %s: %v", dir, err)
		return
	}

	name := strings.ReplaceAll(s.tb.Name(), "/", "_") + ".png"
	path := filepath.Join(dir, name)

	f, err := os.Create(path)
	if err != nil {
		s.tb.Errorf("testutil: create %s: %v", path, err)
		return
	}
	defer f.Close()

	if err := png.Encode(f, s.Image()); err != nil {
		s.tb.Errorf("testutil: encode %s: %v", path, err)
	}
}
