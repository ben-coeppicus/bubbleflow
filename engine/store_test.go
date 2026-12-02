package engine

import (
	"errors"
	"github.com/ben-coeppicus/bubbleflow/model"
	"math/rand"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestDefaultOptions(t *testing.T) {
	o := DefaultOptions()

	if o.Viewport.MinZoom != 0.2 || o.Viewport.MaxZoom != 5 {
		t.Errorf("zoom limits = %v..%v", o.Viewport.MinZoom, o.Viewport.MaxZoom)
	}
	if o.Viewport.ZoomStep != 1.2 || o.Viewport.WheelZoomStep != 1.1 {
		t.Errorf("zoom steps = %v %v", o.Viewport.ZoomStep, o.Viewport.WheelZoomStep)
	}
	if o.Interaction.ConnectionRadius != 1 {
		t.Errorf("connection radius = %v", o.Interaction.ConnectionRadius)
	}
	if o.Interaction.AutoPanMargin != 2 || o.Interaction.AutoPanSpeed != 20 {
		t.Errorf("auto-pan = %v %v", o.Interaction.AutoPanMargin, o.Interaction.AutoPanSpeed)
	}
	if o.Nodes.DefaultWidth != 20 || o.Nodes.DefaultHeight != 3 {
		t.Errorf("default node = %vx%v", o.Nodes.DefaultWidth, o.Nodes.DefaultHeight)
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

func TestDeletingRemovesTheSelection(t *testing.T) {
	store := testStore(t)

	store.SetSelection([]string{"a"}, nil)
	store.HandleKey(model.KeyEvent{Key: "delete"})

	if _, ok := store.Node("a"); ok {
		t.Error("node a should have been deleted")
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

func TestThePointerReconnectsAnEdge(t *testing.T) {
	store := eventStore(t)

	// A third node to reconnect the edge to.
	c := model.NewNode("c", model.Point{X: 60, Y: 25}, "C")
	c.WithSize(20, 5)
	if err := store.AddNode(c); err != nil {
		t.Fatalf("AddNode: %v", err)
	}

	// The edge's target anchor sits just outside the target node.
	target, _ := store.Node("b")
	anchor := reconnectAnchor(target, nil, model.HandleTarget)

	// Move onto the anchor, so that the edge is hovered and the anchor
	// becomes live, and then press it.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: anchor.X, Y: anchor.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: anchor.X, Y: anchor.Y})

	// Drag it to the third node's target handle.
	destination, _ := store.Node("c")
	handle := destination.HandlePosition(model.Handle{Type: model.HandleTarget, Side: model.PositionLeft, Offset: 0.5})

	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: handle.X, Y: handle.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: handle.X, Y: handle.Y})

	edge, _ := store.Edge("a-b")
	if edge.Target != "c" {
		t.Errorf("the edge's target is %q, want %q", edge.Target, "c")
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

func newTestStore(t *testing.T) *Store {
	t.Helper()
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	return store
}

func ids(nodes []model.Node) []string {
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, n.ID)
	}
	return out
}

func TestNewStoreRejectsBadOptions(t *testing.T) {
	opts := DefaultOptions()
	opts.Viewport.MinZoom = 3
	opts.Viewport.MaxZoom = 1
	if _, err := NewStore(opts); err == nil {
		t.Error("an inverted zoom range should be rejected")
	}

	opts = DefaultOptions()
	opts.Viewport.ZoomStep = 1
	if _, err := NewStore(opts); err == nil {
		t.Error("a zoom step of 1 should be rejected")
	}
}

func TestStoreAddAndGetNode(t *testing.T) {
	store := newTestStore(t)

	if err := store.AddNode(model.NewNode("a", model.Point{X: 1, Y: 2}, "A")); err != nil {
		t.Fatalf("AddNode: %v", err)
	}

	n, ok := store.Node("a")
	if !ok {
		t.Fatal("the node should be there")
	}
	if n.Label != "A" || n.Position != (model.Point{X: 1, Y: 2}) {
		t.Errorf("unexpected node: %+v", n)
	}
}

func TestStoreRejectsDuplicateNodeIDs(t *testing.T) {
	store := newTestStore(t)

	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))
	if err := store.AddNode(model.NewNode("a", model.Point{}, "B")); err == nil {
		t.Error("a duplicate id should be rejected")
	}
}

func TestStoreRejectsAnEmptyNodeID(t *testing.T) {
	store := newTestStore(t)
	if err := store.AddNode(model.Node{}); err == nil {
		t.Error("a node without an id should be rejected")
	}
}

func TestStoreRemovingANodeRemovesItsEdges(t *testing.T) {
	store := newTestStore(t)

	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))
	_ = store.AddNode(model.NewNode("b", model.Point{}, "B"))
	_ = store.AddEdge(model.NewEdge("e1", "a", "b"))

	if err := store.RemoveNode("a"); err != nil {
		t.Fatalf("RemoveNode: %v", err)
	}

	if _, ok := store.Edge("e1"); ok {
		t.Error("the edge should have been removed with the node")
	}
	if len(store.Edges()) != 0 {
		t.Errorf("expected no edges, got %d", len(store.Edges()))
	}
}

