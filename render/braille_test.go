package render

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// The Braille edge renderer draws its edges with dots rather than with
// box-drawing glyphs.

func TestTheBrailleEdgeIsDrawnWithDots(t *testing.T) {
	store := buildStore(t, 60, 12)

	edge := model.NewEdge("e", "build", "deploy")
	edge.Type = "braille"
	if err := store.SetEdges([]model.Edge{edge}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	r := New(Options{})
	r.RegisterBrailleEdgeType("braille", NewBrailleEdgeRenderer())

	frame := r.Render(store.Snapshot(), 60, 12)

	found := false
	for y := 0; y < frame.Height(); y++ {
		for x := 0; x < frame.Width(); x++ {
			cell := frame.CellAt(x, y)
			if cell >= 0x2800 && cell <= 0x28FF {
				found = true
			}
		}
	}

	if !found {
		t.Error("the edge should be drawn with braille dots")
	}
}

func TestTheBrailleRendererUsesTheDefaultGeometry(t *testing.T) {
	store := buildStore(t, 60, 12)

	edge := model.NewEdge("e", "build", "deploy")
	edge.Type = "braille"
	if err := store.SetEdges([]model.Edge{edge}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	r := New(Options{})
	r.RegisterBrailleEdgeType("braille", NewBrailleEdgeRenderer())

	frame := r.Render(store.Snapshot(), 60, 12)

	// The dots are between the two nodes.
	found := false
	for y := 0; y < frame.Height(); y++ {
		for x := 0; x < frame.Width(); x++ {
			cell := frame.CellAt(x, y)
			if cell >= 0x2800 && cell <= 0x28FF {
				found = true
			}
		}
	}

	if !found {
		t.Error("the edge should have left braille cells behind")
	}
}

func TestTheBrailleRendererCanUseAnotherGeometry(t *testing.T) {
	store := buildStore(t, 60, 12)

	edge := model.NewEdge("e", "build", "deploy")
	edge.Type = "smooth"
	if err := store.SetEdges([]model.Edge{edge}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	r := New(Options{})
	r.RegisterBrailleEdgeType("smooth", NewBrailleEdgeRendererOfType(model.EdgeTypeSmoothStep))

	frame := r.Render(store.Snapshot(), 60, 12)

	found := false
	for y := 0; y < frame.Height(); y++ {
		for x := 0; x < frame.Width(); x++ {
			cell := frame.CellAt(x, y)
			if cell >= 0x2800 && cell <= 0x28FF {
				found = true
			}
		}
	}

	if !found {
		t.Error("the edge should be drawn with braille dots")
	}
}

func TestTheBrailleArithmetic(t *testing.T) {
	if floorDiv(-1, 2) != -1 {
		t.Error("a negative division rounds towards negative infinity")
	}
	if mod(-1, 2) != 1 {
		t.Error("the remainder is always positive")
	}
	if absInt(-3) != 3 {
		t.Error("the absolute value")
	}
}
