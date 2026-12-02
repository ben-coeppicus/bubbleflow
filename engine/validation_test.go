package engine

import (
	"errors"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// validation_test.go — the model's rules, checked through the store.

// TestANodeSmallerThanTwoCellsIsClamped checks REQ-MODEL-012.
func TestANodeSmallerThanTwoCellsIsClamped(t *testing.T) {
	n := model.Node{Width: 1, Height: 1}
	size := n.EffectiveSize()
	if size.Width < 2 || size.Height < 2 {
		t.Errorf("the size is %v, want at least 2x2", size)
	}
}

// TestAnExtentSmallerThanTheNodeWins checks REQ-MODEL-023.
func TestAnExtentSmallerThanTheNodeWins(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	n := model.NewNode("a", model.Point{X: 100, Y: 100}, "A")
	n.WithSize(20, 5)
	n.Extent = &model.Extent{MinX: 0, MinY: 0, MaxX: 15, MaxY: 15}
	if err := store.AddNode(n); err != nil {
		t.Fatal(err)
	}

	// The node is at (100, 100), so the press has to be on it.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 105, Y: 102})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 140, Y: 102})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 140, Y: 102})

	after, _ := store.Node("a")
	if after.Position.X < 0 || after.Position.X > 15 {
		t.Errorf("the node is at %v, want it inside the extent 0..15", after.Position)
	}
}

// TestAnInvalidPositionIsRejected checks REQ-MODEL-003.
func TestAnInvalidPositionIsRejected(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	n := model.NewNode("a", model.Point{}, "A")
	n.SourcePosition = model.Position(9)
	if err := store.AddNode(n); err == nil {
		t.Error("an invalid position was accepted")
	} else if !errors.Is(err, model.ErrInvalid) {
		t.Errorf("the error is %v, want ErrInvalid", err)
	}
}

// TestTheTriStateFlagsAreTriState checks REQ-MODEL-015.
func TestTheTriStateFlagsAreTriState(t *testing.T) {
	// nil inherits the flow's default.
	n := model.Node{}
	if !n.IsDraggable(true) {
		t.Error("a nil flag does not inherit true")
	}
	if n.IsDraggable(false) {
		t.Error("a nil flag does not inherit false")
	}

	// An explicit false overrides a true default.
	n.Draggable = model.Bool(false)
	if n.IsDraggable(true) {
		t.Error("an explicit false did not override the default")
	}

	// An explicit true overrides a false default.
	n.Draggable = model.Bool(true)
	if !n.IsDraggable(false) {
		t.Error("an explicit true did not override the default")
	}

	// The store does not normalise an explicit true to nil.
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	node := model.NewNode("a", model.Point{}, "A")
	node.Draggable = model.Bool(true)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}
	after, _ := store.Node("a")
	if after.Draggable == nil {
		t.Error("the store normalised an explicit true to nil")
	}
	if !after.IsDraggable(false) {
		t.Error("the store lost the explicit true")
	}
}

// TestTheDataPayloadIsUntouched checks REQ-MODEL-014.
func TestTheDataPayloadIsUntouched(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	type payload struct{ Name string }
	data := &payload{Name: "hello"}

	node := model.NewNode("a", model.Point{}, "A")
	node.Data = data
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	after, _ := store.Node("a")
	got, ok := after.Data.(*payload)
	if !ok {
		t.Fatalf("the data is %T, want the payload it was given", after.Data)
	}
	if got.Name != "hello" {
		t.Errorf("the data is %v, want it unchanged", got)
	}

	// A nil payload is fine.
	if err := store.AddNode(model.NewNode("b", model.Point{}, "B")); err != nil {
		t.Fatal(err)
	}
	b, _ := store.Node("b")
	if b.Data != nil {
		t.Errorf("the data is %v, want nil", b.Data)
	}
}

// TestTheZeroValueNodeAndEdgeAreStorable checks REQ-MODEL-041.
func TestTheZeroValueNodeAndEdgeAreStorable(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	// A node with only an id is fine.
	if err := store.AddNode(model.Node{ID: "x"}); err != nil {
		t.Errorf("a node with only an id was rejected: %v", err)
	}

	// An edge with only an id is fine; it is dangling, and reported.
	if err := store.AddEdge(model.Edge{ID: "y"}); err != nil {
		t.Errorf("an edge with only an id was rejected: %v", err)
	}
}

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
