package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// The interaction machine is driven with synthetic pointer events, which is
// what makes it testable without a terminal.

// testStore returns a store with a canvas and two nodes side by side.
func testStore(t *testing.T) *Store {
	t.Helper()

	store := newTestStore(t)
	store.SetSize(120, 40)

	a := model.NewNode("a", model.Point{X: 10, Y: 5}, "A")
	a.WithSize(20, 5)
	b := model.NewNode("b", model.Point{X: 60, Y: 5}, "B")
	b.WithSize(20, 5)

	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}
	return store
}

// screen converts a flow-space point to the screen point that would hit it.
func screen(store *Store, flow model.Point) model.Point {
	return store.Viewport().Project(flow)
}

func down(store *Store, at model.Point) {
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: at.X, Y: at.Y, Button: model.MouseLeft})
}

func move(store *Store, at model.Point) {
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: at.X, Y: at.Y})
}

func up(store *Store, at model.Point) {
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: at.X, Y: at.Y, Button: model.MouseLeft})
}

func TestPointerDownOnANodeSelectsIt(t *testing.T) {
	store := testStore(t)

	down(store, screen(store, model.Point{X: 15, Y: 6}))
	up(store, screen(store, model.Point{X: 15, Y: 6}))

	if !store.Selection().HasNode("a") {
		t.Errorf("node a should be selected, got %+v", store.Selection())
	}
}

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

func TestDraggingThePanePansTheViewport(t *testing.T) {
	store := testStore(t)

	before := store.Viewport()
	down(store, model.Point{X: 100, Y: 30})
	move(store, model.Point{X: 110, Y: 25})
	up(store, model.Point{X: 110, Y: 25})

	after := store.Viewport()
	if after.X != before.X+10 || after.Y != before.Y-5 {
		t.Errorf("viewport moved to %v, want {%v %v}", after, before.X+10, before.Y-5)
	}
}

func TestShiftDraggingThePaneSelects(t *testing.T) {
	store := testStore(t)

	// Drag across node a with the selection modifier held.
	from := screen(store, model.Point{X: 5, Y: 2})
	to := screen(store, model.Point{X: 35, Y: 12})

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: from.X, Y: from.Y, Button: model.MouseLeft, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: to.X, Y: to.Y, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: to.X, Y: to.Y, Button: model.MouseLeft, Mods: model.ModShift})

	if !store.Selection().HasNode("a") {
		t.Errorf("node a should be selected, got %+v", store.Selection())
	}
}

func TestWheelZoomsTheViewport(t *testing.T) {
	store := testStore(t)

	before := store.GetZoom()
	store.HandlePointer(model.PointerEvent{Kind: model.PointerWheel, X: 60, Y: 20, Count: 1})

	if store.GetZoom() <= before {
		t.Errorf("zoom is %v, want more than %v", store.GetZoom(), before)
	}
}

func TestDoubleClickZoomsIn(t *testing.T) {
	store := testStore(t)

	before := store.GetZoom()
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDoubleClick, X: 110, Y: 35, Count: 2})

	if store.GetZoom() <= before {
		t.Errorf("zoom is %v, want more than %v", store.GetZoom(), before)
	}
}

func TestConnectingTwoNodesCreatesAnEdge(t *testing.T) {
	store := testStore(t)

	// Node a's source handle is on its right edge; node b's target handle
	// is on its left edge.
	from := screen(store, model.Point{X: 30, Y: 7})
	to := screen(store, model.Point{X: 60, Y: 7})

	down(store, from)
	move(store, to)
	up(store, to)

	edges := store.Edges()
	if len(edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(edges))
	}
	if edges[0].Source != "a" || edges[0].Target != "b" {
		t.Errorf("unexpected edge: %+v", edges[0])
	}
}

func TestConnectingToAnInvalidTargetCreatesNoEdge(t *testing.T) {
	store := testStore(t)

	// Strict mode: a source handle cannot connect to another source handle.
	from := screen(store, model.Point{X: 30, Y: 7})
	to := screen(store, model.Point{X: 80, Y: 7}) // node b's source handle

	down(store, from)
	move(store, to)
	up(store, to)

	if len(store.Edges()) != 0 {
		t.Errorf("expected no edges, got %d", len(store.Edges()))
	}
}

func TestDeletingRemovesTheSelection(t *testing.T) {
	store := testStore(t)

	store.SetSelection([]string{"a"}, nil)
	store.HandleKey(model.KeyEvent{Key: "delete"})

	if _, ok := store.Node("a"); ok {
		t.Error("node a should have been deleted")
	}
}

func TestArrowKeysNudgeTheSelection(t *testing.T) {
	store := testStore(t)

	store.SetSelection([]string{"a"}, nil)
	store.HandleKey(model.KeyEvent{Key: "right"})

	node, _ := store.Node("a")
	if node.Position.X != 11 {
		t.Errorf("node a is at x %v, want 11", node.Position.X)
	}
}

func TestShiftArrowNudgesFurther(t *testing.T) {
	store := testStore(t)

	store.SetSelection([]string{"a"}, nil)
	store.HandleKey(model.KeyEvent{Key: "right", Mods: model.ModShift})

	node, _ := store.Node("a")
	if node.Position.X != 15 {
		t.Errorf("node a is at x %v, want 15", node.Position.X)
	}
}

func TestTabCyclesTheFocus(t *testing.T) {
	store := testStore(t)

	store.HandleKey(model.KeyEvent{Key: "tab"})
	if store.FocusedID() != "a" {
		t.Errorf("focused %q, want %q", store.FocusedID(), "a")
	}

	store.HandleKey(model.KeyEvent{Key: "tab"})
	if store.FocusedID() != "b" {
		t.Errorf("focused %q, want %q", store.FocusedID(), "b")
	}
}

func TestUnboundKeysAreNotConsumed(t *testing.T) {
	store := testStore(t)

	if store.HandleKey(model.KeyEvent{Key: "ctrl+shift+p"}) {
		t.Error("an unbound key should not be consumed")
	}
}

func TestSelectAllSelectsEverything(t *testing.T) {
	store := testStore(t)

	store.HandleKey(model.KeyEvent{Key: "ctrl+a"})

	sel := store.Selection()
	if len(sel.Nodes) != 2 {
		t.Errorf("expected 2 selected nodes, got %d", len(sel.Nodes))
	}
}

func TestEdgeClickSelectsTheEdge(t *testing.T) {
	store := testStore(t)

	_ = store.AddEdge(model.NewEdge("e", "a", "b"))

	// Click on the edge's midpoint. With the source on the right and the
	// target on the left, the bezier is a straight horizontal line.
	middle := screen(store, model.Point{X: 45, Y: 7.5})
	down(store, middle)
	up(store, middle)

	if !store.Selection().HasEdge("e") {
		t.Errorf("the edge should be selected, got %+v", store.Selection())
	}
}

func TestMouseCanBeDisabled(t *testing.T) {
	store := testStore(t)
	store.opts.Interaction.EnableMouse = false

	start := screen(store, model.Point{X: 15, Y: 6})
	down(store, start)
	move(store, model.Point{X: start.X + 10, Y: start.Y})
	up(store, model.Point{X: start.X + 10, Y: start.Y})

	node, _ := store.Node("a")
	if node.Position.X != 10 {
		t.Errorf("node a moved to x %v even though the mouse is disabled", node.Position.X)
	}
}