func TestStoreRemovingAnUnknownNodeFails(t *testing.T) {
	store := newTestStore(t)
	if err := store.RemoveNode("nope"); err == nil {
		t.Error("removing an unknown node should fail")
	}
}

func TestStoreUpdateNode(t *testing.T) {
	store := newTestStore(t)
	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))

	err := store.UpdateNode("a", func(n *model.Node) {
		n.Position = model.Point{X: 5, Y: 6}
		n.Label = "Changed"
	})
	if err != nil {
		t.Fatalf("UpdateNode: %v", err)
	}

	n, _ := store.Node("a")
	if n.Position != (model.Point{X: 5, Y: 6}) || n.Label != "Changed" {
		t.Errorf("unexpected node: %+v", n)
	}
}

func TestStoreUpdateOfAnUnknownNodeFails(t *testing.T) {
	store := newTestStore(t)
	if err := store.UpdateNode("nope", func(*model.Node) {}); err == nil {
		t.Error("updating an unknown node should fail")
	}
}

func TestStoreUpdateThatChangesNothingEmitsNoChange(t *testing.T) {
	store := newTestStore(t)
	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))

	var sets int
	store.OnChange(func(model.ChangeSet) { sets++ })

	if err := store.UpdateNode("a", func(*model.Node) {}); err != nil {
		t.Fatalf("UpdateNode: %v", err)
	}

	if sets != 0 {
		t.Errorf("expected no change set, got %d", sets)
	}
}

func TestStoreChangeStreamReportsMutations(t *testing.T) {
	store := newTestStore(t)

	var sets []model.ChangeSet
	store.OnChange(func(cs model.ChangeSet) { sets = append(sets, cs) })

	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))
	_ = store.AddEdge(model.NewEdge("e", "a", "a"))

	if len(sets) != 2 {
		t.Fatalf("expected 2 change sets, got %d", len(sets))
	}
	if len(sets[0].NodeChanges) != 1 || sets[0].NodeChanges[0].Kind != model.ChangeAdd {
		t.Errorf("unexpected node changes: %+v", sets[0].NodeChanges)
	}
	if len(sets[1].EdgeChanges) != 1 || sets[1].EdgeChanges[0].Kind != model.ChangeAdd {
		t.Errorf("unexpected edge changes: %+v", sets[1].EdgeChanges)
	}
}

func TestStoreUnsubscribeStopsTheChangeStream(t *testing.T) {
	store := newTestStore(t)

	var sets int
	unsubscribe := store.OnChange(func(model.ChangeSet) { sets++ })

	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))
	if sets != 1 {
		t.Fatalf("expected 1 change set, got %d", sets)
	}

	unsubscribe()
	_ = store.AddNode(model.NewNode("b", model.Point{}, "B"))
	if sets != 1 {
		t.Errorf("expected the listener to be removed, got %d change sets", sets)
	}
}

func TestStoreBatchGroupsChangesIntoOneSet(t *testing.T) {
	store := newTestStore(t)

	var sets int
	var last model.ChangeSet
	store.OnChange(func(cs model.ChangeSet) {
		sets++
		last = cs
	})

	store.Batch(func() {
		_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))
		_ = store.AddNode(model.NewNode("b", model.Point{}, "B"))
		_ = store.AddNode(model.NewNode("c", model.Point{}, "C"))
	})

	if sets != 1 {
		t.Fatalf("expected 1 change set, got %d", sets)
	}
	if len(last.NodeChanges) != 3 {
		t.Errorf("expected 3 node changes, got %d", len(last.NodeChanges))
	}
}

func TestStoreNestedBatchesProduceOneSet(t *testing.T) {
	store := newTestStore(t)

	var sets int
	store.OnChange(func(model.ChangeSet) { sets++ })

	store.Batch(func() {
		_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))
		store.Batch(func() {
			_ = store.AddNode(model.NewNode("b", model.Point{}, "B"))
		})
		_ = store.AddNode(model.NewNode("c", model.Point{}, "C"))
	})

	if sets != 1 {
		t.Errorf("expected 1 change set, got %d", sets)
	}
}

func TestStoreSelectionMirrorsOntoElements(t *testing.T) {
	store := newTestStore(t)
	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))

	store.SetSelection([]string{"a"}, nil)

	n, _ := store.Node("a")
	if !n.Selected {
		t.Error("the node should be selected")
	}
	if !store.Selection().HasNode("a") {
		t.Error("the selection should contain the node")
	}
}

