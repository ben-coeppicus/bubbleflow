package model

import "fmt"

// GetIncomers returns the edges that end at the given node.
func GetIncomers(nodeID string, edges []Edge) []Edge {
	var incomers []Edge
	for _, e := range edges {
		if e.Target == nodeID {
			incomers = append(incomers, e)
		}
	}
	return incomers
}

// GetOutgoers returns the edges that start at the given node.
func GetOutgoers(nodeID string, edges []Edge) []Edge {
	var outgoers []Edge
	for _, e := range edges {
		if e.Source == nodeID {
			outgoers = append(outgoers, e)
		}
	}
	return outgoers
}

// GetConnectedEdges returns every edge that touches the given node.
func GetConnectedEdges(nodeID string, edges []Edge) []Edge {
	var connected []Edge
	for _, e := range edges {
		if e.Source == nodeID || e.Target == nodeID {
			connected = append(connected, e)
		}
	}
	return connected
}

// AddEdge appends an edge to a collection.
//
// It returns the new collection and whether the edge was added. The edge is
// not added when it has no endpoints, or when an edge with the same endpoints
// and handles already exists.
//
// When the edge has no id, one is generated from its endpoints.
func AddEdge(edge Edge, edges []Edge) ([]Edge, bool) {
	if edge.Source == "" || edge.Target == "" {
		return edges, false
	}

	if edge.ID == "" {
		edge.ID = EdgeID(edge)
	}

	for _, existing := range edges {
		if existing.Source == edge.Source &&
			existing.Target == edge.Target &&
			sameHandle(existing.SourceHandleID, edge.SourceHandleID) &&
			sameHandle(existing.TargetHandleID, edge.TargetHandleID) {
			return edges, false
		}
	}

	return append(edges, edge), true
}

// EdgeID returns the generated id of an edge. It is derived from the
// endpoints and the handles, so the same logical edge always gets the same
// id.
func EdgeID(edge Edge) string {
	sourceHandle := ""
	if edge.SourceHandleID != nil {
		sourceHandle = *edge.SourceHandleID
	}
	targetHandle := ""
	if edge.TargetHandleID != nil {
		targetHandle = *edge.TargetHandleID
	}
	return fmt.Sprintf("%s:%s-%s:%s", edge.Source, sourceHandle, edge.Target, targetHandle)
}

func sameHandle(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}
