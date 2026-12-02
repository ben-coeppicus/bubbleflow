package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// drag_test.go — dragging nodes.

func TestDraggingANodeMovesIt(t *testing.T) {
	store := testStore(t)

	start := screen(store, model.Point{X: 15, Y: 6})
	down(store, start)
	move(store, model.Point{X: start.X + 10, Y: start.Y})
	up(store, model.Point{X: start.X + 10, Y: start.Y})

	node, _ := store.Node("a")
	if node.Position.X != 20 {
		t.Errorf("node a is at x %v, want 20", node.Position.X)
	}
}

func TestDraggingBelowTheThresholdDoesNotMoveTheNode(t *testing.T) {
	store := testStore(t)
	store.opts.Interaction.NodeDragThreshold = 3

	start := screen(store, model.Point{X: 15, Y: 6})
	down(store, start)
	move(store, model.Point{X: start.X + 1, Y: start.Y})
	up(store, model.Point{X: start.X + 1, Y: start.Y})

	node, _ := store.Node("a")
	if node.Position.X != 10 {
		t.Errorf("node a is at x %v, want 10", node.Position.X)
	}
}

func TestDraggingRespectsTheExtent(t *testing.T) {
	store := testStore(t)

	_ = store.UpdateNode("a", func(n *model.Node) {
		n.Extent = &model.Extent{MinX: 0, MinY: 0, MaxX: 15, MaxY: 5}
	})

	start := screen(store, model.Point{X: 12, Y: 6})
	down(store, start)
	move(store, model.Point{X: start.X + 50, Y: start.Y})
	up(store, model.Point{X: start.X + 50, Y: start.Y})

	node, _ := store.Node("a")
	if node.Position.X > 15 {
		t.Errorf("node a is at x %v, past its extent", node.Position.X)
	}
}

func TestDraggingSnapsToTheGrid(t *testing.T) {
	store := testStore(t)
	store.opts.Viewport.SnapGrid = &model.Point{X: 10, Y: 10}

	start := screen(store, model.Point{X: 15, Y: 6})
	down(store, start)
	move(store, model.Point{X: start.X + 7, Y: start.Y})
	up(store, model.Point{X: start.X + 7, Y: start.Y})

	node, _ := store.Node("a")
	if node.Position.X != 20 {
		t.Errorf("node a is at x %v, want 20 (snapped)", node.Position.X)
	}
}

func TestDraggingMovesTheWholeSelection(t *testing.T) {
	store := testStore(t)

	store.SetSelection([]string{"a", "b"}, nil)

	start := screen(store, model.Point{X: 15, Y: 6})
	down(store, start)
	move(store, model.Point{X: start.X + 5, Y: start.Y})
	up(store, model.Point{X: start.X + 5, Y: start.Y})

	a, _ := store.Node("a")
	b, _ := store.Node("b")
	if a.Position.X != 15 || b.Position.X != 65 {
		t.Errorf("nodes are at %v and %v, want 15 and 65", a.Position.X, b.Position.X)
	}
}

func TestEscapeCancelsADrag(t *testing.T) {
	store := testStore(t)

	start := screen(store, model.Point{X: 15, Y: 6})
	down(store, start)
	move(store, model.Point{X: start.X + 10, Y: start.Y})

	store.HandleKey(model.KeyEvent{Key: "esc"})
	up(store, model.Point{X: start.X + 10, Y: start.Y})

	node, _ := store.Node("a")
	if node.Position.X != 10 {
		t.Errorf("node a is at x %v, want 10 — the drag should have been cancelled", node.Position.X)
	}
}

// TestADragHandleLimitsTheDragToItsToken checks REQ-MODEL-021 and
// REQ-INPUT-025.
func TestADragHandleLimitsTheDragToItsToken(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	n := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	n.WithSize(20, 5)
	n.Lines = []string{"grip here"}
	if err := store.SetNodes([]model.Node{n}); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateNode("a", func(n *model.Node) { n.DragHandle = "grip" }); err != nil {
		t.Fatal(err)
	}

	before, _ := store.Node("a")

	// The content starts two cells in: the border and the padding. "grip"
	// is at the start of the body line, which is the second content row.
	originX := before.Bounds().X + NodeContentInset
	originY := before.Bounds().Y + NodeContentInset

	// A press on the token drags the node.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: originX, Y: originY + 1})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: originX + 5, Y: originY + 1})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: originX + 5, Y: originY + 1})

	after, _ := store.Node("a")
	if after.Position.X == before.Position.X {
		t.Error("the node was not dragged by its handle")
	}

	// A press on the body does not. The node has moved, so the content
	// starts somewhere else now.
	moved, _ := store.Node("a")
	bodyX := moved.Bounds().X + NodeContentInset
	bodyY := moved.Bounds().Y + NodeContentInset

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: bodyX + 8, Y: bodyY + 1})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: bodyX + 13, Y: bodyY + 1})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: bodyX + 13, Y: bodyY + 1})

	after2, _ := store.Node("a")
	if after2.Position.X != moved.Position.X {
		t.Errorf("the node was dragged by its body: %v -> %v", moved.Position, after2.Position)
	}
}

