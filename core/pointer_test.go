package core

import (
	"testing"
)

// The tests in this file cover the pointer gestures that the keyboard tests
// do not reach: the reconnect, the resize, the hover and the double click.

func TestThePointerReconnectsAnEdge(t *testing.T) {
	store := eventStore(t)

	// A third node to reconnect the edge to.
	c := NewNode("c", Point{X: 60, Y: 25}, "C")
	c.WithSize(20, 5)
	if err := store.AddNode(c); err != nil {
		t.Fatalf("AddNode: %v", err)
	}

	// The edge's target anchor sits just outside the target node.
	target, _ := store.Node("b")
	anchor := reconnectAnchor(target, nil, HandleTarget)

	// Move onto the anchor, so that the edge is hovered and the anchor
	// becomes live, and then press it.
	store.HandlePointer(PointerEvent{Kind: PointerMove, X: anchor.X, Y: anchor.Y})
	store.HandlePointer(PointerEvent{Kind: PointerDown, X: anchor.X, Y: anchor.Y})

	// Drag it to the third node's target handle.
	destination, _ := store.Node("c")
	handle := destination.HandlePosition(Handle{Type: HandleTarget, Side: PositionLeft, Offset: 0.5})

	store.HandlePointer(PointerEvent{Kind: PointerMove, X: handle.X, Y: handle.Y})
	store.HandlePointer(PointerEvent{Kind: PointerUp, X: handle.X, Y: handle.Y})

	edge, _ := store.Edge("a-b")
	if edge.Target != "c" {
		t.Errorf("the edge's target is %q, want %q", edge.Target, "c")
	}
}

func TestTheResizeChangesTheSize(t *testing.T) {
	store := eventStore(t)
	store.SetFocused("a")

	// The focused node's bottom-right corner, which is the last cell of
	// the box — the cell the renderer draws the handle on.
	node, _ := store.Node("a")
	size := node.EffectiveSize()
	corner := Point{X: node.Bounds().X + size.Width - 1, Y: node.Bounds().Y + size.Height - 1}

	store.HandlePointer(PointerEvent{Kind: PointerDown, X: corner.X, Y: corner.Y})
	store.HandlePointer(PointerEvent{Kind: PointerMove, X: corner.X + 4, Y: corner.Y + 2})
	store.HandlePointer(PointerEvent{Kind: PointerUp, X: corner.X + 4, Y: corner.Y + 2})

	after, _ := store.Node("a")
	if after.EffectiveSize().Width <= size.Width {
		t.Errorf("the node is %v wide, want it wider than %v", after.EffectiveSize().Width, size.Width)
	}
	if after.EffectiveSize().Height <= size.Height {
		t.Errorf("the node is %v tall, want it taller than %v", after.EffectiveSize().Height, size.Height)
	}
}

func TestTheResizeIsWholeCells(t *testing.T) {
	store := eventStore(t)
	store.SetFocused("a")

	node, _ := store.Node("a")
	size := node.EffectiveSize()
	corner := Point{X: node.Bounds().X + size.Width, Y: node.Bounds().Y + size.Height}

	store.HandlePointer(PointerEvent{Kind: PointerDown, X: corner.X, Y: corner.Y})
	store.HandlePointer(PointerEvent{Kind: PointerMove, X: corner.X + 3.5, Y: corner.Y + 1.5})

	after, _ := store.Node("a")
	width := after.EffectiveSize().Width
	if width != float64(int(width)) {
		t.Errorf("the width is %v, want a whole number of cells", width)
	}
}

func TestTheDoubleClickSelectsANode(t *testing.T) {
	store := eventStore(t)

	doubled := false
	store.opts.Events.OnNodeDoubleClick = func(node Node, ev PointerEvent) {
		doubled = true
	}

	at := screen(store, Point{X: 15, Y: 6})
	store.HandlePointer(PointerEvent{Kind: PointerDoubleClick, X: at.X, Y: at.Y})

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

	store.opts.Events.OnNodePointerEnter = func(node Node, ev PointerEvent) {
		entered = node.ID
	}
	store.opts.Events.OnNodePointerLeave = func(node Node, ev PointerEvent) {
		left = node.ID
	}

	at := screen(store, Point{X: 15, Y: 6})
	store.HandlePointer(PointerEvent{Kind: PointerMove, X: at.X, Y: at.Y})

	if entered != "a" {
		t.Errorf("the enter reported %q, want %q", entered, "a")
	}

	away := screen(store, Point{X: 100, Y: 30})
	store.HandlePointer(PointerEvent{Kind: PointerMove, X: away.X, Y: away.Y})

	if left != "a" {
		t.Errorf("the leave reported %q, want %q", left, "a")
	}
}

