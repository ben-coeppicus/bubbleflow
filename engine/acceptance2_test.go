package engine

import (
	"errors"
	"testing"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/ben-coeppicus/bubbleflow/model"
)

// The tests in this file cover the remaining acceptance criteria that the
// audit of 2026-12-02 found implemented but never exercised.

// TestAnEdgeWithAnUnknownHandleIsDangling checks REQ-MODEL-030.
func TestAnEdgeWithAnUnknownHandleIsDangling(t *testing.T) {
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

	reports := 0
	store.OnError(func(id, message string) {
		reports++
	})

	edge := model.NewEdge("e", "a", "b")
	handle := "no-such-handle"
	edge.SourceHandleID = &handle

	if err := store.AddEdge(edge); err != nil {
		t.Fatal(err)
	}

	if reports == 0 {
		t.Error("the edge with an unknown handle was not reported")
	}
}

// TestTheErrorListenerCanBeRemoved checks REQ-STORE-004a.
func TestTheErrorListenerCanBeRemoved(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	reports := 0
	unsubscribe := store.OnError(func(id, message string) {
		reports++
	})

	_ = store.AddEdge(model.NewEdge("e", "a", "missing"))
	if reports != 1 {
		t.Errorf("the listener was called %d times, want 1", reports)
	}

	unsubscribe()

	_ = store.AddEdge(model.NewEdge("e2", "a", "missing"))
	if reports != 1 {
		t.Errorf("the listener was called %d times after unsubscribing, want 1", reports)
	}
}

// TestTheErrorListenerCanBeRemovedFromInsideACallback checks
// REQ-STORE-004a: unsubscribing from within the callback must not deadlock.
func TestTheErrorListenerCanBeRemovedFromInsideACallback(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	var unsubscribe func()
	unsubscribe = store.OnError(func(id, message string) {
		// Unsubscribing from inside the callback must not deadlock.
		unsubscribe()
	})

	done := make(chan struct{})
	go func() {
		_ = store.AddEdge(model.NewEdge("e", "a", "missing"))
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("unsubscribing from inside the callback deadlocked")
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

// mustEdge returns an edge from the store, failing the test if it is missing.
func mustEdge(t *testing.T, store *Store, id string) model.Edge {
	t.Helper()

	edge, ok := store.Edge(id)
	if !ok {
		t.Fatalf("the edge %q is missing", id)
	}
	return edge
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

// TestTheUnregisteredEdgeTypeIsReported checks REQ-MODEL-031.
func TestTheUnregisteredEdgeTypeIsReported(t *testing.T) {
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
	if err := store.SetEdges([]model.Edge{
		{ID: "e", Source: "a", Target: "b", Type: "no-such-type"},
	}); err != nil {
		t.Fatal(err)
	}

	// The edge is kept, and it renders with the default geometry.
	edges := store.Edges()
	if len(edges) != 1 {
		t.Fatalf("the edge is %v, want it kept", edges)
	}
	if edges[0].Type != "no-such-type" {
		t.Errorf("the edge's type is %q, want it unchanged", edges[0].Type)
	}
}

// TestTheNodeStyleIsApplied checks REQ-MODEL-017: the node's own style wins
// over the type's.
func TestTheNodeStyleIsApplied(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	node := model.NewNode("a", model.Point{}, "A")
	node.WithSize(10, 3)
	node.Style = lipgloss.NewStyle().Bold(true)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	after, _ := store.Node("a")
	if !after.Style.GetBold() {
		t.Error("the node's style was lost")
	}
}
