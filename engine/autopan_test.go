package engine

import (
	"testing"
	"time"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// autopan_test.go — the automatic panning.

// TestTheAutoPanDoesNotRunWithoutAGesture checks that the tick is cheap
// when nothing is in progress.
func TestTheAutoPanDoesNotRunWithoutAGesture(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(120, 40)

	if store.Tick(16 * time.Millisecond) {
		t.Error("the tick should do nothing without a gesture")
	}
}

// TestTheAutoPanMovesTheViewport checks that a gesture at the edge of the
// canvas pans the viewport (REQ-INPUT-140).
func TestTheAutoPanMovesTheViewport(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(40, 10)

	node := model.NewNode("a", model.Point{X: 30, Y: 5}, "A")
	node.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	// Press on the node, near the right edge, and drag.
	down(store, model.Point{X: 38, Y: 5})
	move(store, model.Point{X: 39, Y: 5})

	before := store.Viewport().X
	store.Tick(100 * time.Millisecond)

	if store.Viewport().X == before {
		t.Error("the viewport did not auto-pan")
	}
}