func TestTheChromeFocusIsSet(t *testing.T) {
	store := eventStore(t)

	store.SetChromeFocus(ControlZoomIn.ID())
	if store.ChromeFocus() != ControlZoomIn.ID() {
		t.Errorf("the chrome focus is %q", store.ChromeFocus())
	}

	// The element focus gives way to the chrome.
	store.SetFocused("a")
	store.SetChromeFocus(ControlZoomIn.ID())
	if store.FocusedID() != "" {
		t.Error("the element focus should have been given up")
	}

	// An unknown id is ignored.
	store.SetChromeFocus("nope")
	if store.ChromeFocus() != ControlZoomIn.ID() {
		t.Errorf("the chrome focus is %q, want it unchanged", store.ChromeFocus())
	}
}

func TestTheHeldKeysAreTracked(t *testing.T) {
	store := eventStore(t)

	store.SetKeyHeld("space", true)
	if !store.KeyHeld("space") {
		t.Error("the key should be held")
	}

	store.SetKeyHeld("space", false)
	if store.KeyHeld("space") {
		t.Error("the key should not be held")
	}
}

func TestTheHeldPanKeyPans(t *testing.T) {
	store := eventStore(t)

	store.SetKeyHeld("space", true)

	// A press on a node pans instead of dragging.
	node, _ := store.Node("a")
	at := screen(store, Point{X: node.Bounds().X + 2, Y: node.Bounds().Y + 1})
	before := store.Viewport().X

	store.HandlePointer(PointerEvent{Kind: PointerDown, X: at.X, Y: at.Y})
	store.HandlePointer(PointerEvent{Kind: PointerMove, X: at.X + 5, Y: at.Y})

	if store.Viewport().X == before {
		t.Error("the viewport should have panned")
	}
}

func TestTheKeyReleaseIsRecorded(t *testing.T) {
	store := eventStore(t)

	store.HandleKey(KeyEvent{Key: "space"})
	if !store.KeyHeld("space") {
		t.Error("the key should be held after the press")
	}

	store.HandleKey(KeyEvent{Key: "space", Released: true})
	if store.KeyHeld("space") {
		t.Error("the key should not be held after the release")
	}
}

func TestTheBuiltInTypesAreRecognised(t *testing.T) {
	for _, nodeType := range []string{"", NodeTypeDefault, NodeTypeInput, NodeTypeOutput, GroupType} {
		if !IsBuiltInNodeType(nodeType) {
			t.Errorf("%q should be a built-in node type", nodeType)
		}
	}
	if IsBuiltInNodeType("service") {
		t.Error("service is not a built-in node type")
	}

	for _, edgeType := range []string{"", EdgeTypeDefault, EdgeTypeBezier, EdgeTypeStraight, EdgeTypeStep, EdgeTypeSmoothStep} {
		if !IsBuiltInEdgeType(edgeType) {
			t.Errorf("%q should be a built-in edge type", edgeType)
		}
	}
	if IsBuiltInEdgeType("custom") {
		t.Error("custom is not a built-in edge type")
	}
}

func TestTheBuildersSetTheFields(t *testing.T) {
	node := NewNode("a", Point{}, "A")
	node.WithHandle(NewHandle("in", HandleTarget, PositionLeft))
	if len(node.Handles) != 1 {
		t.Error("the handle was not added")
	}

	edge := NewEdge("e", "a", "b")
	edge.WithMarkerStart(Marker{Type: MarkerArrow})
	if edge.MarkerStart == nil {
		t.Error("the marker was not added")
	}
	edge.WithAnimated(true)
	if !edge.Animated {
		t.Error("the edge should be animated")
	}
	if edge.IsEdgeDeletable(true) != true {
		t.Error("the edge should be deletable")
	}
}

func TestTheNodeAnchorIsItsPosition(t *testing.T) {
	node := NewNode("a", Point{X: 10, Y: 20}, "A")
	if node.Anchor() != (Point{X: 10, Y: 20}) {
		t.Errorf("the anchor is %v", node.Anchor())
	}
}

func TestTheSnapshotCarriesTheState(t *testing.T) {
	store := eventStore(t)
	store.SetFocused("a")
	store.SetSelection([]string{"a"}, nil)

	snapshot := store.Snapshot()

	if _, ok := snapshot.Node("a"); !ok {
		t.Error("the snapshot should have the node")
	}
	if _, ok := snapshot.Edge("a-b"); !ok {
		t.Error("the snapshot should have the edge")
	}
	if !snapshot.Selection().HasNode("a") {
		t.Error("the snapshot should have the selection")
	}
	if snapshot.FocusedID() != "a" {
		t.Error("the snapshot should have the focus")
	}
	store.SetChromeFocus(ControlZoomIn.ID())
	snapshot = store.Snapshot()
	if snapshot.ChromeFocus() != ControlZoomIn.ID() {
		t.Error("the snapshot should have the chrome focus")
	}
	if !snapshot.Interactive() {
		t.Error("the snapshot should be interactive")
	}
	if w, h := snapshot.Size(); w != 120 || h != 40 {
		t.Errorf("the snapshot's size is %dx%d", w, h)
	}
}

