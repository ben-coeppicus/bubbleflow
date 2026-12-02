package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// layout_test.go — the layout seam.

// TestTheLayoutSeam checks the layout interface.
func TestTheLayoutSeam(t *testing.T) {
	store := eventStore(t)

	layout := model.LayoutFunc(func(nodes []model.Node, edges []model.Edge) ([]model.Node, error) {
		for i := range nodes {
			nodes[i].Position = model.Point{X: float64(i * 10), Y: 0}
		}
		return nodes, nil
	})

	if err := store.ApplyLayout(layout); err != nil {
		t.Fatalf("ApplyLayout: %v", err)
	}

	node, _ := store.Node("a")
	if node.Position.X != 0 {
		t.Errorf("the node is at %v, want it at the origin", node.Position)
	}
}
