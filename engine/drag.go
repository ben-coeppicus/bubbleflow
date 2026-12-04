package engine

import (
	"math"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// drag.go — dragging nodes.
//
// A drag begins with a press on a node. The node is selected first, so that
// pressing a node that is already part of a selection drags the whole
// selection. The drag only becomes visible once the pointer has moved past
// the drag threshold.

// nodePressLocked handles a press on a node: it updates the selection and
// starts a drag.
//
// The press selects the node, replacing the selection unless the additive or
// the toggle modifier is held (REQ-INPUT-020).
//
// The caller holds the lock.
func (s *Store) nodePressLocked(target hit, ev model.PointerEvent, d *deferred) bool {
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
	dragging := map[string]model.Point{}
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
		gesture: model.Gesture{
			Kind:   model.GestureDragNodes,
			Nodes:  ids,
			NodeID: node.ID,
		},
		dragAnchor:  s.viewport.Unproject(model.Point{X: ev.X, Y: ev.Y}),
		dragStart:   dragging,
		dragPrimary: node.ID,
	}

	for id := range dragging {
		if n, ok := s.nodes[id]; ok {
			n.Dragging = true
			s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{Kind: model.ChangeUpdate, ID: id, Node: n})
		}
	}

	return true
}

// dragHandleAllowsLocked reports whether a press on a node starts a drag.
//
// A node that names a drag handle is only draggable by that handle: the rest
// of the node belongs to the host (REQ-MODEL-021).
//
// The token is resolved against the node's own content — its label and its
// body lines — unless the host installs a lookup of its own, which is what a
// custom renderer needs (REQ-MODEL-021).
//
// The caller holds the lock.
func (s *Store) dragHandleAllowsLocked(node *model.Node, ev model.PointerEvent) bool {
	if node.DragHandle == "" {
		return true
	}

	lookup := s.opts.Interaction.DragHandleLookup
	if lookup == nil {
		lookup = defaultDragHandleLookup
	}

	token, ok := lookup(*node, model.Point{X: ev.X, Y: ev.Y})
	if !ok {
		// The pointer is not on any content, so it is not on the token.
		return false
	}
	return token == node.DragHandle
}

// NodeContentInset is how far a node's content starts from its box's corner,
// in cells: one cell for the border and one for the padding.
//
// It matches the default theme's [render.NodePadding]. A host whose theme
// uses a different padding installs its own DragHandleLookup.
const NodeContentInset = 2

// defaultDragHandleLookup resolves the content token at a screen position.
//
// The content is the node's label followed by its body lines, drawn inside
// the node's frame. The token is the word at that position, if any.
//
// This is the fallback for the built-in renderer; a custom renderer installs
// its own lookup (REQ-MODEL-021).
func defaultDragHandleLookup(node model.Node, screen model.Point) (string, bool) {
	lines := node.ContentLines()
	if len(lines) == 0 {
		return "", false
	}

	// The position of the node's box in screen space.
	bounds := node.Bounds()
	origin := model.Point{
		X: bounds.X + NodeContentInset,
		Y: bounds.Y + NodeContentInset,
	}

	// The row is the line the pointer is on, relative to the content.
	row := int(screen.Y - origin.Y)
	if row < 0 || row >= len(lines) {
		return "", false
	}

	column := int(screen.X - origin.X)
	if column < 0 {
		return "", false
	}

	return wordAt(lines[row], column)
}

// wordAt returns the word at the given column of a line.
//
// A word is a run of non-space characters.
func wordAt(line string, column int) (string, bool) {
	if column >= len(line) {
		return "", false
	}

	start := column
	for start > 0 && line[start-1] != ' ' {
		start--
	}
	end := column
	for end < len(line) && line[end] != ' ' {
		end++
	}

	if start == end {
		return "", false
	}
	return line[start:end], true
}

// applyNodeSelectionLocked updates the selection for a click on a node.
//
// The caller holds the lock.
func (s *Store) applyNodeSelectionLocked(id string, ev model.PointerEvent) {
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
		// A node that is already selected keeps the selection for now,
		// so that a drag moves the whole group (REQ-INPUT-022). A press
		// that turns out to be a click collapses it afterwards
		// (REQ-INPUT-020).
	}
}

// collapseSelectionLocked reduces the selection to a single node.
//
// It is called when a press on an already-selected node turns out to be a
// click rather than a drag: a plain click replaces the selection
// (REQ-INPUT-020), but a drag moves the whole group (REQ-INPUT-022).
//
// The caller holds the lock.
func (s *Store) collapseSelectionLocked(id string, ev model.PointerEvent) {
	if len(s.selection.Nodes) <= 1 {
		return
	}
	if !s.selection.HasNode(id) {
		return
	}
	// The additive and toggle modifiers keep the selection.
	if s.modifierHeldLocked(ev, s.opts.Interaction.KeyMap.SelectionBox) ||
		s.modifierHeldLocked(ev, s.opts.Interaction.KeyMap.MultiSelect) {
		return
	}
	s.setSelectionLocked([]string{id}, nil)
}

