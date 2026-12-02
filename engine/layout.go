package engine

import "github.com/ben-coeppicus/bubbleflow/model"

// layout.go — the layout extension point.
//
// The library does not lay graphs out: that is a solved problem with several
// good answers, and every one of them needs the whole graph and produces
// positions the user may not want (REQ-OUT-001).
//
// What the library does provide is the seam: a layout is a function from the
// graph to a new set of positions, and the host decides when to run it.
//
// The seam itself lives in the model; this file is the store's side of it.

// ApplyLayout runs a layout over the store's nodes and edges and moves the
// nodes to their new positions.
//
// It is the store's side of the [model.Layout] seam: the host supplies the
// layout, and the store applies the result.
func (s *Store) ApplyLayout(layout model.Layout) error {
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
		s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{
			Kind:     model.ChangePosition,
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
