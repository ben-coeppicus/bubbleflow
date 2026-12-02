package engine

import (
	"errors"
	"testing"
	"time"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// The regressions this file guards are the ones that were found by auditing
// the implementation against the requirements.

// TestTheZeroOptionsMakeAUsableStore checks REQ-STORE-001.
func TestTheZeroOptionsMakeAUsableStore(t *testing.T) {
	store, err := NewStore(Options{})
	if err != nil {
		t.Fatalf("NewStore(Options{}): %v", err)
	}
	if store == nil {
		t.Fatal("the store is nil")
	}

	// The defaults are in place.
	if got := store.Options().Viewport.MinZoom; got != 0.2 {
		t.Errorf("MinZoom = %v, want 0.2", got)
	}
	if got := store.Options().Interaction.NodeDragThreshold; got != 1 {
		t.Errorf("NodeDragThreshold = %v, want 1", got)
	}

	// And the store works.
	n := model.NewNode("a", model.Point{X: 1, Y: 1}, "A")
	if err := store.AddNode(n); err != nil {
		t.Fatalf("AddNode: %v", err)
	}
}

// TestAPartiallySpecifiedOptionsIsAccepted checks that an Options with only
// some fields set is still usable.
func TestAPartiallySpecifiedOptionsIsAccepted(t *testing.T) {
	store, err := NewStore(Options{Viewport: ViewportOptions{MinZoom: 0.5}})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if got := store.Options().Viewport.ZoomStep; got != 1.2 {
		t.Errorf("ZoomStep = %v, want the default 1.2", got)
	}
	if got := store.Options().Viewport.MaxZoom; got != 5 {
		t.Errorf("MaxZoom = %v, want the default 5", got)
	}
}

// TestAnErrorHandlerMayCallBackIntoTheStore checks REQ-STORE-004: the error
// channel must not fire under the lock.
func TestAnErrorHandlerMayCallBackIntoTheStore(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	store.OnError(func(id, message string) {
		// Calling back into the store from inside the handler must not
		// deadlock.
		_ = store.Nodes()
		close(done)
	})

	go func() {
		n := model.NewNode("a", model.Point{}, "A")
		n.ParentID = "ghost"
		_ = store.AddNode(n)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the error handler deadlocked when it called back into the store")
	}
}

// TestAPanicInAnErrorHandlerLeavesTheStoreUsable checks REQ-STORE-050.
func TestAPanicInAnErrorHandlerLeavesTheStoreUsable(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	store.OnError(func(id, message string) {
		panic("the host's handler panicked")
	})

	func() {
		defer func() {
			_ = recover()
		}()
		n := model.NewNode("a", model.Point{}, "A")
		n.ParentID = "ghost"
		_ = store.AddNode(n)
	}()

	// The store must still work. Reading it would deadlock if the lock had
	// been left held.
	done := make(chan struct{})
	go func() {
		_ = store.Nodes()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the store was left locked after a panic in a handler")
	}
}

// TestAHandlerCannotReachIntoTheStore checks REQ-EVENT-002.
func TestAHandlerCannotReachIntoTheStore(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	n := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	n.WithSize(10, 3)
	n.Lines = []string{"original"}
	if err := store.SetNodes([]model.Node{n}); err != nil {
		t.Fatal(err)
	}

	store.opts.Events.OnNodeClick = func(node model.Node, ev model.PointerEvent) {
		node.Lines[0] = "MUTATED"
		node.Label = "changed"
	}

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 6, Y: 5})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 6, Y: 5})

	after, _ := store.Node("a")
	if after.Lines[0] != "original" {
		t.Errorf("the handler reached into the store: Lines = %v", after.Lines)
	}
	if after.Label != "A" {
		t.Errorf("the handler reached into the store: Label = %q", after.Label)
	}
}

// TestNodesAreCopies checks REQ-STORE-002.
func TestNodesAreCopies(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	n := model.NewNode("a", model.Point{}, "A")
	n.Lines = []string{"original"}
	if err := store.SetNodes([]model.Node{n}); err != nil {
		t.Fatal(err)
	}

	got := store.Nodes()
	got[0].Lines[0] = "MUTATED"
	got[0].Label = "changed"

	after, _ := store.Node("a")
	if after.Lines[0] != "original" {
		t.Errorf("Nodes() returned an aliased slice: Lines = %v", after.Lines)
	}
	if after.Label != "A" {
		t.Errorf("Nodes() returned an aliased value: Label = %q", after.Label)
	}
}