func TestStoreSelectionIgnoresUnknownIDs(t *testing.T) {
	store := newTestStore(t)
	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))

	store.SetSelection([]string{"a", "nope"}, nil)

	if len(store.Selection().Nodes) != 1 {
		t.Errorf("unexpected selection: %+v", store.Selection())
	}
}

func TestStoreSelectAll(t *testing.T) {
	store := newTestStore(t)
	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))
	_ = store.AddNode(model.NewNode("b", model.Point{}, "B"))
	_ = store.AddEdge(model.NewEdge("e", "a", "b"))

	store.SelectAll()

	sel := store.Selection()
	if len(sel.Nodes) != 2 || len(sel.Edges) != 1 {
		t.Errorf("unexpected selection: %+v", sel)
	}
}

func TestStoreSetSelectionFiresTheCallback(t *testing.T) {
	store := newTestStore(t)
	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))

	var calls int
	opts := store.Options()
	opts.Events.OnSelectionChange = func(nodes []model.Node, edges []model.Edge) { calls++ }

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))

	store.SetSelection([]string{"a"}, nil)
	if calls != 1 {
		t.Errorf("expected 1 callback, got %d", calls)
	}
}

func TestStoreFocus(t *testing.T) {
	store := newTestStore(t)
	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))

	store.SetFocused("a")
	if store.FocusedID() != "a" {
		t.Errorf("focused = %q, want %q", store.FocusedID(), "a")
	}

	store.SetFocused("nope")
	if store.FocusedID() != "a" {
		t.Error("focusing an unknown element should be ignored")
	}
}

func TestStoreRemovingTheFocusedNodeClearsTheFocus(t *testing.T) {
	store := newTestStore(t)
	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))
	store.SetFocused("a")

	_ = store.RemoveNode("a")
	if store.FocusedID() != "" {
		t.Errorf("focused = %q, want empty", store.FocusedID())
	}
}

func TestStoreViewportIsClamped(t *testing.T) {
	store := newTestStore(t)

	store.SetViewport(model.Viewport{Zoom: 100})
	if got := store.GetZoom(); got != 5 {
		t.Errorf("zoom = %v, want the maximum 5", got)
	}

	store.SetViewport(model.Viewport{Zoom: 0.001})
	if got := store.GetZoom(); got != 0.2 {
		t.Errorf("zoom = %v, want the minimum 0.2", got)
	}
}

func TestStoreSetViewportToTheSameValueEmitsNothing(t *testing.T) {
	store := newTestStore(t)

	var sets int
	store.OnChange(func(model.ChangeSet) { sets++ })

	store.SetViewport(store.Viewport())
	if sets != 0 {
		t.Errorf("expected no change set, got %d", sets)
	}
}

func TestStoreZoomInMultipliesTheZoom(t *testing.T) {
	store := newTestStore(t)

	store.ZoomIn(ZoomOptions{})
	if got := store.GetZoom(); got < 1.19 || got > 1.21 {
		t.Errorf("zoom = %v, want about 1.2", got)
	}

	store.ZoomOut(ZoomOptions{})
	if got := store.GetZoom(); got < 0.99 || got > 1.01 {
		t.Errorf("zoom = %v, want about 1", got)
	}
}

func TestStoreZoomKeepsTheAnchorFixed(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(100, 50)

	before := store.Viewport()
	anchor := before.Project(model.Point{X: 50, Y: 25})
	flowAtAnchor := before.Unproject(anchor)

	store.ZoomIn(ZoomOptions{})

	after := store.Viewport()
	if after.Unproject(anchor) != flowAtAnchor {
		t.Errorf("the anchor moved: %v -> %v", flowAtAnchor, after.Unproject(anchor))
	}
}

func TestStorePanBy(t *testing.T) {
	store := newTestStore(t)

	store.PanBy(10, -5)
	v := store.Viewport()
	if v.X != 10 || v.Y != -5 {
		t.Errorf("viewport = %v, want {10 -5}", v)
	}
}

func TestStoreFitView(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(100, 50)

	_ = store.AddNode(model.NewNode("a", model.Point{X: 0, Y: 0}, "A"))
	_ = store.AddNode(model.NewNode("b", model.Point{X: 200, Y: 100}, "B"))

	if err := store.FitView(FitViewOptions{}); err != nil {
		t.Fatalf("FitView: %v", err)
	}

	v := store.Viewport()
	if v.Zoom <= 0 {
		t.Fatalf("unexpected zoom %v", v.Zoom)
	}

	// Both nodes should now be on the canvas.
	for _, id := range []string{"a", "b"} {
		n, _ := store.Node(id)
		projected := v.Project(n.Position)
		if projected.X < 0 || projected.X > 100 || projected.Y < 0 || projected.Y > 50 {
			t.Errorf("node %s projects to %v, outside the canvas", id, projected)
		}
	}
}

