package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// The tests in this file cover the model invariants that the store rejects.

func TestDuplicateHandleIdsAreRejected(t *testing.T) {
	store := newTestStore(t)

	node := model.NewNode("a", model.Point{}, "A")
	node.WithHandle(model.NewHandle("in", model.HandleTarget, model.PositionLeft))
	node.WithHandle(model.NewHandle("in", model.HandleSource, model.PositionRight))

	if err := store.AddNode(node); err == nil {
		t.Error("two handles with the same id should be rejected")
	}
}

func TestTheDefaultHandlesMayShareTheEmptyId(t *testing.T) {
	store := newTestStore(t)

	node := model.NewNode("a", model.Point{}, "A")
	node.WithHandle(model.NewHandle("", model.HandleTarget, model.PositionLeft))
	node.WithHandle(model.NewHandle("", model.HandleSource, model.PositionRight))

	if err := store.AddNode(node); err != nil {
		t.Errorf("the default handles should be accepted: %v", err)
	}
}

func TestADuplicateHandleIdIsRejectedOnUpdate(t *testing.T) {
	store := newTestStore(t)

	node := model.NewNode("a", model.Point{}, "A")
	node.WithHandle(model.NewHandle("in", model.HandleTarget, model.PositionLeft))
	if err := store.AddNode(node); err != nil {
		t.Fatalf("AddNode: %v", err)
	}

	err := store.UpdateNode("a", func(n *model.Node) {
		n.WithHandle(model.NewHandle("in", model.HandleSource, model.PositionRight))
	})
	if err == nil {
		t.Error("a duplicate handle id should be rejected")
	}

	after, _ := store.Node("a")
	if len(after.Handles) != 1 {
		t.Errorf("the node has %d handles, want 1", len(after.Handles))
	}
}

func TestADuplicateHandleIdIsRejectedInASet(t *testing.T) {
	store := newTestStore(t)

	node := model.NewNode("a", model.Point{}, "A")
	node.WithHandle(model.NewHandle("in", model.HandleTarget, model.PositionLeft))
	node.WithHandle(model.NewHandle("in", model.HandleSource, model.PositionRight))

	if err := store.SetNodes([]model.Node{node}); err == nil {
		t.Error("two handles with the same id should be rejected")
	}
}