func TestTheDragHandleLimitsTheDrag(t *testing.T) {
	store := eventStore(t)

	node, _ := store.Node("a")
	node.DragHandle = "grip"
	if err := store.UpdateNode("a", func(n *model.Node) {
		n.DragHandle = "grip"
	}); err != nil {
		t.Fatalf("UpdateNode: %v", err)
	}

	store.opts.Interaction.DragHandleLookup = func(n model.Node, screen model.Point) (string, bool) {
		if screen.X < 20 {
			return "grip", true
		}
		return "label", true
	}

	// A press on the handle drags the node.
	at := screen(store, model.Point{X: 12, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: at.X, Y: at.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: at.X + 5, Y: at.Y})

	after, _ := store.Node("a")
	if after.Position.X == 10 {
		t.Error("the node should have been dragged")
	}
}

func TestTheDragHandleBlocksTheRestOfTheNode(t *testing.T) {
	store := eventStore(t)

	if err := store.UpdateNode("a", func(n *model.Node) {
		n.DragHandle = "grip"
	}); err != nil {
		t.Fatalf("UpdateNode: %v", err)
	}

	store.opts.Interaction.DragHandleLookup = func(n model.Node, screen model.Point) (string, bool) {
		return "label", true
	}

	at := screen(store, model.Point{X: 25, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: at.X, Y: at.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: at.X + 5, Y: at.Y})

	after, _ := store.Node("a")
	if after.Position.X != 10 {
		t.Error("the node should not have been dragged")
	}
}

// TestAJitterDoesNotDragANode checks REQ-INPUT-023.
func TestAJitterDoesNotDragANode(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	n := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	n.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{n}); err != nil {
		t.Fatal(err)
	}

	before, _ := store.Node("a")

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 6, Y: 5})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 7, Y: 5})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 7, Y: 5})

	after, _ := store.Node("a")
	if after.Position != before.Position {
		t.Errorf("a one-cell jitter moved the node: %v -> %v", before.Position, after.Position)
	}
}

// TestAGroupDragMovesTheWholeSelection checks REQ-INPUT-022.
func TestAGroupDragMovesTheWholeSelection(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	if err := store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{X: 5, Y: 5}, "A"),
		model.NewNode("b", model.Point{X: 40, Y: 5}, "B"),
	}); err != nil {
		t.Fatal(err)
	}
	store.SetSelection([]string{"a", "b"}, nil)

	before, _ := store.Node("a")
	beforeB, _ := store.Node("b")

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 6, Y: 5})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 11, Y: 5})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 11, Y: 5})

	after, _ := store.Node("a")
	afterB, _ := store.Node("b")

	if after.Position.X == before.Position.X {
		t.Error("the dragged node did not move")
	}
	if afterB.Position.X == beforeB.Position.X {
		t.Error("the other selected node did not move")
	}
}

// TestDraggingAGroupMovesItsSubtree checks REQ-SUB-031.
func TestDraggingAGroupMovesItsSubtree(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	group := model.NewNode("group", model.Point{X: 5, Y: 5}, "Group")
	group.Type = model.GroupType
	group.WithSize(30, 10)

	child := model.NewNode("child", model.Point{X: 2, Y: 2}, "Child")
	child.WithSize(12, 3)
	child.ParentID = "group"

	grandchild := model.NewNode("grandchild", model.Point{X: 2, Y: 2}, "Grandchild")
	grandchild.WithSize(12, 3)
	grandchild.ParentID = "child"

	if err := store.SetNodes([]model.Node{group, child, grandchild}); err != nil {
		t.Fatal(err)
	}

	before := store.AbsolutePosition("grandchild")

	// Drag the group.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 6, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 16, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 16, Y: 6})

	after := store.AbsolutePosition("grandchild")
	if after.X != before.X+10 {
		t.Errorf("the grandchild moved by %v, want 10", after.X-before.X)
	}
}