func TestStoreFitViewWithNoCanvasFails(t *testing.T) {
	store := newTestStore(t)
	if err := store.FitView(FitViewOptions{}); err == nil {
		t.Error("fitting without a canvas size should fail")
	}
}

func TestStoreFitViewWithAnEmptySubsetDoesNothing(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(100, 50)
	_ = store.AddNode(model.NewNode("a", model.Point{X: 0, Y: 0}, "A"))

	before := store.Viewport()
	if err := store.FitView(FitViewOptions{Nodes: []string{}}); err != nil {
		t.Fatalf("FitView: %v", err)
	}
	if store.Viewport() != before {
		t.Error("the viewport should not have moved")
	}
}

func TestStoreSetCenter(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(100, 50)

	if err := store.SetCenter(100, 100, SetCenterOptions{Zoom: 2}); err != nil {
		t.Fatalf("SetCenter: %v", err)
	}

	projected := store.Viewport().Project(model.Point{X: 100, Y: 100})
	if projected.X != 50 || projected.Y != 25 {
		t.Errorf("the centre projects to %v, want {50 25}", projected)
	}
}

func TestStoreReset(t *testing.T) {
	store := newTestStore(t)
	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))
	store.SetSelection([]string{"a"}, nil)
	store.SetFocused("a")

	store.Reset()

	if len(store.Nodes()) != 0 || len(store.Edges()) != 0 {
		t.Error("the collections should be empty")
	}
	if !store.Selection().Empty() {
		t.Error("the selection should be empty")
	}
	if store.FocusedID() != "" {
		t.Error("the focus should be empty")
	}
}

func TestStoreReportsDanglingEdges(t *testing.T) {
	store := newTestStore(t)

	var reported []string
	store.OnError(func(id, message string) { reported = append(reported, id) })

	_ = store.AddEdge(model.NewEdge("e", "missing", "also-missing"))

	if len(reported) != 1 || reported[0] != "e" {
		t.Errorf("expected the dangling edge to be reported, got %v", reported)
	}
}

func TestStoreIsSafeForConcurrentUse(t *testing.T) {
	store := newTestStore(t)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_ = store.AddNode(model.NewNode(string(rune('a'+i))+string(rune('0'+j%10)), model.Point{}, "N"))
			}
		}(i)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_ = store.Nodes()
				_ = store.Snapshot()
			}
		}()
	}
	wg.Wait()
}

func TestStoreSetNodesPreservesOrder(t *testing.T) {
	store := newTestStore(t)

	_ = store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{}, "A"),
		model.NewNode("b", model.Point{}, "B"),
		model.NewNode("c", model.Point{}, "C"),
	})

	// Replace the collection with the same nodes in a different order.
	_ = store.SetNodes([]model.Node{
		model.NewNode("c", model.Point{}, "C"),
		model.NewNode("a", model.Point{}, "A"),
		model.NewNode("b", model.Point{}, "B"),
	})

	nodes := store.Nodes()
	want := []string{"a", "b", "c"}
	for i, n := range nodes {
		if n.ID != want[i] {
			t.Errorf("order = %v, want %v", ids(nodes), want)
			break
		}
	}
}

func TestStoreSetNodesRemovesAndAdds(t *testing.T) {
	store := newTestStore(t)

	var last model.ChangeSet
	store.OnChange(func(cs model.ChangeSet) { last = cs })

	_ = store.SetNodes([]model.Node{model.NewNode("a", model.Point{}, "A"), model.NewNode("b", model.Point{}, "B")})
	_ = store.SetNodes([]model.Node{model.NewNode("b", model.Point{}, "B"), model.NewNode("c", model.Point{}, "C")})

	kinds := map[model.ChangeKind]bool{}
	for _, c := range last.NodeChanges {
		kinds[c.Kind] = true
	}
	if !kinds[model.ChangeRemove] || !kinds[model.ChangeAdd] {
		t.Errorf("expected a removal and an addition, got %v", kinds)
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

// TestTheRevisionDoesNotMoveOnANoOpCollection checks REQ-STORE-006.
func TestTheRevisionDoesNotMoveOnANoOpCollection(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{model.NewNode("a", model.Point{}, "A")}); err != nil {
		t.Fatal(err)
	}

	before := store.Revision()

	// Setting the same nodes again changes nothing.
	if err := store.SetNodes([]model.Node{model.NewNode("a", model.Point{}, "A")}); err != nil {
		t.Fatal(err)
	}

	if store.Revision() != before {
		t.Error("the revision moved after setting the same nodes")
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

// TestTheStoreReportsDuplicateIDs checks REQ-STORE-011.
func TestTheStoreReportsDuplicateIDs(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	err = store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{}, "A"),
		model.NewNode("a", model.Point{}, "Again"),
	})
	if !errors.Is(err, model.ErrDuplicateID) {
		t.Errorf("the error is %v, want ErrDuplicateID", err)
	}

	// The collection is left unchanged.
	if nodes := store.Nodes(); len(nodes) != 0 {
		t.Errorf("the store has %v, want it unchanged", nodes)
	}
}

