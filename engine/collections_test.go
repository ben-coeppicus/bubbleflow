package engine

import (
	"errors"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// collections_test.go — the node and edge collections: setting them, their order and their removal.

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

func TestStoreReportsDanglingEdges(t *testing.T) {
	store := newTestStore(t)

	var reported []string
	store.OnError(func(id, message string) { reported = append(reported, id) })

	_ = store.AddEdge(model.NewEdge("e", "missing", "also-missing"))

	if len(reported) != 1 || reported[0] != "e" {
		t.Errorf("expected the dangling edge to be reported, got %v", reported)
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
