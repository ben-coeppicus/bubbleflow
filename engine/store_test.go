package engine

import (
	"sync"
	"testing"
	"time"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// store_test.go — the store: the change stream, the batching, the focus and the revision.
//
// The store is unit-tested here: it is driven with values, never through a
// terminal (REQ-QUAL-020).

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

// TestAPanicInsideABatchKeepsTheEarlierChanges checks REQ-STORE-004b.
func TestAPanicInsideABatchKeepsTheEarlierChanges(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	published := make(chan model.ChangeSet, 4)
	store.OnChange(func(changes model.ChangeSet) {
		published <- changes
	})

	func() {
		defer func() {
			_ = recover()
		}()

		store.Batch(func() {
			_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))
			panic("the host panicked mid-batch")
		})
	}()

	// The mutation before the panic survives.
	if nodes := store.Nodes(); len(nodes) != 1 {
		t.Errorf("the node is %v, want it to survive the panic", nodes)
	}

	// And it was published.
	select {
	case changes := <-published:
		if len(changes.NodeChanges) == 0 {
			t.Error("the change set is empty")
		}
	case <-time.After(2 * time.Second):
		t.Error("the change was not published")
	}
}