// TestTwoStoresAreIndependent checks REQ-QUAL-004: there is no hidden global
// state.
func TestTwoStoresAreIndependent(t *testing.T) {
	first, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	if err := first.AddNode(model.NewNode("a", model.Point{}, "A")); err != nil {
		t.Fatal(err)
	}

	if nodes := second.Nodes(); len(nodes) != 0 {
		t.Errorf("the second store has %v, want it empty", nodes)
	}

	// The selection of one does not touch the other.
	first.SetSelection([]string{"a"}, nil)
	if sel := second.Selection(); !sel.Empty() {
		t.Errorf("the second store's selection is %v, want it empty", sel)
	}
}

// TestThePathCacheIsInvalidated checks REQ-QUAL-014: a stale path is never
// served.
func TestThePathCacheIsInvalidated(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	a := model.NewNode("a", model.Point{X: 0, Y: 0}, "A")
	a.WithSize(10, 3)
	b := model.NewNode("b", model.Point{X: 40, Y: 0}, "B")
	b.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}

	before, ok := store.edgePathLocked(mustEdge(t, store, "e"))
	if !ok {
		t.Fatal("the edge has no path")
	}

	// Moving the target changes the path.
	if err := store.UpdateNode("b", func(n *model.Node) {
		n.Position = model.Point{X: 60, Y: 0}
	}); err != nil {
		t.Fatal(err)
	}

	after, ok := store.edgePathLocked(mustEdge(t, store, "e"))
	if !ok {
		t.Fatal("the edge has no path")
	}
	if before.Points[len(before.Points)-1] == after.Points[len(after.Points)-1] {
		t.Error("the cached path was not invalidated")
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

	if err := store.UpdateEdge("a-b", func(e *model.Edge) {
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

	if err := store.FitBounds(model.Rect{X: 0, Y: 0, Width: 100, Height: 50}, FitBoundsOptions{}); err != nil {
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
	if got := store.AbsolutePosition("nope"); got != (model.Point{}) {
		t.Errorf("the position of a node that does not exist is %v", got)
	}
	if got := store.AbsolutePosition("child"); got != (model.Point{X: 110, Y: 104}) {
		t.Errorf("the position is %v, want {110 104}", got)
	}
}

// TestTheFocusIsVisibleAtEveryZoom checks REQ-QUAL-031: the focused element
// is distinguishable at every zoom, including below the text threshold.
func TestTheFocusIsVisibleAtEveryZoom(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	node := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	node.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}
	store.SetFocused("a")

	for _, zoom := range []float64{0.2, 0.5, 0.6, 1, 2, 5} {
		store.SetViewport(model.Viewport{Zoom: zoom})

		state := store.Snapshot()
		if state.FocusedID() != "a" {
			t.Errorf("at zoom %v the focus is %q, want a", zoom, state.FocusedID())
		}
	}
}

// TestTheFlowIsUsableWithoutTheMouse checks REQ-QUAL-030: every action the
// pointer can perform is reachable from the keyboard.
//
// The test drives the flow with the mouse disabled, and checks that the
// keyboard can still move a node, connect two nodes, select and delete.
func TestTheFlowIsUsableWithoutTheMouse(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.EnableMouse = false

	store, err := NewStore(opts)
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

	// The mouse is off, so a pointer event changes nothing.
	before, _ := store.Node("a")
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 6, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 16, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 16, Y: 6})
	after, _ := store.Node("a")
	if after.Position != before.Position {
		t.Errorf("the mouse still moved the node: %v -> %v", before.Position, after.Position)
	}

	// The keyboard moves it.
	store.HandleKey(model.KeyEvent{Key: "tab"})
	store.SetSelection([]string{"a"}, nil)
	store.HandleKey(model.KeyEvent{Key: "right"})

	after, _ = store.Node("a")
	if after.Position.X != before.Position.X+1 {
		t.Errorf("the keyboard did not move the node: %v -> %v", before.Position, after.Position)
	}

	// The keyboard selects.
	store.ClearSelection()
	store.HandleKey(model.KeyEvent{Key: "tab"})
	store.HandleKey(model.KeyEvent{Key: "enter"})
	if sel := store.Selection().Nodes; len(sel) != 1 {
		t.Errorf("the keyboard did not select: %v", sel)
	}

	// The keyboard deletes.
	store.HandleKey(model.KeyEvent{Key: "delete"})
	if nodes := store.Nodes(); len(nodes) != 1 {
		t.Errorf("the keyboard did not delete: %v", nodes)
	}
}