// TestARemovedEdgeLeavesTheSelectionAndTheFocus checks REQ-MODEL-040 and
// REQ-STORE-023.
func TestARemovedEdgeLeavesTheSelectionAndTheFocus(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	a := model.NewNode("a", model.Point{X: 0, Y: 0}, "A")
	b := model.NewNode("b", model.Point{X: 20, Y: 0}, "B")
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}

	store.SetSelection(nil, []string{"e"})
	store.SetFocused("e")

	if err := store.RemoveEdge("e"); err != nil {
		t.Fatal(err)
	}

	if sel := store.Selection().Edges; len(sel) != 0 {
		t.Errorf("the removed edge is still selected: %v", sel)
	}
	if focus := store.FocusedID(); focus != "" {
		t.Errorf("the removed edge still has the focus: %q", focus)
	}
}

// TestASelectedNodeJoinsTheSelection checks REQ-STORE-021 and
// REQ-MODEL-016.
func TestASelectedNodeJoinsTheSelection(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	n := model.NewNode("a", model.Point{}, "A")
	n.Selected = true
	if err := store.AddNode(n); err != nil {
		t.Fatal(err)
	}
	if sel := store.Selection().Nodes; len(sel) != 1 || sel[0] != "a" {
		t.Errorf("AddNode did not select the node: %v", sel)
	}

	// And through an update.
	store2, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store2.AddNode(model.NewNode("b", model.Point{}, "B")); err != nil {
		t.Fatal(err)
	}
	if err := store2.UpdateNode("b", func(n *model.Node) { n.Selected = true }); err != nil {
		t.Fatal(err)
	}
	if sel := store2.Selection().Nodes; len(sel) != 1 || sel[0] != "b" {
		t.Errorf("UpdateNode did not select the node: %v", sel)
	}
}

// TestAnEdgeCanBeSelected checks REQ-MODEL-032.
func TestAnEdgeCanBeSelected(t *testing.T) {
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

	e := model.NewEdge("e", "a", "b")
	e.Selected = true
	if err := store.AddEdge(e); err != nil {
		t.Fatal(err)
	}
	if sel := store.Selection().Edges; len(sel) != 1 || sel[0] != "e" {
		t.Errorf("the edge was not selected: %v", sel)
	}
}

// TestTheSelectionCanBeExtendedAndReduced checks REQ-STORE-022.
func TestTheSelectionCanBeExtendedAndReduced(t *testing.T) {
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

	store.SetSelection([]string{"a"}, nil)
	store.AddSelectedNodes("b")
	if sel := store.Selection().Nodes; len(sel) != 2 {
		t.Errorf("AddSelectedNodes: %v", sel)
	}

	store.UnselectNodesAndEdges([]string{"a"}, nil)
	if sel := store.Selection().Nodes; len(sel) != 1 || sel[0] != "b" {
		t.Errorf("UnselectNodesAndEdges: %v", sel)
	}

	store.ClearSelection()
	store.AddSelectedEdges("nothing")
	if sel := store.Selection().Edges; len(sel) != 0 {
		t.Errorf("AddSelectedEdges added an unknown edge: %v", sel)
	}
}