func TestThePointerKindsAreNamed(t *testing.T) {
	cases := map[PointerKind]string{
		PointerDown:        "down",
		PointerUp:          "up",
		PointerMove:        "move",
		PointerWheel:       "wheel",
		PointerDoubleClick: "doubleclick",
	}

	for kind, want := range cases {
		if kind.String() != want {
			t.Errorf("the name is %q, want %q", kind.String(), want)
		}
	}
}

func TestTheMouseButtonsAreNamed(t *testing.T) {
	if MouseLeft.String() != "left" {
		t.Error("the left button is left")
	}
	if MouseMiddle.String() != "middle" {
		t.Error("the middle button is middle")
	}
	if MouseRight.String() != "right" {
		t.Error("the right button is right")
	}
}

func TestTheDragHandleLimitsTheDrag(t *testing.T) {
	store := eventStore(t)

	node, _ := store.Node("a")
	node.DragHandle = "grip"
	if err := store.UpdateNode("a", func(n *Node) {
		n.DragHandle = "grip"
	}); err != nil {
		t.Fatalf("UpdateNode: %v", err)
	}

	store.opts.Interaction.DragHandleLookup = func(n Node, screen Point) (string, bool) {
		if screen.X < 20 {
			return "grip", true
		}
		return "label", true
	}

	// A press on the handle drags the node.
	at := screen(store, Point{X: 12, Y: 6})
	store.HandlePointer(PointerEvent{Kind: PointerDown, X: at.X, Y: at.Y})
	store.HandlePointer(PointerEvent{Kind: PointerMove, X: at.X + 5, Y: at.Y})

	after, _ := store.Node("a")
	if after.Position.X == 10 {
		t.Error("the node should have been dragged")
	}
}

func TestTheDragHandleBlocksTheRestOfTheNode(t *testing.T) {
	store := eventStore(t)

	if err := store.UpdateNode("a", func(n *Node) {
		n.DragHandle = "grip"
	}); err != nil {
		t.Fatalf("UpdateNode: %v", err)
	}

	store.opts.Interaction.DragHandleLookup = func(n Node, screen Point) (string, bool) {
		return "label", true
	}

	at := screen(store, Point{X: 25, Y: 6})
	store.HandlePointer(PointerEvent{Kind: PointerDown, X: at.X, Y: at.Y})
	store.HandlePointer(PointerEvent{Kind: PointerMove, X: at.X + 5, Y: at.Y})

	after, _ := store.Node("a")
	if after.Position.X != 10 {
		t.Error("the node should not have been dragged")
	}
}

func TestTheValidatorIsAskedAboutAConnection(t *testing.T) {
	store := eventStore(t)

	asked := 0
	store.opts.Events.IsValidConnection = func(conn Connection) bool {
		asked++
		return false
	}

	from := screen(store, Point{X: 30, Y: 7})
	to := screen(store, Point{X: 60, Y: 7})

	store.HandlePointer(PointerEvent{Kind: PointerDown, X: from.X, Y: from.Y})
	store.HandlePointer(PointerEvent{Kind: PointerMove, X: to.X, Y: to.Y})
	store.HandlePointer(PointerEvent{Kind: PointerUp, X: to.X, Y: to.Y})

	if asked == 0 {
		t.Error("the validator was not asked")
	}
	if len(store.Edges()) != 1 {
		t.Errorf("the store has %d edges, want the original one", len(store.Edges()))
	}
}

func TestTheEscapeCancelsTheResize(t *testing.T) {
	store := eventStore(t)
	store.SetFocused("a")

	node, _ := store.Node("a")
	size := node.EffectiveSize()
	corner := Point{X: node.Bounds().X + size.Width, Y: node.Bounds().Y + size.Height}

	store.HandlePointer(PointerEvent{Kind: PointerDown, X: corner.X, Y: corner.Y})
	store.HandlePointer(PointerEvent{Kind: PointerMove, X: corner.X + 4, Y: corner.Y + 2})

	store.HandleKey(KeyEvent{Key: "esc"})

	after, _ := store.Node("a")
	if after.EffectiveSize().Width != size.Width {
		t.Errorf("the node is %v wide, want %v", after.EffectiveSize().Width, size.Width)
	}
}

func TestTheEscapeCancelsThePan(t *testing.T) {
	store := eventStore(t)

	before := store.Viewport()

	at := screen(store, Point{X: 100, Y: 30})
	store.HandlePointer(PointerEvent{Kind: PointerDown, X: at.X, Y: at.Y})
	store.HandlePointer(PointerEvent{Kind: PointerMove, X: at.X + 8, Y: at.Y})

	store.HandleKey(KeyEvent{Key: "esc"})

	if store.Viewport() != before {
		t.Errorf("the viewport is %v, want %v", store.Viewport(), before)
	}
}