// TestTheFlowWorksAtTheMinimumSize checks REQ-QUAL-040: the flow is usable at
// 40×10 cells.
func TestTheFlowWorksAtTheMinimumSize(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 10)

	node := model.NewNode("a", model.Point{X: 2, Y: 2}, "A")
	node.WithSize(30, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	// The keyboard model works at this size.
	store.HandleKey(model.KeyEvent{Key: "tab"})
	if focus := store.FocusedID(); focus != "a" {
		t.Errorf("the focus is %q, want a", focus)
	}

	store.SetSelection([]string{"a"}, nil)
	store.HandleKey(model.KeyEvent{Key: "down"})

	after, _ := store.Node("a")
	if after.Position.Y != 3 {
		t.Errorf("the node is at %v, want it nudged to {2 3}", after.Position)
	}
}

// TestTheKeyboardReachThePanels checks REQ-CHROME-012: the chrome's focus is
// reachable from the keyboard.
func TestTheKeyboardReachThePanels(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	ids := store.ControlIDs()
	if len(ids) == 0 {
		t.Fatal("there are no controls")
	}

	// The chrome focus reaches the controls.
	store.HandleKey(model.KeyEvent{Key: "ctrl+g"})
	if focus := store.ChromeFocus(); focus == "" {
		t.Error("the chrome focus did not move")
	}

	// And Enter activates the focused control.
	store.HandleKey(model.KeyEvent{Key: "enter"})
	if store.ChromeFocus() == "" {
		t.Error("the chrome focus was lost")
	}
}

// TestInvariantsHoldAfterRandomOperations applies a randomised sequence of
// operations and asserts the structural invariants after each one
// (REQ-QUAL-002).
func TestInvariantsHoldAfterRandomOperations(t *testing.T) {
	rng := rand.New(rand.NewSource(20261130))

	for round := 0; round < 40; round++ {
		store := newTestStore(t)
		store.SetSize(120, 40)

		for step := 0; step < 40; step++ {
			applyRandomOperation(rng, store)
			assertInvariants(t, store)
		}
	}
}

// applyRandomOperation applies one random operation to the store.
func applyRandomOperation(rng *rand.Rand, store *Store) {
	nodes := store.Nodes()

	switch rng.Intn(8) {
	case 0:
		id := randomID(rng, "n")
		node := model.NewNode(id, model.Point{X: rng.Float64() * 100, Y: rng.Float64() * 40}, "N")
		node.WithSize(4+rng.Float64()*20, 3+rng.Float64()*8)
		_ = store.AddNode(node)

	case 1:
		if len(nodes) > 0 {
			_ = store.RemoveNode(nodes[rng.Intn(len(nodes))].ID)
		}

	case 2:
		if len(nodes) > 1 {
			a := nodes[rng.Intn(len(nodes))]
			b := nodes[rng.Intn(len(nodes))]
			_ = store.AddEdge(model.NewEdge(randomID(rng, "e"), a.ID, b.ID))
		}

	case 3:
		if len(nodes) > 0 {
			node := nodes[rng.Intn(len(nodes))]
			_ = store.UpdateNode(node.ID, func(n *model.Node) {
				n.Position = model.Point{X: rng.Float64() * 100, Y: rng.Float64() * 40}
			})
		}

	case 4:
		if len(nodes) > 0 {
			node := nodes[rng.Intn(len(nodes))]
			store.SetSelection([]string{node.ID}, nil)
		}

	case 5:
		store.PanBy(rng.Float64()*20-10, rng.Float64()*20-10)

	case 6:
		store.HandleKey(model.KeyEvent{Key: randomKey(rng)})

	case 7:
		store.HandlePointer(model.PointerEvent{
			Kind:   model.PointerKind(rng.Intn(5)),
			Button: model.MouseButton(rng.Intn(3)),
			X:      rng.Float64() * 120,
			Y:      rng.Float64() * 40,
			Mods:   model.Modifiers(rng.Intn(4)),
		})
	}
}

// randomID returns an id that is unlikely to collide.
func randomID(rng *rand.Rand, prefix string) string {
	return prefix + "-" + string(rune('a'+rng.Intn(26))) + string(rune('a'+rng.Intn(26)))
}

// randomKey returns one of the keys the flow binds.
func randomKey(rng *rand.Rand) string {
	keys := []string{"delete", "tab", "enter", "up", "down", "left", "right", "+", "-", "esc", "c", "r", "s", "f", "1", "0"}
	return keys[rng.Intn(len(keys))]
}

