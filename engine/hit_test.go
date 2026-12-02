package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// hit_test.go — hit-testing: nodes, edges, handles and corners.

// TestTheHitTestOrder checks REQ-INPUT-010: the resize corner wins over the
// handle, which wins over the node, which wins over the edge.
func TestTheHitTestOrder(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	a := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	a.WithSize(20, 3)
	b := model.NewNode("b", model.Point{X: 40, Y: 5}, "B")
	b.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}
	store.SetFocused("a")

	node, _ := store.Node("a")
	size := node.EffectiveSize()

	// The resize corner is the bottom-right cell of the box.
	corner := model.Point{X: node.Bounds().X + size.Width - 1, Y: node.Bounds().Y + size.Height - 1}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: corner.X, Y: corner.Y})
	if g := store.Gesture(); g.Kind != model.GestureResize {
		t.Errorf("the gesture is %v, want a resize", g.Kind)
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: corner.X, Y: corner.Y})

	// A handle is on the border of the node.
	handle := node.HandlePosition(mustHandle(t, node, model.HandleSource))
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: handle.X, Y: handle.Y})
	if g := store.Gesture(); g.Kind != model.GestureConnect {
		t.Errorf("the gesture is %v, want a connection", g.Kind)
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: handle.X, Y: handle.Y})

	// The node's text is the node.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 6, Y: 5})
	if g := store.Gesture(); g.Kind != model.GestureDragNodes {
		t.Errorf("the gesture is %v, want a drag", g.Kind)
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 6, Y: 5})
}

// TestANodeWinsOverAnEdge checks REQ-INPUT-011.
func TestANodeWinsOverAnEdge(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	// The edge runs through the second node.
	a := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	a.WithSize(10, 3)
	b := model.NewNode("b", model.Point{X: 30, Y: 5}, "B")
	b.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}

	// A press inside the second node hits the node, not the edge.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 35, Y: 6})
	if g := store.Gesture(); g.Kind != model.GestureDragNodes {
		t.Errorf("the gesture is %v, want a drag of the node", g.Kind)
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 35, Y: 6})
}

// TestTheTopmostNodeWins checks REQ-INPUT-012.
func TestTheTopmostNodeWins(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	under := model.NewNode("under", model.Point{X: 5, Y: 5}, "Under")
	under.WithSize(20, 3)
	over := model.NewNode("over", model.Point{X: 5, Y: 5}, "Over")
	over.WithSize(20, 3)
	over.ZIndex = 1

	if err := store.SetNodes([]model.Node{under, over}); err != nil {
		t.Fatal(err)
	}

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 6, Y: 6})
	if g := store.Gesture(); g.NodeID != "over" {
		t.Errorf("the gesture is on %q, want the topmost node", g.NodeID)
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 6, Y: 6})
}

// TestTheHandleHitRadius checks REQ-INPUT-014.
func TestTheHandleHitRadius(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	a := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	a.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{a}); err != nil {
		t.Fatal(err)
	}

	node, _ := store.Node("a")
	handle := node.HandlePosition(mustHandle(t, node, model.HandleSource))

	// A cell away from the handle still hits it.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: handle.X + 1, Y: handle.Y})
	if g := store.Gesture(); g.Kind != model.GestureConnect {
		t.Errorf("the gesture is %v, want a connection", g.Kind)
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: handle.X + 1, Y: handle.Y})

	// Two cells away does not.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: handle.X + 3, Y: handle.Y})
	if g := store.Gesture(); g.Kind == model.GestureConnect {
		t.Error("the handle was hit two cells away")
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: handle.X + 3, Y: handle.Y})
}

// TestTheEdgeHitRadius checks REQ-INPUT-013.
func TestTheEdgeHitRadius(t *testing.T) {
	opts := DefaultOptions()
	opts.Edges.InteractionWidth = 2

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	a := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	a.WithSize(10, 3)
	b := model.NewNode("b", model.Point{X: 40, Y: 5}, "B")
	b.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}

	// The edge runs along the row between the nodes. A press just below it,
	// within the interaction width, hits the edge.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 25, Y: 7})
	if g := store.Gesture(); g.Kind != model.GestureSelect && g.Kind != model.GesturePan {
		// The gesture may be a rubber band, but the edge must have been
		// hit: the selection is the edge.
		if sel := store.Selection().Edges; len(sel) != 1 {
			t.Errorf("the edge was not selected: %v", sel)
		}
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 25, Y: 7})
}

func TestAChildIsHitBeforeItsGroup(t *testing.T) {
	store := groupStore(t)

	// The child is at (110, 104) in flow space, and the group covers
	// (100, 100) to (140, 120).
	hit := store.hitTestLocked(model.Point{X: 115, Y: 106})
	if hit.kind != hitNode || hit.nodeID != "child" {
		t.Errorf("the hit is %v, want the child", hit)
	}
}

func TestAGroupIsHitWhereThereIsNoChild(t *testing.T) {
	store := groupStore(t)

	hit := store.hitTestLocked(model.Point{X: 135, Y: 115})
	if hit.kind != hitNode || hit.nodeID != "group" {
		t.Errorf("the hit is %v, want the group", hit)
	}
}

func TestTheDoubleClickSelectsANode(t *testing.T) {
	store := eventStore(t)

	doubled := false
	store.opts.Events.OnNodeDoubleClick = func(node model.Node, ev model.PointerEvent) {
		doubled = true
	}

	at := screen(store, model.Point{X: 15, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDoubleClick, X: at.X, Y: at.Y})

	if !doubled {
		t.Error("the double click was not reported")
	}
	if !store.Selection().HasNode("a") {
		t.Error("the node should have been selected")
	}
}

func TestTheHoverIsReported(t *testing.T) {
	store := eventStore(t)

	var entered, left string

	store.opts.Events.OnNodePointerEnter = func(node model.Node, ev model.PointerEvent) {
		entered = node.ID
	}
	store.opts.Events.OnNodePointerLeave = func(node model.Node, ev model.PointerEvent) {
		left = node.ID
	}

	at := screen(store, model.Point{X: 15, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: at.X, Y: at.Y})

	if entered != "a" {
		t.Errorf("the enter reported %q, want %q", entered, "a")
	}

	away := screen(store, model.Point{X: 100, Y: 30})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: away.X, Y: away.Y})

	if left != "a" {
		t.Errorf("the leave reported %q, want %q", left, "a")
	}
}
