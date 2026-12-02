package model

import "slices"

// Selection is the set of selected node and edge ids.
type Selection struct {
	// Nodes are the ids of the selected nodes.
	Nodes []string

	// Edges are the ids of the selected edges.
	Edges []string
}

// HasNode reports whether the node is selected.
func (s Selection) HasNode(id string) bool {
	return slices.Contains(s.Nodes, id)
}

// HasEdge reports whether the edge is selected.
func (s Selection) HasEdge(id string) bool {
	return slices.Contains(s.Edges, id)
}

// Empty reports whether nothing is selected.
func (s Selection) Empty() bool {
	return len(s.Nodes) == 0 && len(s.Edges) == 0
}

// Len returns the total number of selected elements.
func (s Selection) Len() int {
	return len(s.Nodes) + len(s.Edges)
}

// Copy returns a copy of the selection that owns its own slices.
//
// The selection is handed out to hosts, and a host must not be able to
// change the store's selection through it (REQ-STORE-002).
func (s Selection) Copy() Selection {
	return Selection{
		Nodes: append([]string(nil), s.Nodes...),
		Edges: append([]string(nil), s.Edges...),
	}
}