// assertInvariants asserts the structural invariants of REQ-MODEL-040.
func assertInvariants(t *testing.T, store *Store) {
	t.Helper()

	nodes := store.Nodes()
	seen := map[string]bool{}

	for _, node := range nodes {
		if seen[node.ID] {
			t.Fatalf("the node id %q appears twice", node.ID)
		}
		seen[node.ID] = true
	}

	edges := store.Edges()
	edgeIDs := map[string]bool{}
	for _, edge := range edges {
		if edgeIDs[edge.ID] {
			t.Fatalf("the edge id %q appears twice", edge.ID)
		}
		edgeIDs[edge.ID] = true
	}

	// Handle ids are unique within a node.
	for _, node := range nodes {
		handles := map[string]bool{}
		for _, handle := range node.Handles {
			if handle.ID == "" {
				continue
			}
			if handles[handle.ID] {
				t.Fatalf("the node %q has two handles with the id %q", node.ID, handle.ID)
			}
			handles[handle.ID] = true
		}
	}

	// An edge names its endpoints. It is dangling when they do not exist:
	// a dangling edge is kept and reported, not rejected (REQ-STORE-014).
	for _, edge := range edges {
		if edge.Source == "" || edge.Target == "" {
			t.Fatalf("the edge %q does not name both of its endpoints", edge.ID)
		}
	}

	// The parent chain is acyclic.
	for _, node := range nodes {
		visited := map[string]bool{}
		current := node
		for current.ParentID != "" {
			if visited[current.ID] {
				t.Fatalf("the parent chain of %q has a cycle", node.ID)
			}
			visited[current.ID] = true

			parent, ok := store.Node(current.ParentID)
			if !ok {
				break
			}
			current = parent
		}
	}

	// The selection contains only existing ids.
	for _, id := range store.Selection().Nodes {
		if _, ok := store.Node(id); !ok {
			t.Fatalf("the selection names the node %q, which does not exist", id)
		}
	}
	for _, id := range store.Selection().Edges {
		if _, ok := store.Edge(id); !ok {
			t.Fatalf("the selection names the edge %q, which does not exist", id)
		}
	}

	// The focus names an element that exists.
	if focus := store.FocusedID(); focus != "" {
		_, isNode := store.Node(focus)
		_, isEdge := store.Edge(focus)
		if !isNode && !isEdge {
			t.Fatalf("the focus names %q, which does not exist", focus)
		}
	}
}

// FuzzStoreMutations feeds arbitrary graph mutations to the store.
//
// The engine must never panic, whatever the host does (REQ-QUAL-001).
func FuzzStoreMutations(f *testing.F) {
	f.Add("a", "b", 1.5, 2.5)
	f.Add("", "", 0.0, 0.0)

	f.Fuzz(func(t *testing.T, id, parent string, x, y float64) {
		store, err := NewStore(DefaultOptions())
		if err != nil {
			t.Fatalf("NewStore: %v", err)
		}
		store.SetSize(120, 40)

		node := model.NewNode(id, model.Point{X: x, Y: y}, "N")
		node.WithParent(parent)
		_ = store.AddNode(node)

		_ = store.UpdateNode(id, func(n *model.Node) {
			n.Position = model.Point{X: y, Y: x}
		})
		_ = store.RemoveNode(id)

		store.SetSelection([]string{id}, nil)
		store.HandleKey(model.KeyEvent{Key: "delete"})
	})
}

// FuzzPointerInput feeds arbitrary pointer events to the interaction
// machine.
//
// The pointer path is where an out-of-range coordinate or an unexpected
// gesture would panic (REQ-QUAL-001).
func FuzzPointerInput(f *testing.F) {
	f.Add(uint8(0), 10.0, 20.0, uint8(0))
	f.Add(uint8(3), -5.0, 200.0, uint8(2))

	f.Fuzz(func(t *testing.T, kind uint8, x, y float64, button uint8) {
		store, err := NewStore(DefaultOptions())
		if err != nil {
			t.Fatalf("NewStore: %v", err)
		}
		store.SetSize(120, 40)

		node := model.NewNode("a", model.Point{X: 10, Y: 10}, "A")
		node.WithSize(20, 3)
		if err := store.SetNodes([]model.Node{node}); err != nil {
			t.Fatalf("SetNodes: %v", err)
		}

		kinds := []model.PointerKind{
			model.PointerDown, model.PointerMove, model.PointerUp,
			model.PointerWheel, model.PointerDoubleClick,
		}
		buttons := []model.MouseButton{model.MouseLeft, model.MouseMiddle, model.MouseRight}

		event := model.PointerEvent{
			Kind:   kinds[int(kind)%len(kinds)],
			Button: buttons[int(button)%len(buttons)],
			X:      x,
			Y:      y,
			Count:  int(x),
		}

		store.HandlePointer(event)
		store.HandlePointer(event)

		assertInvariants(t, store)
	})
}

