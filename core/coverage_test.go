package core

import (
	"testing"
)

// The tests in this file cover the small pieces of the public surface that
// the gesture tests do not reach: the string methods, the geometry helpers
// and the accessors.

// TestTheEnumStrings checks the names the enums report.
func TestTheEnumStrings(t *testing.T) {
	cases := []struct {
		got  string
		want string
	}{
		{PositionTop.String(), "top"},
		{PositionRight.String(), "right"},
		{PositionBottom.String(), "bottom"},
		{PositionLeft.String(), "left"},
		{HandleSource.String(), "source"},
		{HandleTarget.String(), "target"},
		{HandleModeAuto.String(), "auto"},
		{MarkerNone.String(), "none"},
		{MarkerArrow.String(), "arrow"},
		{SelectionFull.String(), "full"},
		{SelectionPartial.String(), "partial"},
		{ConnectionStrict.String(), "strict"},
		{ConnectionLoose.String(), "loose"},
		{ZIndexBasic.String(), "basic"},
		{ZIndexAuto.String(), "auto"},
		{ZIndexManual.String(), "manual"},
		{PanScrollFree.String(), "free"},
		{PanScrollVertical.String(), "vertical"},
		{PanScrollHorizontal.String(), "horizontal"},
		{GestureNone.String(), "none"},
		{GestureDragNodes.String(), "drag-nodes"},
		{GesturePan.String(), "pan"},
		{GestureSelect.String(), "select"},
		{GestureConnect.String(), "connect"},
		{GestureReconnect.String(), "reconnect"},
		{GestureResize.String(), "resize"},
		{ChangeAdd.String(), "add"},
		{ChangeRemove.String(), "remove"},
		{ChangeReplace.String(), "replace"},
		{ChangeUpdate.String(), "update"},
		{ChangePosition.String(), "position"},
		{ChangeDimensions.String(), "dimensions"},
		{ChangeSelect.String(), "select"},
		{ChangeData.String(), "data"},
	}

	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("the name is %q, want %q", c.got, c.want)
		}
	}
}

// TestThePositionHelpers checks the sides and their opposites.
func TestThePositionHelpers(t *testing.T) {
	if PositionTop.Opposite() != PositionBottom {
		t.Error("the opposite of the top is the bottom")
	}
	if PositionLeft.Opposite() != PositionRight {
		t.Error("the opposite of the left is the right")
	}
	if !PositionLeft.IsHorizontal() || !PositionRight.IsHorizontal() {
		t.Error("the left and the right are horizontal")
	}
	if PositionTop.IsHorizontal() || PositionBottom.IsHorizontal() {
		t.Error("the top and the bottom are not horizontal")
	}
}

// TestTheGeometryHelpers checks the rectangle helpers.
func TestTheGeometryHelpers(t *testing.T) {
	r := Rect{X: 10, Y: 20, Width: 30, Height: 40}

	grown := r.Grow(2)
	if grown != (Rect{X: 8, Y: 18, Width: 34, Height: 44}) {
		t.Errorf("the grown rectangle is %v", grown)
	}

	inset := r.Inset(5)
	if inset != (Rect{X: 15, Y: 25, Width: 20, Height: 30}) {
		t.Errorf("the inset rectangle is %v", inset)
	}

	if r.Center() != (Point{X: 25, Y: 40}) {
		t.Errorf("the centre is %v", r.Center())
	}

	if (Rect{}).Union(Rect{X: 1, Y: 1, Width: 2, Height: 2}) != (Rect{X: 1, Y: 1, Width: 2, Height: 2}) {
		t.Error("the union of an empty rectangle and a box is the box")
	}
}

// TestTheViewportHelpers checks the viewport's own helpers.
func TestTheViewportHelpers(t *testing.T) {
	v := Viewport{X: 10, Y: 20, Zoom: 2}

	if v.WithZoom(3).Zoom != 3 {
		t.Error("the zoom was not set")
	}
	if v.WithTranslation(1, 2).X != 1 || v.WithTranslation(1, 2).Y != 2 {
		t.Error("the translation was not set")
	}
	if !v.Equal(Viewport{X: 10, Y: 20, Zoom: 2}) {
		t.Error("the viewports are equal")
	}
	if v.Equal(Viewport{X: 10, Y: 20, Zoom: 3}) {
		t.Error("the viewports are not equal")
	}
}

