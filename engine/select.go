package engine

import (
	"math"
	"slices"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// select.go — rubber-band selection.
//
// The rectangle is drawn on the canvas from the press point to the current
// pointer position. Nodes are selected as the rectangle grows, according to
// the selection mode: fully contained, or merely overlapping.

// selectStartLocked begins a rubber-band selection.
//
// The drag started on empty canvas with the additive-selection modifier held,
// and it draws the selection rectangle and selects the nodes as it moves
// (REQ-INPUT-043).
//
// The caller holds the lock.
func (s *Store) selectStartLocked(ev model.PointerEvent, d *deferred) bool {
	s.state = interactionState{
		gesture:      model.Gesture{Kind: model.GestureSelect},
		selectAnchor: model.Point{X: ev.X, Y: ev.Y},
	}

	d.add(func() {
		if handler := s.opts.Events.OnSelectionDragStart; handler != nil {
			handler(ev)
		}
	})
	return true
}

// selectMoveLocked updates the selection as the rectangle grows.
//
// The rubber band replaces the node selection, unless the toggle modifier is
// held as well, in which case it adds to it (REQ-INPUT-045).
//
// The caller holds the lock.
func (s *Store) selectMoveLocked(ev model.PointerEvent, d *deferred) {
	rect := s.selectionRectLocked(ev)
	s.state.selectRect = rect
	nodes := s.nodesInRectLocked(rect)

	previous := s.selection.Nodes
	selected := make([]string, 0, len(nodes))
	for _, node := range nodes {
		selected = append(selected, node.ID)
	}

	// The toggle modifier adds to the selection rather than replacing it.
	if s.modifierHeldLocked(ev, s.opts.Interaction.KeyMap.MultiSelect) {
		for _, id := range previous {
			if !slices.Contains(selected, id) {
				selected = append(selected, id)
			}
		}
	}

	s.setSelectionLocked(selected, s.selection.Edges)

	d.add(func() {
		if handler := s.opts.Events.OnSelectionDrag; handler != nil {
			handler(ev)
		}
	})
}

// selectEndLocked finishes a rubber-band selection.
//
// The caller holds the lock.
func (s *Store) selectEndLocked(ev model.PointerEvent, d *deferred) {
	s.endGestureLocked()
	d.add(func() {
		if handler := s.opts.Events.OnSelectionDragStop; handler != nil {
			handler(ev)
		}
	})
}

// selectionRectLocked returns the rubber-band rectangle, in flow space.
//
// The caller holds the lock.
func (s *Store) selectionRectLocked(ev model.PointerEvent) model.Rect {
	start := s.viewport.Unproject(s.state.selectAnchor)
	end := s.viewport.Unproject(model.Point{X: ev.X, Y: ev.Y})

	left := minFloat(start.X, end.X)
	top := minFloat(start.Y, end.Y)
	width := math.Abs(end.X - start.X)
	height := math.Abs(end.Y - start.Y)

	return model.Rect{X: left, Y: top, Width: width, Height: height}
}

// nodesInRectLocked returns the nodes the selection rectangle covers.
//
// The caller holds the lock.
func (s *Store) nodesInRectLocked(rect model.Rect) []model.Node {
	var nodes []model.Node

	for _, id := range s.nodeOrder {
		node, ok := s.nodes[id]
		if !ok || node.Hidden {
			continue
		}
		if !node.IsSelectable(s.opts.Interaction.ElementsSelectable) {
			continue
		}

		bounds := node.Bounds()
		switch s.opts.Interaction.SelectionMode {
		case model.SelectionPartial:
			if bounds.Intersects(rect) {
				nodes = append(nodes, *node)
			}
		default:
			// The node must be entirely inside the rectangle.
			topLeft := model.Point{X: bounds.X, Y: bounds.Y}
			bottomRight := model.Point{X: bounds.X + bounds.Width, Y: bounds.Y + bounds.Height}
			if rect.Contains(topLeft) && rect.Contains(bottomRight) {
				nodes = append(nodes, *node)
			}
		}
	}

	return nodes
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
