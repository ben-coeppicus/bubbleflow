package core

// Selection is the set of selected node and edge ids.
type Selection struct {
	// Nodes are the ids of the selected nodes.
	Nodes []string

	// Edges are the ids of the selected edges.
	Edges []string
}

// HasNode reports whether the node is selected.
func (s Selection) HasNode(id string) bool {
	return contains(s.Nodes, id)
}

// HasEdge reports whether the edge is selected.
func (s Selection) HasEdge(id string) bool {
	return contains(s.Edges, id)
}

// Empty reports whether nothing is selected.
func (s Selection) Empty() bool {
	return len(s.Nodes) == 0 && len(s.Edges) == 0
}

// Len returns the total number of selected elements.
func (s Selection) Len() int {
	return len(s.Nodes) + len(s.Edges)
}

func contains(ids []string, id string) bool {
	for _, candidate := range ids {
		if candidate == id {
			return true
		}
	}
	return false
}
