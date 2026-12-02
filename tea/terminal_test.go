package tea_test

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ben-coeppicus/bubbleflow/internal/testutil"
)

// terminal_test.go — the examples in a virtual terminal.

// buildExample compiles an example into a temporary binary.
//
// The examples are built rather than run with `go run`, because `go run` writes
// the build's output to the same terminal the program draws on.
func buildExample(t *testing.T, name string) string {
	t.Helper()

	binary := filepath.Join(t.TempDir(), name)

	cmd := exec.Command("go", "build", "-o", binary, "../examples/"+name)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build %s: %v\n%s", name, err, out)
	}

	return binary
}

// TestExampleBasicInAVirtualTerminal runs the basic example in a virtual
// terminal and checks that the graph actually appears.
//
// This is the shape the VHS tapes take: a program, driven through a real
// pseudo-terminal, with the screen asserted on afterwards.
func TestExampleBasicInAVirtualTerminal(t *testing.T) {
	screen := testutil.NewDefaultScreen(t)

	cmd := exec.Command(buildExample(t, "basic"))
	screen.Run(cmd)

	// Wait for the graph to be drawn.
	screen.WaitFor("Hello", 60*time.Second)

	text := screen.Text()
	if !strings.Contains(text, "Hello") {
		t.Errorf("the first node is not on the screen:\n%s", text)
	}
	if !strings.Contains(text, "World") {
		t.Errorf("the second node is not on the screen:\n%s", text)
	}
	if !strings.Contains(text, "─") {
		t.Errorf("the edge is not on the screen:\n%s", text)
	}
}

// TestExampleWorkflowInAVirtualTerminal runs the workflow example and checks
// that the chrome panels appear.
func TestExampleWorkflowInAVirtualTerminal(t *testing.T) {
	screen := testutil.NewDefaultScreen(t)

	cmd := exec.Command(buildExample(t, "workflow"))
	screen.Run(cmd)

	screen.WaitFor("Build", 60*time.Second)

	text := screen.Text()
	if !strings.Contains(text, "Build") {
		t.Errorf("the workflow is not on the screen:\n%s", text)
	}
}

// TestTabMovesTheFocus checks that the keyboard reaches the engine: the focused
// node is drawn differently, so the screen changes.
func TestTabMovesTheFocus(t *testing.T) {
	screen := testutil.NewDefaultScreen(t)

	cmd := exec.Command(buildExample(t, "workflow"))
	screen.Run(cmd)

	screen.WaitFor("Build", 60*time.Second)
	before := screen.Text()

	// Tab moves the focus to the next node.
	screen.Press('\t')
	time.Sleep(300 * time.Millisecond)

	after := screen.Text()
	if before == after {
		t.Errorf("the focus did not move:\n%s", after)
	}
}

// TestDraggingANodeMovesIt drags a node with the mouse and checks that it
// moved.
//
// This is the test that catches a press being treated as a whole click: a drag
// is a press, some motions and a release, so a press that also releases would
// end the gesture before it began.
func TestDraggingANodeMovesIt(t *testing.T) {
	screen := testutil.NewDefaultScreen(t)

	cmd := exec.Command(buildExample(t, "workflow"))
	screen.Run(cmd)

	screen.WaitFor("Build", 60*time.Second)

	// Find the node on the screen, and drag it to the right.
	start := findCell(t, screen, "Build")
	screen.Click(start[0]+2, start[1])
	time.Sleep(100 * time.Millisecond)
	screen.Drag(start[0]+2, start[1], start[0]+12, start[1])
	time.Sleep(300 * time.Millisecond)

	after := findCell(t, screen, "Build")
	if after[0] == start[0] {
		t.Errorf("the node did not move: it was at column %d and still is\n%s",
			start[0], screen.Text())
	}
}

// findCell returns the column and row of the first cell holding the given
// text.
func findCell(t *testing.T, screen *testutil.Screen, text string) [2]int {
	t.Helper()

	lines := screen.Lines()
	for row, line := range lines {
		column := strings.Index(line, text)
		if column >= 0 {
			return [2]int{column, row}
		}
	}

	t.Fatalf("%q is not on the screen:\n%s", text, screen.Text())
	return [2]int{}
}
