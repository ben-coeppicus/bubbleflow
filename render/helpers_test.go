package render

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
)

// helpers_test.go — the helpers the tests share.

// buildStore returns a store with a canvas and two nodes joined by an edge.
func buildStore(t *testing.T, width, height int) *engine.Store {
	t.Helper()

	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(width, height)

	build := model.NewNode("build", model.Point{X: 2, Y: 2}, "Build")
	build.WithSize(16, 3)

	deploy := model.NewNode("deploy", model.Point{X: 38, Y: 2}, "Deploy")
	deploy.WithSize(16, 3)

	if err := store.SetNodes([]model.Node{build, deploy}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "build", "deploy")}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	return store
}

func assertGlyph(t *testing.T, mask *edgeMask, x, y int, want rune) {
	t.Helper()

	got, ok := mask.glyphFor(x, y, unicodeGlyphs())
	if !ok {
		t.Errorf("cell (%d,%d) has no glyph, want %q", x, y, want)
		return
	}
	if got != want {
		t.Errorf("cell (%d,%d) = %q, want %q", x, y, got, want)
	}
}

// nodeID returns the id of the i-th benchmark node.
func nodeID(i int) string {
	return "n" + itoa(i)
}

// edgeID returns the id of the i-th benchmark edge.
func edgeID(i int) string {
	return "e" + itoa(i)
}

// itoa returns a decimal number as a string.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var digits []byte
	for i > 0 {
		digits = append([]byte{byte('0' + i%10)}, digits...)
		i /= 10
	}
	return string(digits)
}

// screenText returns the frame's text, without the escape sequences.
func screenText(frame *Frame) string {
	var out strings.Builder
	for y := 0; y < frame.Height(); y++ {
		for x := 0; x < frame.Width(); x++ {
			out.WriteRune(frame.CellAt(x, y))
		}
		out.WriteRune('\n')
	}
	return out.String()
}

// storeWith builds a store with a single edge between two nodes.
func storeWith(t *testing.T, edge model.Edge) *engine.Store {
	t.Helper()

	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	from := model.NewNode("from", model.Point{X: 2, Y: 4}, "From")
	from.WithSize(10, 3)
	to := model.NewNode("to", model.Point{X: 40, Y: 4}, "To")
	to.WithSize(10, 3)

	if err := store.SetNodes([]model.Node{from, to}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}
	if err := store.SetEdges([]model.Edge{edge}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	return store
}
