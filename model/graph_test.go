package model

import (
	"testing"
)

// graph_test.go — the edge queries and the edge ids.

func TestAddEdgeGeneratesAnID(t *testing.T) {
	edges, ok := AddEdge(Edge{Source: "a", Target: "b"}, nil)
	if !ok {
		t.Fatal("the edge should have been added")
	}
	if edges[0].ID == "" {
		t.Error("the edge should have an id")
	}
}

func TestAddEdgeRejectsDuplicates(t *testing.T) {
	edges, _ := AddEdge(Edge{ID: "e1", Source: "a", Target: "b"}, nil)

	edges, ok := AddEdge(Edge{ID: "e2", Source: "a", Target: "b"}, edges)
	if ok {
		t.Error("a duplicate edge should not be added")
	}
	if len(edges) != 1 {
		t.Errorf("expected 1 edge, got %d", len(edges))
	}
}

func TestAddEdgeRejectsEmptyEndpoints(t *testing.T) {
	edges, ok := AddEdge(Edge{Source: "a"}, nil)
	if ok {
		t.Error("an edge with no target should not be added")
	}
	if len(edges) != 0 {
		t.Errorf("expected no edges, got %d", len(edges))
	}
}

func TestGraphQueries(t *testing.T) {
	edges := []Edge{
		{ID: "1", Source: "a", Target: "b"},
		{ID: "2", Source: "b", Target: "c"},
		{ID: "3", Source: "c", Target: "a"},
	}

	if got := len(GetIncomers("b", edges)); got != 1 {
		t.Errorf("incomers = %d, want 1", got)
	}
	if got := len(GetOutgoers("b", edges)); got != 1 {
		t.Errorf("outgoers = %d, want 1", got)
	}
	if got := len(GetConnectedEdges("b", edges)); got != 2 {
		t.Errorf("connected = %d, want 2", got)
	}
}