// TestAViewportChangeIsPublished checks REQ-STORE-030 and REQ-VIEW-004.
func TestAViewportChangeIsPublished(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	published := make(chan model.Viewport, 4)
	store.OnChange(func(changes model.ChangeSet) {
		published <- changes.Viewport
	})

	store.SetViewport(model.Viewport{X: 10, Y: 20, Zoom: 2})

	select {
	case v := <-published:
		if v.X != 10 || v.Y != 20 || v.Zoom != 2 {
			t.Errorf("the published viewport is %v", v)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a viewport-only change published nothing")
	}
}

// TestAnEdgeIdIsGeneratedAndMadeUnique checks REQ-STORE-015.
func TestAnEdgeIdIsGeneratedAndMadeUnique(t *testing.T) {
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

	if err := store.AddEdge(model.Edge{Source: "a", Target: "b"}); err != nil {
		t.Fatal(err)
	}
	edges := store.Edges()
	if len(edges) != 1 || edges[0].ID == "" {
		t.Fatalf("no id was generated: %v", edges)
	}

	// The same edge again gets a different id.
	if err := store.AddEdge(model.Edge{Source: "a", Target: "b"}); err != nil {
		t.Fatal(err)
	}
	edges = store.Edges()
	if len(edges) != 2 {
		t.Fatalf("the second edge was not added: %v", edges)
	}
	if edges[0].ID == edges[1].ID {
		t.Errorf("the two edges share an id: %q", edges[0].ID)
	}
}

// TestTheFitBoundsIncludeTheEdgeEndpoints checks REQ-VIEW-021.
func TestTheFitBoundsIncludeTheEdgeEndpoints(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	// A node whose handle reaches well beyond its box.
	a := model.NewNode("a", model.Point{X: 0, Y: 0}, "A")
	a.WithSize(10, 3)
	a.SourcePosition = model.PositionRight
	b := model.NewNode("b", model.Point{X: 60, Y: 0}, "B")
	b.WithSize(10, 3)
	b.TargetPosition = model.PositionLeft
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}

	if err := store.FitView(FitViewOptions{}); err != nil {
		t.Fatal(err)
	}

	// The whole graph must be inside the canvas.
	viewport := store.Viewport()
	right := viewport.Project(model.Point{X: 70, Y: 3})
	if right.X > 80 {
		t.Errorf("the graph does not fit: the right edge is at %.0f", right.X)
	}
}

// TestTheTranslateExtentIntersects checks REQ-VIEW-031.
func TestTheTranslateExtentIntersects(t *testing.T) {
	opts := DefaultOptions()
	opts.Viewport.TranslateExtent = &model.Extent{MinX: 0, MinY: 0, MaxX: 100, MaxY: 100}

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 20)

	// Pan far to the right.
	store.PanBy(10000, 0)

	viewport := store.Viewport()
	left := -viewport.X / viewport.Zoom
	if left > 100 {
		t.Errorf("the viewport's left edge is at %.0f, want at most 100", left)
	}
	// The visible rect must still intersect the extent.
	right := left + 40/viewport.Zoom
	if right < 0 {
		t.Errorf("the viewport does not intersect the extent: left %.0f right %.0f", left, right)
	}
}

// TestTheFitPaddingIsClampedAndDefaults checks REQ-VIEW-022.
func TestTheFitPaddingIsClampedAndDefaults(t *testing.T) {
	padding := model.Padding{Fraction: 2}
	bounds := model.Rect{X: 0, Y: 0, Width: 10, Height: 10}
	grown := padding.Apply(bounds)
	if grown.Width != 30 {
		t.Errorf("a fraction of 2 gave a width of %v, want 30 (the fraction clamped to 1)", grown.Width)
	}

	// The zero padding means the default.
	if DefaultFitPadding.Fraction != 0.05 {
		t.Errorf("the default padding is %v, want 5%%", DefaultFitPadding)
	}
}

// TestANodeSmallerThanTwoCellsIsClamped checks REQ-MODEL-012.
func TestANodeSmallerThanTwoCellsIsClamped(t *testing.T) {
	n := model.Node{Width: 1, Height: 1}
	size := n.EffectiveSize()
	if size.Width < 2 || size.Height < 2 {
		t.Errorf("the size is %v, want at least 2x2", size)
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

// TestAJitterDoesNotPanThePane checks REQ-INPUT-041.
func TestAJitterDoesNotPanThePane(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	before := store.Viewport()

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 40, Y: 20})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 41, Y: 20})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 41, Y: 20})

	if after := store.Viewport(); after != before {
		t.Errorf("a one-cell jitter panned the pane: %v -> %v", before, after)
	}
}

// TestTheDrawnResizeCornerCanBeGrabbed checks REQ-INPUT-100.
func TestTheDrawnResizeCornerCanBeGrabbed(t *testing.T) {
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
	store.SetFocused("a")

	// The renderer draws the bottom-right corner on the last cell of the box.
	node, _ := store.Node("a")
	size := node.EffectiveSize()
	corner := model.Point{X: node.Bounds().X + size.Width - 1, Y: node.Bounds().Y + size.Height - 1}

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: corner.X, Y: corner.Y})

	if g := store.Gesture(); g.Kind != model.GestureResize {
		t.Errorf("the gesture is %v, want a resize", g.Kind)
	}
}

// TestAMiddleButtonAlwaysPans checks REQ-INPUT-042.
func TestAMiddleButtonAlwaysPans(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.PanOnDrag = false

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	before := store.Viewport()

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 40, Y: 20, Button: model.MouseMiddle})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 50, Y: 20, Button: model.MouseMiddle})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 50, Y: 20, Button: model.MouseMiddle})

	if after := store.Viewport(); after == before {
		t.Error("a middle-button drag did not pan the viewport")
	}
}

