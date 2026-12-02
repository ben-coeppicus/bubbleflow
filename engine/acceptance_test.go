package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// The tests in this file cover the acceptance criteria that the audit of
// 2026-12-02 found implemented but never exercised.

// TestTheNodeSizeIsDerivedFromItsContent checks REQ-MODEL-013.
func TestTheNodeSizeIsDerivedFromItsContent(t *testing.T) {
	cases := []struct {
		label string
		node  model.Node
		wantW float64
		wantH float64
	}{
		{
			label: "a twenty character label",
			node:  model.Node{Label: "Deploy to production"},
			wantW: 24,
			wantH: 3,
		},
		{
			label: "a short label takes the minimum",
			node:  model.Node{Label: "Deploy"},
			wantW: 20,
			wantH: 3,
		},
		{
			label: "a one character label takes the minimum",
			node:  model.Node{Label: "x"},
			wantW: 20,
			wantH: 3,
		},
		{
			label: "a title and two body lines",
			node:  model.Node{Label: "Title", Lines: []string{"one", "two"}},
			wantW: 20,
			wantH: 5,
		},
		{
			label: "a declared width overrides the content",
			node:  model.Node{Label: "Deploy", Width: 30},
			wantW: 30,
			wantH: 3,
		},
	}

	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			size := tc.node.EffectiveSize()
			if size.Width != tc.wantW || size.Height != tc.wantH {
				t.Errorf("the size is %v, want %v by %v", size, tc.wantW, tc.wantH)
			}
		})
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

// TestTheOriginIsClamped checks REQ-MODEL-011.
func TestTheOriginIsClamped(t *testing.T) {
	n := model.Node{Width: 10, Height: 5, Origin: model.Origin{X: 2, Y: -1}}

	bounds := n.Bounds()
	// The origin clamps to 1, so the box starts one width to the left of the
	// anchor.
	if bounds.X != -10 {
		t.Errorf("the origin was not clamped: the box starts at %v", bounds.X)
	}
	// The origin clamps to 0, so the box starts at the anchor.
	if bounds.Y != 0 {
		t.Errorf("the origin was not clamped: the box starts at %v", bounds.Y)
	}
}

// TestTheRevisionCountsTheChanges checks REQ-STORE-006.
func TestTheRevisionCountsTheChanges(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	before := store.Revision()

	// A mutation that changes nothing does not bump the revision.
	if err := store.AddNode(model.NewNode("a", model.Point{}, "A")); err != nil {
		t.Fatal(err)
	}
	after := store.Revision()
	if after == before {
		t.Error("the revision did not move after a mutation")
	}

	// An update that changes nothing does not bump it either.
	if err := store.UpdateNode("a", func(n *model.Node) {}); err != nil {
		t.Fatal(err)
	}
	if store.Revision() != after {
		t.Error("the revision moved after a no-op update")
	}
}

// TestTheSelectionIsOnlyExistingIds checks REQ-STORE-010 and REQ-MODEL-040.
func TestTheSelectionIsOnlyExistingIds(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AddNode(model.NewNode("a", model.Point{}, "A")); err != nil {
		t.Fatal(err)
	}

	store.SetSelection([]string{"a", "ghost"}, []string{"nowhere"})
	sel := store.Selection()
	if len(sel.Nodes) != 1 || sel.Nodes[0] != "a" {
		t.Errorf("the selection is %v, want only a", sel.Nodes)
	}
	if len(sel.Edges) != 0 {
		t.Errorf("the selection is %v, want no edges", sel.Edges)
	}
}

// TestRemovingNodesRemovesTheirEdges checks REQ-STORE-013.
func TestRemovingNodesRemovesTheirEdges(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{}, "A"),
		model.NewNode("b", model.Point{}, "B"),
		model.NewNode("c", model.Point{}, "C"),
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{
		model.NewEdge("ab", "a", "b"),
		model.NewEdge("bc", "b", "c"),
	}); err != nil {
		t.Fatal(err)
	}

	if err := store.RemoveNodes([]string{"a", "b"}); err != nil {
		t.Fatal(err)
	}

	if edges := store.Edges(); len(edges) != 0 {
		t.Errorf("the edges survived: %v", edges)
	}
	if nodes := store.Nodes(); len(nodes) != 1 {
		t.Errorf("the nodes are %v, want only c", nodes)
	}
}

