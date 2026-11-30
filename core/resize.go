package core

import "math"

// resize.go — resizing nodes.
//
// A resize begins with a press on one of the focused node's corners. The size
// changes in whole cells, because a cell is the atomic unit of a terminal
// layout.

// resizeStartLocked begins a resize.
//
// The caller holds the lock.
func (s *Store) resizeStartLocked(target hit, ev PointerEvent) bool {
	node, ok := s.nodes[target.nodeID]
	if !ok {
		return false
	}

	s.state = interactionState{
		gesture: Gesture{
			Kind:   GestureResize,
			NodeID: node.ID,
		},
		resizeNode:   node.ID,
		resizeCorner: target.corner,
		resizeStart:  node.EffectiveSize(),
		resizeAnchor: s.viewport.Unproject(Point{X: ev.X, Y: ev.Y}),
	}

	return true
}

// resizeMoveLocked resizes the node.
//
// The caller holds the lock.
func (s *Store) resizeMoveLocked(ev PointerEvent, d *deferred) {
	node, ok := s.nodes[s.state.resizeNode]
	if !ok {
		return
	}

	flow := s.viewport.Unproject(Point{X: ev.X, Y: ev.Y})
	deltaX := flow.X - s.state.resizeAnchor.X
	deltaY := flow.Y - s.state.resizeAnchor.Y

	// Alt halves the step, for a fine resize.
	if ev.Mods.Has(ModAlt) {
		deltaX = math.Round(deltaX*2) / 2
		deltaY = math.Round(deltaY*2) / 2
	}

	width := s.state.resizeStart.Width
	height := s.state.resizeStart.Height

	switch s.state.resizeCorner {
	case PositionTop:
		height -= deltaY
	case PositionBottom:
		height += deltaY
	}

	// The corner is horizontal, so the width follows the pointer's x.
	width += deltaX

	// Shift constrains the aspect ratio.
	if ev.Mods.Has(ModShift) && s.state.resizeStart.Height > 0 {
		ratio := s.state.resizeStart.Width / s.state.resizeStart.Height
		height = width / ratio
	}

	size := Dimensions{
		Width:  clampFloat(width, 2, math.Inf(1)),
		Height: clampFloat(height, 2, math.Inf(1)),
	}

	if size == s.state.resizeStart {
		return
	}

	node.Width = size.Width
	node.Height = size.Height
	s.pending.NodeChanges = append(s.pending.NodeChanges, Change{
		Kind:       ChangeDimensions,
		ID:         node.ID,
		Dimensions: &size,
		Node:       node,
	})
	s.revision++
}

// resizeEndLocked finishes a resize.
//
// The caller holds the lock.
func (s *Store) resizeEndLocked(ev PointerEvent, d *deferred) {
	node, ok := s.nodes[s.state.resizeNode]
	if ok {
		node.Resizing = false
	}
	s.endGestureLocked()
}
