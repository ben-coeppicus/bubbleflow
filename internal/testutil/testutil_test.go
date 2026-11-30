package testutil_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ben-coeppicus/bubbleflow/internal/testutil"
)

func TestRequireGolden(t *testing.T) {
	// The golden helper writes to testdata/<TestName>.golden relative to the
	// working directory, so run the test in a temporary directory.
	t.Chdir(t.TempDir())

	const want = "hello\nworld\n"

	path := filepath.Join("testdata", t.Name()+".golden")
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(want), 0o600); err != nil {
		t.Fatal(err)
	}

	testutil.RequireGolden(t, want)
}

func TestRequireGoldenJSON(t *testing.T) {
	t.Chdir(t.TempDir())

	type payload struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}

	const want = `{
  "name": "bubbleflow",
  "count": 3
}`

	path := filepath.Join("testdata", t.Name()+".golden")
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(want), 0o600); err != nil {
		t.Fatal(err)
	}

	testutil.RequireGoldenJSON(t, payload{Name: "bubbleflow", Count: 3})
}

func TestScreenReadsCells(t *testing.T) {
	screen := testutil.NewScreen(t, 20, 5)

	screen.Draw("┌───┐\r\n│abc│\r\n└───┘\r\n")

	screen.RequireCell(0, 0, "┌")
	screen.RequireCell(3, 0, "─")
	screen.RequireCell(4, 0, "┐")
	screen.RequireCell(1, 1, "a")
	screen.RequireContains("abc")

	if got, want := screen.Cell(0, 0), "┌"; got != want {
		t.Errorf("Cell(0, 0) = %q, want %q", got, want)
	}
}

func TestScreenLines(t *testing.T) {
	screen := testutil.NewScreen(t, 20, 5)

	screen.Draw("one\r\ntwo\r\n")

	lines := screen.Lines()
	if len(lines) != 5 {
		t.Fatalf("Lines() returned %d lines, want 5", len(lines))
	}
	if lines[0] != "one" {
		t.Errorf("lines[0] = %q, want %q", lines[0], "one")
	}
	if lines[1] != "two" {
		t.Errorf("lines[1] = %q, want %q", lines[1], "two")
	}
}

func TestScreenWaitFor(t *testing.T) {
	screen := testutil.NewScreen(t, 20, 5)

	// Draw from another goroutine so the wait has something to wait for.
	go func() {
		time.Sleep(50 * time.Millisecond)
		screen.Draw("ready\r\n")
	}()

	screen.WaitFor("ready", 5*time.Second)
	screen.RequireContains("ready")
}