// TestASecondaryClickFiresWithoutPanningOnDrag checks REQ-INPUT-130.
func TestASecondaryClickFiresWithoutPanningOnDrag(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.PanOnDrag = false

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	fired := make(chan model.SecondaryTarget, 1)
	store.opts.Events.OnSecondaryClick = func(target model.SecondaryTarget, ev model.PointerEvent) {
		fired <- target
	}

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 40, Y: 20, Button: model.MouseRight})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 40, Y: 20, Button: model.MouseRight})

	select {
	case target := <-fired:
		if target.Kind != model.SecondaryTargetPane {
			t.Errorf("the target is %v, want the pane", target.Kind)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the secondary click did not fire")
	}
}

// TestAPlainClickReplacesTheSelection checks REQ-INPUT-020.
func TestAPlainClickReplacesTheSelection(t *testing.T) {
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

	// A plain click on "a" leaves only "a" selected.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 6, Y: 5})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 6, Y: 5})

	sel := store.Selection().Nodes
	if len(sel) != 1 || sel[0] != "a" {
		t.Errorf("the selection is %v, want only a", sel)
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

// TestTheCommandKeyBindingsAreLive checks REQ-KEYS-003 and REQ-KEYS-011.
func TestTheCommandKeyBindingsAreLive(t *testing.T) {
	// The names the terminal actually reports.
	for _, name := range []string{"meta+a", "super+a"} {
		if !model.KeyMatches("cmd+a", model.KeyEvent{Key: name}.Normalised()) {
			t.Errorf("%q does not match %q", "cmd+a", name)
		}
	}
	if !model.KeyMatches("meta+a", model.KeyEvent{Key: "cmd+a"}.Normalised()) {
		t.Error("\"cmd+a\" does not match \"meta+a\"")
	}

	km := model.DefaultKeyMap()
	for _, binding := range km.SelectAll {
		if binding == "cmd+a" {
			t.Error("the default key map still binds the non-canonical \"cmd+a\"")
		}
	}
}

// TestAShiftedKeyStillMatchesItsBinding checks that a shift varies an
// action rather than replacing it, so that "shift+right" nudges further than
// "right" (REQ-KEYS-006).
func TestAShiftedKeyStillMatchesItsBinding(t *testing.T) {
	// The binding "right" matches a plain right and a shifted one.
	if !model.KeyMatches("right", model.KeyEvent{Key: "right"}.Normalised()) {
		t.Error("\"right\" does not match \"right\"")
	}
	if !model.KeyMatches("right", model.KeyEvent{Key: "shift+right"}.Normalised()) {
		t.Error("\"right\" does not match \"shift+right\"")
	}

	// But a command modifier is a different command.
	if model.KeyMatches("right", model.KeyEvent{Key: "ctrl+right"}.Normalised()) {
		t.Error("\"right\" matched \"ctrl+right\"")
	}

	// A binding that names a modifier needs it.
	if model.KeyMatches("ctrl+a", model.KeyEvent{Key: "a"}.Normalised()) {
		t.Error("\"ctrl+a\" matched a plain \"a\"")
	}
	if !model.KeyMatches("ctrl+a", model.KeyEvent{Key: "ctrl+a"}.Normalised()) {
		t.Error("\"ctrl+a\" does not match \"ctrl+a\"")
	}
}

// TestTheMostSpecificBindingWins checks that a binding which names its
// modifiers beats a bare one, so that "shift+tab" moves the focus back
// rather than forward (REQ-KEYS-004).
func TestTheMostSpecificBindingWins(t *testing.T) {
	keymap := model.DefaultKeyMap()

	role, ok := model.MatchRole(keymap, model.KeyEvent{Key: "shift+tab"}.Normalised())
	if !ok {
		t.Fatal("shift+tab matched nothing")
	}
	if role != "FocusPrev" {
		t.Errorf("shift+tab matched %q, want FocusPrev", role)
	}

	role, ok = model.MatchRole(keymap, model.KeyEvent{Key: "tab"}.Normalised())
	if !ok {
		t.Fatal("tab matched nothing")
	}
	if role != "FocusNext" {
		t.Errorf("tab matched %q, want FocusNext", role)
	}

	// A command modifier is its own binding.
	role, ok = model.MatchRole(keymap, model.KeyEvent{Key: "ctrl+a"}.Normalised())
	if !ok {
		t.Fatal("ctrl+a matched nothing")
	}
	if role != "SelectAll" {
		t.Errorf("ctrl+a matched %q, want SelectAll", role)
	}
}

// TestShiftTabMovesTheFocusBack checks REQ-KEYS-004 end to end.
func TestShiftTabMovesTheFocusBack(t *testing.T) {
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

	store.HandleKey(model.KeyEvent{Key: "tab"})
	store.HandleKey(model.KeyEvent{Key: "tab"})
	if focus := store.FocusedID(); focus != "b" {
		t.Fatalf("the focus is %q, want b", focus)
	}

	store.HandleKey(model.KeyEvent{Key: "shift+tab"})
	if focus := store.FocusedID(); focus != "a" {
		t.Errorf("the focus is %q, want a — shift+tab did not move it back", focus)
	}
}

// TestTheWheelZoomsInAndOut checks REQ-VIEW-040.
func TestTheWheelZoomsInAndOut(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	before := store.Viewport().Zoom

	// A wheel up zooms in.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerWheel, X: 10, Y: 10, Count: 1})
	zoomedIn := store.Viewport().Zoom
	if zoomedIn <= before {
		t.Errorf("a wheel up did not zoom in: %v -> %v", before, zoomedIn)
	}

	// A wheel down zooms out.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerWheel, X: 10, Y: 10, Count: -1})
	zoomedOut := store.Viewport().Zoom
	if zoomedOut >= zoomedIn {
		t.Errorf("a wheel down did not zoom out: %v -> %v", zoomedIn, zoomedOut)
	}
}

// TestTheZoomActivationKeyZoomsWhilePanning checks REQ-VIEW-043.
func TestTheZoomActivationKeyZoomsWhilePanning(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.ZoomOnScroll = false
	opts.Interaction.PanOnScroll = true

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	before := store.Viewport().Zoom

	// Holding the activation key zooms even though the wheel pans.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerWheel, X: 10, Y: 10, Count: 1, Mods: model.ModCtrl})

	if after := store.Viewport().Zoom; after == before {
		t.Errorf("the zoom activation key did not zoom: %v -> %v", before, after)
	}
}

// TestTheConflictingWheelOptionsAreReported checks REQ-VIEW-041.
func TestTheConflictingWheelOptionsAreReported(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.ZoomOnScroll = true
	opts.Interaction.PanOnScroll = true

	var warned []string
	opts.Warn = func(message string) {
		warned = append(warned, message)
	}

	if _, err := NewStore(opts); err != nil {
		t.Fatal(err)
	}
	if len(warned) == 0 {
		t.Error("the conflicting wheel options were not reported")
	}
}

// TestClickToConnectMakesAnEdge checks REQ-INPUT-067.
func TestClickToConnectMakesAnEdge(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.ClickConnect = true

	store, err := NewStore(opts)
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

	// The source handle of "a" is on its right, the target of "b" on its
	// left.
	source := handleCell(t, store, "a", model.HandleSource)
	target := handleCell(t, store, "b", model.HandleTarget)

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: source.X, Y: source.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: source.X, Y: source.Y})

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: target.X, Y: target.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: target.X, Y: target.Y})

	if edges := store.Edges(); len(edges) != 1 {
		t.Errorf("click-to-connect made %d edges, want 1", len(edges))
	}
}

// handleCell returns the screen position of a node's handle.
func handleCell(t *testing.T, store *Store, id string, kind model.HandleType) model.Point {
	t.Helper()

	node, ok := store.Node(id)
	if !ok {
		t.Fatalf("node %s is missing", id)
	}
	handle, ok := node.FindHandle("", kind)
	if !ok {
		t.Fatalf("node %s has no %v handle", id, kind)
	}
	flow := node.HandlePosition(handle)
	return store.Viewport().Project(flow)
}

// TestTheStoreReportsRealErrors checks REQ-STORE-051.
func TestTheStoreReportsRealErrors(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AddNode(model.NewNode("a", model.Point{}, "A")); err != nil {
		t.Fatal(err)
	}

	err = store.AddNode(model.NewNode("a", model.Point{}, "A"))
	if !errors.Is(err, model.ErrDuplicateID) {
		t.Errorf("the error is %v, want ErrDuplicateID", err)
	}
}