// TestTheExtentHelpers checks the extent.
func TestTheExtentHelpers(t *testing.T) {
	e := Extent{MinX: 0, MinY: 0, MaxX: 10, MaxY: 10}

	if !e.Contains(Point{X: 5, Y: 5}) {
		t.Error("the point is inside the extent")
	}
	if e.Contains(Point{X: 50, Y: 5}) {
		t.Error("the point is outside the extent")
	}

	unbounded := Unbounded()
	if !unbounded.Contains(Point{X: 1e9, Y: 1e9}) {
		t.Error("an unbounded extent contains everything")
	}
}

// TestTheStoreAccessors checks the store's read-only accessors.
func TestTheStoreAccessors(t *testing.T) {
	store := eventStore(t)

	if w, h := store.Size(); w != 120 || h != 40 {
		t.Errorf("the size is %dx%d, want 120x40", w, h)
	}

	if store.Gesture().Active() {
		t.Error("no gesture should be in progress")
	}

	if store.ConnectionState().InProgress {
		t.Error("no connection should be in progress")
	}

	if !store.NodesInitialized() {
		t.Error("the nodes declare their sizes, so they are resolved")
	}

	if len(store.Incomers("b")) != 1 {
		t.Errorf("the incoming edges are %d, want 1", len(store.Incomers("b")))
	}
	if len(store.Outgoers("a")) != 1 {
		t.Errorf("the outgoing edges are %d, want 1", len(store.Outgoers("a")))
	}
	if len(store.ConnectedEdges("a")) != 1 {
		t.Errorf("the connected edges are %d, want 1", len(store.ConnectedEdges("a")))
	}
}

// TestTheStoreMutators covers the rest of the store's surface.
func TestTheStoreMutators(t *testing.T) {
	store := eventStore(t)

	if err := store.UpdateEdge("a-b", func(e *Edge) {
		e.Label = "renamed"
	}); err != nil {
		t.Fatalf("UpdateEdge: %v", err)
	}
	edge, _ := store.Edge("a-b")
	if edge.Label != "renamed" {
		t.Errorf("the edge's label is %q", edge.Label)
	}

	if err := store.RemoveEdge("a-b"); err != nil {
		t.Fatalf("RemoveEdge: %v", err)
	}
	if _, ok := store.Edge("a-b"); ok {
		t.Error("the edge should be gone")
	}

	if err := store.RemoveNodes([]string{"a"}); err != nil {
		t.Fatalf("RemoveNodes: %v", err)
	}
	if _, ok := store.Node("a"); ok {
		t.Error("the node should be gone")
	}

	store.SetSelection([]string{"b"}, nil)
	store.ClearSelection()
	if !store.Selection().Empty() {
		t.Error("the selection should be empty")
	}

	store.ZoomTo(2, ZoomOptions{})
	if store.Viewport().Zoom != 2 {
		t.Errorf("the zoom is %v, want 2", store.Viewport().Zoom)
	}

	if err := store.FitBounds(Rect{X: 0, Y: 0, Width: 100, Height: 50}, FitBoundsOptions{}); err != nil {
		t.Fatalf("FitBounds: %v", err)
	}
}

// TestTheOnInitListener checks the store's own init listener.
func TestTheOnInitListener(t *testing.T) {
	store := eventStore(t)

	fired := 0
	unsubscribe := store.OnInit(func() { fired++ })

	store.NotifyInit()
	if fired != 1 {
		t.Errorf("the listener fired %d times, want 1", fired)
	}

	unsubscribe()
	store.NotifyInit()
	if fired != 1 {
		t.Errorf("the listener fired %d times after unsubscribing, want 1", fired)
	}
}

// TestTheSubflowAccessors checks the store's subflow accessors.
func TestTheSubflowAccessors(t *testing.T) {
	store := groupStore(t)

	if children := store.Children("group"); len(children) != 1 || children[0] != "child" {
		t.Errorf("the children are %v, want the child", children)
	}
	if descendants := store.Descendants("group"); len(descendants) != 1 {
		t.Errorf("the descendants are %v, want the child", descendants)
	}
	if got := store.AbsolutePosition("nope"); got != (Point{}) {
		t.Errorf("the position of a node that does not exist is %v", got)
	}
	if got := store.AbsolutePosition("child"); got != (Point{X: 110, Y: 104}) {
		t.Errorf("the position is %v, want {110 104}", got)
	}
}

