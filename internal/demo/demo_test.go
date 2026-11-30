package demo_test

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/internal/demo"
)

func TestGraphIsWellFormed(t *testing.T) {
	nodes, edges, err := demo.Graph()
	if err != nil {
		t.Fatalf("Graph: %v", err)
	}

	ids := make(map[string]bool, len(nodes))
	for _, n := range nodes {
		if n.ID == "" {
			t.Error("a node has no id")
		}
		if ids[n.ID] {
			t.Errorf("duplicate node id %q", n.ID)
		}
		ids[n.ID] = true
	}

	edgeIDs := make(map[string]bool, len(edges))
	for _, e := range edges {
		if e.ID == "" {
			t.Error("an edge has no id")
		}
		if edgeIDs[e.ID] {
			t.Errorf("duplicate edge id %q", e.ID)
		}
		edgeIDs[e.ID] = true

		if !ids[e.Source] {
			t.Errorf("edge %q has an unknown source %q", e.ID, e.Source)
		}
		if !ids[e.Target] {
			t.Errorf("edge %q has an unknown target %q", e.ID, e.Target)
		}
	}
}

func TestGraphIsTheSameEveryTime(t *testing.T) {
	first, _, err := demo.Graph()
	if err != nil {
		t.Fatalf("Graph: %v", err)
	}
	second, _, err := demo.Graph()
	if err != nil {
		t.Fatalf("Graph: %v", err)
	}

	if len(first) != len(second) {
		t.Fatalf("got %d nodes, want %d", len(second), len(first))
	}
	for i := range first {
		if first[i].ID != second[i].ID || first[i].Position != second[i].Position {
			t.Errorf("node %d differs between runs: %+v and %+v", i, first[i], second[i])
		}
	}
}

func TestNewStore(t *testing.T) {
	store, err := demo.NewStore()
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	if len(store.Nodes()) == 0 {
		t.Error("the store has no nodes")
	}
	if len(store.Edges()) == 0 {
		t.Error("the store has no edges")
	}
}
