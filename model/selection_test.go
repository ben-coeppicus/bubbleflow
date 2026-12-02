package model

import (
	"testing"
)

// selection_test.go — the selection.

func TestSelection(t *testing.T) {
	s := Selection{Nodes: []string{"a", "b"}, Edges: []string{"e"}}

	if !s.HasNode("a") || s.HasNode("z") {
		t.Error("unexpected node membership")
	}
	if !s.HasEdge("e") || s.HasEdge("z") {
		t.Error("unexpected edge membership")
	}
	if s.Empty() {
		t.Error("a selection with elements is not empty")
	}
	if s.Len() != 3 {
		t.Errorf("Len = %d, want 3", s.Len())
	}
}