// TestTheParentCycleError checks the error's message.
func TestTheParentCycleError(t *testing.T) {
	err := &ParentCycleError{NodeID: "a", ParentID: "b"}
	if err.Error() == "" {
		t.Error("the error has no message")
	}
}

// TestTheKeyEventHelpers checks the key event.
func TestTheKeyEventHelpers(t *testing.T) {
	if (KeyEvent{Key: "a"}).IsDown() != true {
		t.Error("a key press is down")
	}
	if (KeyEvent{Key: "a", Released: true}).IsDown() != false {
		t.Error("a key release is not down")
	}
}

// TestTheConnectionStateHelpers checks the connection state.
func TestTheConnectionStateHelpers(t *testing.T) {
	if !(ConnectionState{}).Empty() {
		t.Error("an empty connection state is empty")
	}
	if (ConnectionState{InProgress: true}).Empty() {
		t.Error("a connection in progress is not empty")
	}
}

// TestTheLayoutSeam checks the layout interface.
func TestTheLayoutSeam(t *testing.T) {
	store := eventStore(t)

	layout := LayoutFunc(func(nodes []Node, edges []Edge) ([]Node, error) {
		for i := range nodes {
			nodes[i].Position = Point{X: float64(i * 10), Y: 0}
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

// TestTheWheelPansAndZooms checks the wheel.
func TestTheWheelPansAndZooms(t *testing.T) {
	store := eventStore(t)

	before := store.Viewport().Zoom
	store.HandlePointer(PointerEvent{Kind: PointerWheel, X: 10, Y: 10, Count: 1})
	if store.Viewport().Zoom <= before {
		t.Error("the wheel should zoom")
	}

	opts := store.Options()
	opts.Interaction.ZoomOnScroll = false
	opts.Interaction.PanOnScroll = true
	store.opts = opts

	x := store.Viewport().X
	store.HandlePointer(PointerEvent{Kind: PointerWheel, X: 10, Y: 10, Count: 1})
	if store.Viewport().X == x {
		t.Error("the wheel should pan")
	}
}

// TestTheToggleSelectWorksOnEdges checks that an edge can be toggled.
func TestTheToggleSelectWorksOnEdges(t *testing.T) {
	store := eventStore(t)
	store.SetFocused("a-b")

	store.HandleKey(KeyEvent{Key: "ctrl+enter"})
	if !store.Selection().HasEdge("a-b") {
		t.Error("the edge should be selected")
	}

	store.HandleKey(KeyEvent{Key: "ctrl+enter"})
	if store.Selection().HasEdge("a-b") {
		t.Error("the edge should be deselected")
	}
}

// TestTheFocusCyclesBackwards checks the backwards focus.
func TestTheFocusCyclesBackwards(t *testing.T) {
	store := eventStore(t)

	store.HandleKey(KeyEvent{Key: "tab"})
	first := store.FocusedID()

	store.HandleKey(KeyEvent{Key: "shift+tab"})
	if store.FocusedID() == first {
		t.Error("the focus did not move backwards")
	}
}

// TestTheBeforeDeleteCanFilter checks the filtering of a deletion.
func TestTheBeforeDeleteCanFilter(t *testing.T) {
	store := eventStore(t)
	store.SetSelection([]string{"a", "b"}, nil)

	store.opts.Events.OnBeforeDelete = func(nodes []Node, edges []Edge) (bool, []Node, []Edge) {
		return true, nodes[:1], edges
	}

	store.HandleKey(KeyEvent{Key: "delete"})

	if _, ok := store.Node("a"); ok {
		t.Error("the first node should have been deleted")
	}
	if _, ok := store.Node("b"); !ok {
		t.Error("the second node should have been kept")
	}
}

// TestTheBeforeDeleteCanVeto checks the vetoing of a deletion.
func TestTheBeforeDeleteCanVeto(t *testing.T) {
	store := eventStore(t)
	store.SetSelection([]string{"a"}, nil)

	store.opts.Events.OnBeforeDelete = func(nodes []Node, edges []Edge) (bool, []Node, []Edge) {
		return false, nil, nil
	}

	store.HandleKey(KeyEvent{Key: "delete"})

	if _, ok := store.Node("a"); !ok {
		t.Error("the node should have been kept")
	}
}