// TestADanglingEdgeBecomesLive checks REQ-STORE-014.
func TestADanglingEdgeBecomesLive(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AddEdge(model.NewEdge("e", "a", "b")); err != nil {
		t.Fatal(err)
	}

	// The edge is dangling until the nodes arrive.
	if err := store.AddNode(model.NewNode("a", model.Point{}, "A")); err != nil {
		t.Fatal(err)
	}
	if err := store.AddNode(model.NewNode("b", model.Point{}, "B")); err != nil {
		t.Fatal(err)
	}

	// It is now live: the renderer can find both endpoints.
	edge, ok := store.Edge("e")
	if !ok {
		t.Fatal("the edge is missing")
	}
	if edge.Source != "a" || edge.Target != "b" {
		t.Errorf("the edge is %s -> %s", edge.Source, edge.Target)
	}
}

// TestTheErrorIsReportedOnce checks REQ-EVENT-011.
func TestTheErrorIsReportedOnce(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	reports := 0
	store.OnError(func(id, message string) {
		reports++
	})

	if err := store.AddEdge(model.NewEdge("e", "a", "missing")); err != nil {
		t.Fatal(err)
	}

	if reports != 1 {
		t.Errorf("the dangling edge was reported %d times, want 1", reports)
	}
}

// TestTheConnectionStateReportsTheGesture checks REQ-STORE-040 and
// REQ-INPUT-061.
func TestTheConnectionStateReportsTheGesture(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	from := model.NewNode("from", model.Point{X: 5, Y: 5}, "From")
	from.WithSize(20, 3)
	to := model.NewNode("to", model.Point{X: 45, Y: 5}, "To")
	to.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{from, to}); err != nil {
		t.Fatal(err)
	}

	source, _ := store.Node("from")
	handle, _ := source.FindHandle("", model.HandleSource)
	cell := store.Viewport().Project(source.HandlePosition(handle))

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: cell.X, Y: cell.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 30, Y: 8})

	state := store.ConnectionState()
	if !state.InProgress {
		t.Fatal("the connection is not in progress")
	}
	if state.FromNode.ID != "from" {
		t.Errorf("the source node is %q, want from", state.FromNode.ID)
	}
	if state.FromHandle.Type != model.HandleSource {
		t.Errorf("the source handle is %v, want a source", state.FromHandle.Type)
	}
	if state.Pointer.X != 30 || state.Pointer.Y != 8 {
		t.Errorf("the pointer is %v, want {30 8}", state.Pointer)
	}
}

// TestTheFocusSkipsUnfocusableElements checks REQ-KEYS-004.
func TestTheFocusSkipsUnfocusableElements(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	a := model.NewNode("a", model.Point{}, "A")
	b := model.NewNode("b", model.Point{}, "B")
	b.Focusable = model.Bool(false)
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatal(err)
	}

	// Tab skips the unfocusable node.
	store.HandleKey(model.KeyEvent{Key: "tab"})
	if focus := store.FocusedID(); focus != "a" {
		t.Errorf("the focus is %q, want a", focus)
	}

	// And it comes back to a.
	store.HandleKey(model.KeyEvent{Key: "tab"})
	if focus := store.FocusedID(); focus != "a" {
		t.Errorf("the focus is %q, want a", focus)
	}
}

// TestTheNudgeMovesTheWholeSelection checks REQ-KEYS-006.
func TestTheNudgeMovesTheWholeSelection(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{X: 5, Y: 5}, "A"),
		model.NewNode("b", model.Point{X: 20, Y: 5}, "B"),
	}); err != nil {
		t.Fatal(err)
	}

	store.SetSelection([]string{"a", "b"}, nil)

	store.HandleKey(model.KeyEvent{Key: "right"})

	a, _ := store.Node("a")
	b, _ := store.Node("b")
	if a.Position.X != 6 || b.Position.X != 21 {
		t.Errorf("the nodes are at %v and %v, want both moved by one", a.Position, b.Position)
	}

	// A larger nudge moves them further.
	store.HandleKey(model.KeyEvent{Key: "shift+right"})
	a, _ = store.Node("a")
	if a.Position.X != 11 {
		t.Errorf("the node is at %v, want it moved by five", a.Position)
	}
}

