package engine

import (
	"math"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// resize.go — resizing nodes.
//
// A resize begins with a press on one of the focused node's corners. The size
// changes in whole cells, because a cell is the atomic unit of a terminal
// layout.

// resizeStartLocked begins a resize.
//
// The caller holds the lock.
func (s *Store) resizeStartLocked(target hit, ev model.PointerEvent) bool {
	node, ok := s.nodes[target.nodeID]
	if !ok {
		return false
	}

	s.state = interactionState{
		gesture: model.Gesture{
			Kind:   model.GestureResize,
			NodeID: node.ID,
		},
		resizeNode:   node.ID,
		resizeCorner: target.corner,
		resizeStart:  node.EffectiveSize(),
		resizeAnchor: s.viewport.Unproject(model.Point{X: ev.X, Y: ev.Y}),
	}

	node.Resizing = true
	s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{Kind: model.ChangeUpdate, ID: node.ID, Node: node})

	return true
}

// resizeMoveLocked resizes the node.
//
// The size always changes in whole cells: a terminal cannot lay out a
// fraction of a cell (REQ-INPUT-101).
//
// The size never falls below the node's minimum width and height, which
// default to two cells — the frame alone (REQ-INPUT-102).
//
// The caller holds the lock.
func (s *Store) resizeMoveLocked(ev model.PointerEvent, d *deferred) {
	node, ok := s.nodes[s.state.resizeNode]
	if !ok {
		return
	}

	flow := s.viewport.Unproject(model.Point{X: ev.X, Y: ev.Y})
	deltaX := flow.X - s.state.resizeAnchor.X
	deltaY := flow.Y - s.state.resizeAnchor.Y

	// Alt halves the step, for a fine resize: the pointer has to travel
	// twice as far for a cell to change (REQ-INPUT-101).
	if ev.Mods.Has(model.ModAlt) {
		deltaX /= 2
		deltaY /= 2
	}

	width := s.state.resizeStart.Width
	height := s.state.resizeStart.Height

	// The corner says which edges move. A corner on the left shrinks the
	// node as the pointer moves left, and a corner on the right grows it.
	width += deltaX * float64(s.state.resizeCorner.X)
	height += deltaY * float64(s.state.resizeCorner.Y)

	// Shift constrains the aspect ratio.
	if ev.Mods.Has(model.ModShift) && s.state.resizeStart.Height > 0 {
		ratio := s.state.resizeStart.Width / s.state.resizeStart.Height
		height = math.Round(width / ratio)
	}

	// The size is a whole number of cells.
	width = math.Trunc(width)
	height = math.Trunc(height)

	minWidth := node.MinWidth
	if minWidth < 2 {
		minWidth = 2
	}
	minHeight := node.MinHeight
	if minHeight < 2 {
		minHeight = 2
	}

	size := model.Dimensions{
		Width:  model.Clamp(width, minWidth, math.Inf(1)),
		Height: model.Clamp(height, minHeight, math.Inf(1)),
	}

	if size == s.state.resizeStart {
		return
	}

	node.Width = size.Width
	node.Height = size.Height

	// A corner on the top or the left moves the node, so that the
	// opposite edge stays where it was.
	if s.state.resizeCorner.Y < 0 || s.state.resizeCorner.X < 0 {
		node.Position = model.Point{
			X: node.Position.X + (s.state.resizeStart.Width-size.Width)*float64(s.state.resizeCorner.X),
			Y: node.Position.Y + (s.state.resizeStart.Height-size.Height)*float64(s.state.resizeCorner.Y),
		}
		s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{
			Kind:     model.ChangePosition,
			ID:       node.ID,
			Position: &node.Position,
			Node:     node,
		})
	}

	s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{
		Kind:       model.ChangeDimensions,
		ID:         node.ID,
		Dimensions: &size,
		Node:       node,
	})
	s.revision++
}

// resizeEndLocked finishes a resize.
//
// The node's declared width and height are the ones the resize produced, and
// the change set says so (REQ-INPUT-103).
//
// The caller holds the lock.
func (s *Store) resizeEndLocked(ev model.PointerEvent, d *deferred) {
	node, ok := s.nodes[s.state.resizeNode]
	if ok {
		node.Resizing = false
		s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{Kind: model.ChangeUpdate, ID: node.ID, Node: node})
	}
	s.endGestureLocked()
}
