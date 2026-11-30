package core

import "math"

// drag.go — dragging nodes.
//
// A drag begins with a press on a node. The node is selected first, so that
// pressing a node that is already part of a selection drags the whole
// selection. The drag only becomes visible once the pointer has moved past
// the drag threshold.

// nodePressLocked handles a press on a node: it updates the selection and
// starts a drag.
//
// The caller holds the lock.
func (s *Store) nodePressLocked(target hit, ev PointerEvent, d *deferred) bool {
	node, ok := s.nodes[target.nodeID]
	if !ok {
		return false
	}

	if s.opts.Interaction.ElementsSelectable && node.IsSelectable(true) {
		s.applyNodeSelectionLocked(node.ID, ev)
	}

	if !node.IsDraggable(s.opts.Nodes.Draggable) {
		return false
	}

	// Drag every selected node, or just this one if it is not selected.
	dragging := map[string]Point{}
	for _, id := range s.selection.Nodes {
		if selected, ok := s.nodes[id]; ok {
			dragging[id] = selected.Position
		}
	}
	if _, ok := dragging[node.ID]; !ok {
		dragging[node.ID] = node.Position
	}

	ids := make([]string, 0, len(dragging))
	for id := range dragging {
		ids = append(ids, id)
	}
	sortStrings(ids)

	s.state = interactionState{
		gesture: Gesture{
			Kind:   GestureDragNodes,
			Nodes:  ids,
			NodeID: node.ID,
		},
		dragAnchor:  s.viewport.Unproject(Point{X: ev.X, Y: ev.Y}),
		dragStart:   dragging,
		dragPrimary: node.ID,
	}

	for id := range dragging {
		if n, ok := s.nodes[id]; ok {
			n.Dragging = true
			s.pending.NodeChanges = append(s.pending.NodeChanges, Change{Kind: ChangeUpdate, ID: id, Node: n})
		}
	}

	return true
}

// applyNodeSelectionLocked updates the selection for a click on a node.
//
// The caller holds the lock.
func (s *Store) applyNodeSelectionLocked(id string, ev PointerEvent) {
	selected := s.selection.HasNode(id)

	switch {
	case s.modifierHeldLocked(ev, s.opts.Interaction.KeyMap.MultiSelect):
		// Toggle the node's membership.
		if selected {
			s.setSelectionLocked(remove(s.selection.Nodes, id), s.selection.Edges)
		} else {
			s.setSelectionLocked(append(s.selection.Nodes, id), s.selection.Edges)
		}
	case s.modifierHeldLocked(ev, s.opts.Interaction.KeyMap.SelectionBox):
		// Add the node, keeping the rest of the selection.
		if !selected {
			s.setSelectionLocked(append(s.selection.Nodes, id), s.selection.Edges)
		}
	default:
		if !selected {
			s.setSelectionLocked([]string{id}, nil)
		}
	}
}

// dragMoveLocked moves the dragged nodes.
//
// The caller holds the lock.
func (s *Store) dragMoveLocked(ev PointerEvent, d *deferred) {
	flow := s.viewport.Unproject(Point{X: ev.X, Y: ev.Y})
	delta := flow.Sub(s.state.dragAnchor.X, s.state.dragAnchor.Y)

	if !s.state.dragActive {
		// The threshold is measured in screen cells.
		screen := s.viewport.Project(flow)
		if screen.Distance(s.viewport.Project(s.state.dragAnchor)) < s.opts.Interaction.NodeDragThreshold {
			return
		}
		s.state.dragActive = true

		if node, ok := s.nodes[s.state.dragPrimary]; ok {
			snapshot := *node
			d.add(func() {
				if handler := s.opts.Events.OnNodeDragStart; handler != nil {
					handler(snapshot, ev)
				}
			})
		}
	}

	// Move the primary node first: it decides the delta the rest follow, so
	// that snapping and the extent apply to the node under the pointer.
	primary := s.state.dragPrimary
	origin, ok := s.state.dragStart[primary]
	if !ok {
		return
	}

	target := origin.Add(delta.X, delta.Y)
	target = s.snapPositionLocked(target)
	target = s.clampPositionLocked(primary, target)
	adjusted := target.Sub(origin.X, origin.Y)

	for id := range s.state.dragStart {
		node, ok := s.nodes[id]
		if !ok {
			continue
		}

		start := s.state.dragStart[id]
		position := start.Add(adjusted.X, adjusted.Y)
		if id != primary {
			position = s.clampPositionLocked(id, position)
		}
		if node.Position == position {
			continue
		}

		node.Position = position
		s.pending.NodeChanges = append(s.pending.NodeChanges, Change{
			Kind:     ChangePosition,
			ID:       id,
			Position: &position,
			Node:     node,
		})
		s.revision++

		snapshot := *node
		d.add(func() {
			if handler := s.opts.Events.OnNodeDrag; handler != nil {
				handler(snapshot, ev)
			}
		})
	}
}

// dragEndLocked finishes a drag.
//
// The caller holds the lock.
func (s *Store) dragEndLocked(ev PointerEvent, d *deferred) {
	primary := s.state.dragPrimary

	for id := range s.state.dragStart {
		node, ok := s.nodes[id]
		if !ok {
			continue
		}
		node.Dragging = false
		s.pending.NodeChanges = append(s.pending.NodeChanges, Change{Kind: ChangeUpdate, ID: id, Node: node})
	}

	if s.state.dragActive {
		if node, ok := s.nodes[primary]; ok {
			snapshot := *node
			d.add(func() {
				if handler := s.opts.Events.OnNodeDragStop; handler != nil {
					handler(snapshot, ev)
				}
			})
		}
	}

	s.endGestureLocked()
}

// snapPositionLocked snaps a position to the grid, if one is configured.
//
// The caller holds the lock.
func (s *Store) snapPositionLocked(p Point) Point {
	grid := s.opts.Viewport.SnapGrid
	if grid == nil {
		return p
	}

	x, y := p.X, p.Y
	if grid.X > 0 {
		x = math.Round(p.X/grid.X) * grid.X
	}
	if grid.Y > 0 {
		y = math.Round(p.Y/grid.Y) * grid.Y
	}
	return Point{X: x, Y: y}
}

// clampPositionLocked constrains a position to the node's extent.
//
// The caller holds the lock.
func (s *Store) clampPositionLocked(id string, position Point) Point {
	node, ok := s.nodes[id]
	if !ok {
		return position
	}
	if node.Extent == nil {
		return position
	}

	size := node.EffectiveSize()

	if node.Extent.Parent {
		parent, ok := s.nodes[node.ParentID]
		if !ok {
			return position
		}
		bounds := parent.Bounds()
		return Point{
			X: clampFloat(position.X, bounds.X, bounds.X+bounds.Width-size.Width),
			Y: clampFloat(position.Y, bounds.Y, bounds.Y+bounds.Height-size.Height),
		}
	}

	return Point{
		X: clampFloat(position.X, node.Extent.MinX, node.Extent.MaxX-size.Width),
		Y: clampFloat(position.Y, node.Extent.MinY, node.Extent.MaxY-size.Height),
	}
}