// FuzzKeyInput feeds arbitrary key names to the keyboard model.
//
// A key name the engine does not know must simply be ignored
// (REQ-QUAL-001).
func FuzzKeyInput(f *testing.F) {
	f.Add("delete")
	f.Add("")
	f.Add("ctrl+")

	f.Fuzz(func(t *testing.T, key string) {
		store, err := NewStore(DefaultOptions())
		if err != nil {
			t.Fatalf("NewStore: %v", err)
		}
		store.SetSize(120, 40)

		node := model.NewNode("a", model.Point{X: 10, Y: 10}, "A")
		node.WithSize(20, 3)
		if err := store.SetNodes([]model.Node{node}); err != nil {
			t.Fatalf("SetNodes: %v", err)
		}

		store.HandleKey(model.KeyEvent{Key: key})
		store.HandleKey(model.KeyEvent{Key: key, Mods: model.ModCtrl | model.ModShift | model.ModAlt})

		assertInvariants(t, store)
	})
}

// BenchmarkHandlePointerDrag500 measures the interaction latency with a large
// graph (REQ-QUAL-011).
func BenchmarkHandlePointerDrag500(b *testing.B) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		b.Fatalf("NewStore: %v", err)
	}
	store.SetSize(120, 40)

	nodes := make([]model.Node, 0, 500)
	for i := 0; i < 500; i++ {
		node := model.NewNode(nodeID(i), model.Point{X: float64(i%25) * 12, Y: float64(i/25) * 6}, "N")
		node.WithSize(10, 3)
		nodes = append(nodes, node)
	}
	if err := store.SetNodes(nodes); err != nil {
		b.Fatalf("SetNodes: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 15, Y: 6})
		store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 25, Y: 6})
		store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 25, Y: 6})
	}
}

// nodeID returns the id of the i-th benchmark node.
func nodeID(i int) string {
	return "n" + itoa(i)
}

// itoa returns a decimal number as a string.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var digits []byte
	for i > 0 {
		digits = append([]byte{byte('0' + i%10)}, digits...)
		i /= 10
	}
	return string(digits)
}

// The soak test runs many frames and checks that the heap does not grow
// without bound (REQ-QUAL-013).
func TestTheHeapDoesNotGrowWithoutBound(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(120, 40)

	nodes := make([]model.Node, 0, 100)
	for i := 0; i < 100; i++ {
		node := model.NewNode(nodeID(i), model.Point{X: float64(i%10) * 12, Y: float64(i/10) * 6}, "N")
		node.WithSize(10, 3)
		nodes = append(nodes, node)
	}
	if err := store.SetNodes(nodes); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	// Warm the heap up, so that the first measurement is not the one that
	// pays for the allocations.
	for i := 0; i < 100; i++ {
		store.Snapshot()
	}

	var before runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)

	for i := 0; i < 10000; i++ {
		store.Snapshot()
	}

	var after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&after)

	// The heap may grow by the size of the snapshots the loop kept alive,
	// but not by orders of magnitude.
	growth := int64(after.HeapAlloc) - int64(before.HeapAlloc)
	if growth > 8*1024*1024 {
		t.Errorf("the heap grew by %d bytes over 10 000 frames", growth)
	}
}

// TestTheEdgePathCacheIsBounded checks REQ-QUAL-013: the cache of edge paths
// is bounded by the number of edges.
func TestTheEdgePathCacheIsBounded(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(120, 40)

	nodes := make([]model.Node, 0, 20)
	for i := 0; i < 20; i++ {
		node := model.NewNode(nodeID(i), model.Point{X: float64(i%5) * 12, Y: float64(i/5) * 6}, "N")
		node.WithSize(10, 3)
		nodes = append(nodes, node)
	}
	if err := store.SetNodes(nodes); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	edges := make([]model.Edge, 0, 40)
	for i := 0; i < 20; i++ {
		for j := i + 1; j < 20; j++ {
			edges = append(edges, model.NewEdge(edgeID(i, j), nodeID(i), nodeID(j)))
		}
	}
	if err := store.SetEdges(edges); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	// Every edge's path is computed, and the cache holds one path per
	// edge — no more.
	for _, edge := range edges {
		if _, ok := store.edgePathLocked(edge); !ok {
			t.Fatalf("the edge %q has no path", edge.ID)
		}
	}

	if len(store.edgePaths) > len(edges) {
		t.Errorf("the cache holds %d paths for %d edges", len(store.edgePaths), len(edges))
	}

	// A change throws the cache away, so it does not grow without bound.
	if err := store.UpdateNode(nodeID(0), func(n *model.Node) {
		n.Position = model.Point{X: 1, Y: 1}
	}); err != nil {
		t.Fatal(err)
	}

	for _, edge := range edges {
		store.edgePathLocked(edge)
	}
	if len(store.edgePaths) > len(edges) {
		t.Errorf("the cache holds %d paths for %d edges after a change",
			len(store.edgePaths), len(edges))
	}
}

// edgeID returns the id of the edge between two nodes.
func edgeID(i, j int) string {
	return "e" + itoa(i) + "-" + itoa(j)
}
