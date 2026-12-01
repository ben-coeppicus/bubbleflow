package core

// layout.go — the layout extension point.
//
// The library does not lay graphs out: that is a solved problem with several
// good answers, and every one of them needs the whole graph and produces
// positions the user may not want (REQ-OUT-001).
//
// What the library does provide is the seam: a layout is a function from the
// graph to a new set of positions, and the host decides when to run it.

// Layout computes new positions for a graph.
//
// It is the documented substitute for a built-in layout engine: a host that
// wants one plugs it in here.
type Layout interface {
	// Layout returns the nodes with their new positions.
	Layout(nodes []Node, edges []Edge) ([]Node, error)
}

// LayoutFunc is a function that implements [Layout].
type LayoutFunc func(nodes []Node, edges []Edge) ([]Node, error)

// Layout implements [Layout].
func (f LayoutFunc) Layout(nodes []Node, edges []Edge) ([]Node, error) {
	return f(nodes, edges)
}

// ApplyLayout runs a layout over the store's nodes and edges and moves the
// nodes to their new positions.
//
// It is the store's side of the [Layout] seam: the host supplies the layout,
// and the store applies the result.
func (s *Store) ApplyLayout(layout Layout) error {
	if layout == nil {
		return nil
	}

	s.mu.RLock()
	nodes := s.nodesLocked()
	edges := s.Edges()
	s.mu.RUnlock()

	laid, err := layout.Layout(nodes, edges)
	if err != nil {
		return err
	}

	s.mu.Lock()
	for i := range laid {
		node, ok := s.nodes[laid[i].ID]
		if !ok {
			continue
		}
		node.Position = laid[i].Position
		s.pending.NodeChanges = append(s.pending.NodeChanges, Change{
			Kind:     ChangePosition,
			ID:       node.ID,
			Position: &node.Position,
			Node:     node,
		})
	}
	s.revision++
	s.resolveAbsoluteLocked()
	s.mu.Unlock()

	s.finish()
	return nil
}
