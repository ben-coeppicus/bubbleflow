package engine

import (
	"sync"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	return store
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

func TestStoreSnapshotIsACopy(t *testing.T) {
	store := newTestStore(t)
	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))

	snapshot := store.Snapshot()
	nodes := snapshot.Nodes()
	nodes[0].Label = "Mutated"

	fresh := store.Snapshot()
	if fresh.Nodes()[0].Label != "A" {
		t.Error("mutating the snapshot must not affect the store")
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

func ids(nodes []model.Node) []string {
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, n.ID)
	}
	return out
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