// dragMoveLocked moves the dragged nodes.
//
// The nodes move by the pointer's delta in flow space, so a drag of ten cells
// moves the node ten flow-space cells, scaled by the zoom (REQ-INPUT-021).
//
// The caller holds the lock.
func (s *Store) dragMoveLocked(ev model.PointerEvent, d *deferred) {
	flow := s.viewport.Unproject(model.Point{X: ev.X, Y: ev.Y})
	delta := flow.Sub(s.state.dragAnchor.X, s.state.dragAnchor.Y)

	if !s.state.dragActive {
		// The threshold is measured in screen cells. A movement *within*
		// the threshold is still a click, so the comparison is inclusive
		// (REQ-INPUT-023).
		screen := s.viewport.Project(flow)
		if screen.Distance(s.viewport.Project(s.state.dragAnchor)) <= s.opts.Interaction.NodeDragThreshold {
			return
		}
		s.state.dragActive = true

		if node, ok := s.nodes[s.state.dragPrimary]; ok {
			snapshot := node.Clone()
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
	if !ev.Mods.Has(model.ModAlt) {
		// The alt modifier suppresses the snap, for a precise placement
		// (REQ-INPUT-004, REQ-VIEW-052).
		target = s.snapPositionLocked(target)
	}
	// The snapping is applied before the extent clamp, so that the node
	// never ends up outside its extent (REQ-VIEW-051).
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
		s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{
			Kind:     model.ChangePosition,
			ID:       id,
			Position: &position,
			Node:     node,
		})
		s.revision++

		// A child that expands its parent grows the group around it
		// (REQ-SUB-020).
		s.expandParentLocked(id)

		snapshot := node.Clone()
		d.add(func() {
			if handler := s.opts.Events.OnNodeDrag; handler != nil {
				handler(snapshot, ev)
			}
		})
	}

	// The subtree moves with the group, because the children's positions
	// are relative (REQ-SUB-031). The resolution is refreshed so that the
	// absolute positions follow.
	s.resolveAbsoluteLocked()
}

// dragEndLocked finishes a drag.
//
// A press that never moved past the drag threshold was a click, not a drag:
// it reports the click to the host (REQ-EVENT-020).
//
// The caller holds the lock.
func (s *Store) dragEndLocked(ev model.PointerEvent, d *deferred) {
	primary := s.state.dragPrimary
	active := s.state.dragActive

	for id := range s.state.dragStart {
		node, ok := s.nodes[id]
		if !ok {
			continue
		}
		node.Dragging = false
		s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{Kind: model.ChangeUpdate, ID: id, Node: node})
	}

	if !active {
		// It was a click. A click on a node that was part of a larger
		// selection replaces the selection (REQ-INPUT-020).
		s.collapseSelectionLocked(primary, ev)

		if node, ok := s.nodes[primary]; ok {
			snapshot := node.Clone()
			d.add(func() {
				if handler := s.opts.Events.OnNodeClick; handler != nil {
					handler(snapshot, ev)
				}
			})
		}
	} else if node, ok := s.nodes[primary]; ok {
		snapshot := node.Clone()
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
// The grid is in flow-space cells, and a position snaps to the nearest cell
// of the grid (REQ-VIEW-050).
//
// The caller holds the lock.
func (s *Store) snapPositionLocked(p model.Point) model.Point {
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
	return model.Point{X: x, Y: y}
}

// clampPositionLocked constrains a position to the node's extent.
//
// The position is the node's own `Position`, which is relative to its parent
// when it has one. The extent is in flow space, so the position is converted
// to absolute, clamped there, and converted back.
//
// A dragged node is clamped so that its box stays within its own `Extent`
// and within `Options.NodeExtent` when one is set (REQ-INPUT-024).
//
// When the extent is narrower than the node, the extent wins and the node is
// placed at the extent's origin (REQ-MODEL-023).
//
// The caller holds the lock.
func (s *Store) clampPositionLocked(id string, position model.Point) model.Point {
	node, ok := s.nodes[id]
	if !ok {
		return position
	}
	if node.Extent == nil && s.opts.Interaction.NodeExtent == nil {
		return position
	}

	size := node.EffectiveSize()

	// The anchor sits inside the box by the origin's offset.
	ox := model.Clamp(node.Origin.X, 0, 1) * size.Width
	oy := model.Clamp(node.Origin.Y, 0, 1) * size.Height

	// The node's parent's anchor, which the node's position is measured from.
	base := model.Point{}
	if node.ParentID != "" {
		if parent, ok := s.nodes[node.ParentID]; ok {
			base = parent.Anchor()
		}
	}

	absolute := model.Point{X: base.X + position.X, Y: base.Y + position.Y}

	if node.Extent != nil {
		if node.Extent.Parent {
			parent, ok := s.nodes[node.ParentID]
			if !ok {
				return position
			}
			bounds := parent.Bounds()
			absolute.X = clampToSpan(absolute.X, bounds.X+ox, bounds.X+bounds.Width-size.Width+ox)
			absolute.Y = clampToSpan(absolute.Y, bounds.Y+oy, bounds.Y+bounds.Height-size.Height+oy)
		} else {
			absolute.X = clampToSpan(absolute.X, node.Extent.MinX+ox, node.Extent.MaxX-size.Width+ox)
			absolute.Y = clampToSpan(absolute.Y, node.Extent.MinY+oy, node.Extent.MaxY-size.Height+oy)
		}
	}

	// The flow-level extent narrows the node's own further.
	if flow := s.opts.Interaction.NodeExtent; flow != nil {
		absolute.X = clampToSpan(absolute.X, flow.MinX+ox, flow.MaxX-size.Width+ox)
		absolute.Y = clampToSpan(absolute.Y, flow.MinY+oy, flow.MaxY-size.Height+oy)
	}

	return model.Point{X: absolute.X - base.X, Y: absolute.Y - base.Y}
}

// clampToSpan clamps a value into the span [lo, hi].
//
// When the span is inverted — the extent is narrower than the node — the
// lower bound wins, so the node sits at the extent's origin rather than
// outside it (REQ-MODEL-023).
func clampToSpan(v, lo, hi float64) float64 {
	if hi < lo {
		return lo
	}
	return model.Clamp(v, lo, hi)
}