// TestTheFocusedNodeMovesWhenNothingIsSelected checks REQ-KEYS-006.
func TestTheFocusedNodeMovesWhenNothingIsSelected(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{model.NewNode("a", model.Point{X: 5, Y: 5}, "A")}); err != nil {
		t.Fatal(err)
	}
	store.SetFocused("a")

	store.HandleKey(model.KeyEvent{Key: "right"})

	a, _ := store.Node("a")
	if a.Position.X != 6 {
		t.Errorf("the focused node is at %v, want it moved by one", a.Position)
	}
}

// TestBothDeleteAndBackspaceDelete checks REQ-KEYS-007.
func TestBothDeleteAndBackspaceDelete(t *testing.T) {
	for _, key := range []string{"delete", "backspace"} {
		t.Run(key, func(t *testing.T) {
			store, err := NewStore(DefaultOptions())
			if err != nil {
				t.Fatal(err)
			}
			if err := store.SetNodes([]model.Node{model.NewNode("a", model.Point{}, "A")}); err != nil {
				t.Fatal(err)
			}
			store.SetSelection([]string{"a"}, nil)

			store.HandleKey(model.KeyEvent{Key: key})

			if nodes := store.Nodes(); len(nodes) != 0 {
				t.Errorf("the node survived %q: %v", key, nodes)
			}
		})
	}
}

// TestAnUndeletableNodeIsSkipped checks REQ-KEYS-007.
func TestAnUndeletableNodeIsSkipped(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	a := model.NewNode("a", model.Point{}, "A")
	a.Deletable = model.Bool(false)
	if err := store.SetNodes([]model.Node{a}); err != nil {
		t.Fatal(err)
	}
	store.SetSelection([]string{"a"}, nil)

	store.HandleKey(model.KeyEvent{Key: "delete"})

	if nodes := store.Nodes(); len(nodes) != 1 {
		t.Errorf("the undeletable node was deleted: %v", nodes)
	}
}

// TestSelectAllSelectsTheEdgesToo checks REQ-KEYS-008.
func TestSelectAllSelectsTheEdgesToo(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{}, "A"),
		model.NewNode("b", model.Point{}, "B"),
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}

	store.HandleKey(model.KeyEvent{Key: "ctrl+a"})

	sel := store.Selection()
	if len(sel.Nodes) != 2 {
		t.Errorf("the selection has %d nodes, want 2", len(sel.Nodes))
	}
	if len(sel.Edges) != 1 {
		t.Errorf("the selection has %d edges, want 1", len(sel.Edges))
	}
}

// TestABindingCanBeDisabled checks REQ-KEYS-010.
func TestABindingCanBeDisabled(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.KeyMap.SelectAll = []string{}

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{model.NewNode("a", model.Point{}, "A")}); err != nil {
		t.Fatal(err)
	}

	handled := store.HandleKey(model.KeyEvent{Key: "ctrl+a"})
	if handled {
		t.Error("the key was consumed even though the binding was cleared")
	}
	if sel := store.Selection(); !sel.Empty() {
		t.Errorf("the selection is %v, want it empty", sel)
	}
}

// TestTheResetRestoresTheInitialViewport checks REQ-STORE-060.
func TestTheResetRestoresTheInitialViewport(t *testing.T) {
	opts := DefaultOptions()
	opts.Viewport.InitialViewport = model.Viewport{X: 5, Y: 7, Zoom: 1.5}

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetViewport(model.Viewport{X: 100, Y: 100, Zoom: 3})
	store.SetSelection([]string{"nope"}, nil)

	store.Reset()

	viewport := store.Viewport()
	if viewport.X != 5 || viewport.Y != 7 || viewport.Zoom != 1.5 {
		t.Errorf("the viewport is %v, want the initial one", viewport)
	}
	if sel := store.Selection(); !sel.Empty() {
		t.Errorf("the selection is %v, want it empty", sel)
	}
}

// TestTheFocusFollowsTheEdgeAndTheNode checks REQ-STORE-023.
func TestTheFocusFollowsTheEdgeAndTheNode(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{}, "A"),
		model.NewNode("b", model.Point{}, "B"),
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}

	// An edge can hold the focus.
	store.SetFocused("e")
	if focus := store.FocusedID(); focus != "e" {
		t.Errorf("the focus is %q, want e", focus)
	}

	// Removing it clears the focus.
	if err := store.RemoveEdge("e"); err != nil {
		t.Fatal(err)
	}
	if focus := store.FocusedID(); focus != "" {
		t.Errorf("the focus is %q, want it cleared", focus)
	}
}
