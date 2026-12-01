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

	// A node with a drag handle is only draggable by that handle.
	if !s.dragHandleAllowsLocked(node, ev) {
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

// dragHandleAllowsLocked reports whether a press on a node starts a drag.
//
// A node that names a drag handle is only draggable by that handle: the rest
// of the node belongs to the host (REQ-MODEL-021).
//
// The caller holds the lock.
func (s *Store) dragHandleAllowsLocked(node *Node, ev PointerEvent) bool {
	if node.DragHandle == "" {
		return true
	}

	lookup := s.opts.Interaction.DragHandleLookup
	if lookup == nil {
		// Without a way to resolve the cell's content, the whole node is
		// draggable: the token may be anywhere.
		return true
	}

	token, ok := lookup(*node, Point{X: ev.X, Y: ev.Y})
	if !ok {
		return true
	}
	return token == node.DragHandle
}

// applyNodeSelectionLocked updates the selection for a click on a node.
//
// The caller holds the lock.
func (s *Store) applyNodeSelectionLocked(id string, ev PointerEvent) {
	selected := s.selection.HasNode(id)

	switch {
	case s.modifierHeldLocked(ev, s.opts.Interaction.KeyMap.SelectionBox):
		// The additive modifier adds the node, keeping the rest of the
		// selection. It never takes a node out.
		if !selected {
			s.setSelectionLocked(append(s.selection.Nodes, id), s.selection.Edges)
		}
	case s.modifierHeldLocked(ev, s.opts.Interaction.KeyMap.MultiSelect):
		// Toggle the node's membership.
		if selected {
			s.setSelectionLocked(remove(s.selection.Nodes, id), s.selection.Edges)
		} else {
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
	if !ev.Mods.Has(ModAlt) {
		// The alt modifier suppresses the snap, for a precise placement
		// (REQ-INPUT-004).
		target = s.snapPositionLocked(target)
	}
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

		// A child that expands its parent grows the group around it
		// (REQ-SUB-020).
		s.expandParentLocked(id)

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
// A press that never moved past the drag threshold was a click, not a drag:
// it reports the click to the host (REQ-EVENT-020).
//
// The caller holds the lock.
func (s *Store) dragEndLocked(ev PointerEvent, d *deferred) {
	primary := s.state.dragPrimary
	active := s.state.dragActive

	for id := range s.state.dragStart {
		node, ok := s.nodes[id]
		if !ok {
			continue
		}
		node.Dragging = false
		s.pending.NodeChanges = append(s.pending.NodeChanges, Change{Kind: ChangeUpdate, ID: id, Node: node})
	}

	if !active {
		// It was a click.
		if node, ok := s.nodes[primary]; ok {
			snapshot := *node
			d.add(func() {
				if handler := s.opts.Events.OnNodeClick; handler != nil {
					handler(snapshot, ev)
				}
			})
		}
	} else if node, ok := s.nodes[primary]; ok {
		snapshot := *node
		d.add(func() {
			if handler := s.opts.Events.OnNodeDragStop; handler != nil {
				handler(snapshot, ev)
			}
		})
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
// The position is the node's own `Position`, which is relative to its parent
// when it has one. The extent is in flow space, so the position is converted
// to absolute, clamped there, and converted back.
//
// The caller holds the lock.
func (s *Store) clampPositionLocked(id string, position Point) Point {
	node, ok := s.nodes[id]
	if !ok {
		return position
	}
	if node.Extent == nil && s.opts.Interaction.NodeExtent == nil {
		return position
	}

	size := node.EffectiveSize()

	// The anchor sits inside the box by the origin's offset.
	ox := clampFloat(node.Origin.X, 0, 1) * size.Width
	oy := clampFloat(node.Origin.Y, 0, 1) * size.Height

	// The node's parent's anchor, which the node's position is measured from.
	base := Point{}
	if node.ParentID != "" {
		if parent, ok := s.nodes[node.ParentID]; ok {
			base = parent.Anchor()
		}
	}

	absolute := Point{X: base.X + position.X, Y: base.Y + position.Y}

	if node.Extent != nil {
		if node.Extent.Parent {
			parent, ok := s.nodes[node.ParentID]
			if !ok {
				return position
			}
			bounds := parent.Bounds()
			absolute.X = clampFloat(absolute.X, bounds.X+ox, bounds.X+bounds.Width-size.Width+ox)
			absolute.Y = clampFloat(absolute.Y, bounds.Y+oy, bounds.Y+bounds.Height-size.Height+oy)
		} else {
			absolute.X = clampFloat(absolute.X, node.Extent.MinX+ox, node.Extent.MaxX-size.Width+ox)
			absolute.Y = clampFloat(absolute.Y, node.Extent.MinY+oy, node.Extent.MaxY-size.Height+oy)
		}
	}

	// The flow-level extent narrows the node's own further.
	if flow := s.opts.Interaction.NodeExtent; flow != nil {
		absolute.X = clampFloat(absolute.X, flow.MinX+ox, flow.MaxX-size.Width+ox)
		absolute.Y = clampFloat(absolute.Y, flow.MinY+oy, flow.MaxY-size.Height+oy)
	}

	return Point{X: absolute.X - base.X, Y: absolute.Y - base.Y}
}
