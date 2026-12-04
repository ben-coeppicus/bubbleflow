package engine

import (
	"github.com/ben-coeppicus/bubbleflow/model"
)

// subflow.go — grouping, from the store's side.
//
// The rules themselves — what a parent means, how the draw order is worked
// out, which nodes are hidden — live in the model. This file is the store's
// side: the bookkeeping that keeps the model true.

// resolveAbsoluteLocked recomputes every node's absolute position.
//
// The caller holds the lock.
func (s *Store) resolveAbsoluteLocked() {
	model.Resolve(s.nodes)
}

// childrenLocked returns the ids of a node's direct children, in insertion
// order.
//
// The caller holds the lock.
func (s *Store) childrenLocked(id string) []string {
	var children []string
	for _, childID := range s.nodeOrder {
		child, ok := s.nodes[childID]
		if !ok {
			continue
		}
		if child.ParentID == id {
			children = append(children, childID)
		}
	}
	return children
}

// descendantsLocked returns the ids of every node below the given one, in
// insertion order. The node itself is not included.
//
// The caller holds the lock.
func (s *Store) descendantsLocked(id string) []string {
	children := s.childrenLocked(id)
	if len(children) == 0 {
		return nil
	}

	descendants := make([]string, 0, len(children))
	descendants = append(descendants, children...)
	for _, childID := range children {
		descendants = append(descendants, s.descendantsLocked(childID)...)
	}
	return descendants
}

// Descendants returns the ids of every node below the given one.
//
// A group's descendants are its children, its children's children, and so on.
func (s *Store) Descendants(id string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.descendantsLocked(id)
}

// Children returns the ids of the given node's direct children.
func (s *Store) Children(id string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.childrenLocked(id)
}

// AbsolutePosition returns the given node's position in flow space, composed
// through its ancestor chain.
//
// A node that does not exist has no position, so the zero point is returned.
func (s *Store) AbsolutePosition(id string) model.Point {
	s.mu.RLock()
	defer s.mu.RUnlock()

	node, ok := s.nodes[id]
	if !ok {
		return model.Point{}
	}
	return node.AbsolutePosition()
}

// AbsolutePosition returns the given node's position in flow space, composed
// through its ancestor chain.
//
// A node that does not exist has no position, so the zero point is returned.
func (s Snapshot) AbsolutePosition(id string) model.Point {
	for _, n := range s.nodes {
		if n.ID == id {
			return n.AbsolutePosition()
		}
	}
	return model.Point{}
}

// expandParentLocked grows a parent so that it contains the given child.
//
// The parent's anchor does not move, so the children do not jump when the
// group grows around them (REQ-SUB-021).
//
// The caller holds the lock.
func (s *Store) expandParentLocked(childID string) {
	child, ok := s.nodes[childID]
	if !ok || !child.ExpandParent {
		return
	}

	parent, ok := s.nodes[child.ParentID]
	if !ok {
		return
	}

	// The child's box, in the parent's coordinate space.
	childBox := child.Bounds()
	parentBox := parent.Bounds()

	// The parent's size is the distance from its anchor to the far edge of
	// its box. With the default origin that is the box's size; with a
	// centred origin it is twice the offset.
	size := parent.EffectiveSize()
	right := parentBox.X + size.Width
	bottom := parentBox.Y + size.Height

	newRight := mathMax(right, childBox.X+childBox.Width)
	newBottom := mathMax(bottom, childBox.Y+childBox.Height)

	newWidth := newRight - parentBox.X
	newHeight := newBottom - parentBox.Y

	// The origin decides how much of the box sits before the anchor, so a
	// centred group grows in both directions.
	ox := model.Clamp(parent.Origin.X, 0, 1)
	oy := model.Clamp(parent.Origin.Y, 0, 1)
	newWidth += ox * size.Width
	newHeight += oy * size.Height

	if newWidth <= size.Width && newHeight <= size.Height {
		return
	}

	if parent.Width <= 0 && parent.Height <= 0 {
		// An unsized group keeps its derived size; the derived size is
		// recomputed from the children, so there is nothing to write.
		return
	}

	if newWidth != size.Width {
		parent.Width = newWidth
	}
	if newHeight != size.Height {
		parent.Height = newHeight
	}

	s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{
		Kind:       model.ChangeDimensions,
		ID:         parent.ID,
		Dimensions: &model.Dimensions{Width: parent.Width, Height: parent.Height},
		Node:       parent,
	})
}

// sizeGroupLocked sizes an unsized group to the bounding box of its children.
//
// The size is measured from the group's anchor, which is where the children's
// positions are measured from too.
//
// A group whose size is not declared is sized to the bounding box of its
// children; a group with a declared size keeps it (REQ-SUB-022).
//
// The caller holds the lock.
func (s *Store) sizeGroupLocked(id string) {
	group, ok := s.nodes[id]
	if !ok || group.Type != model.GroupType {
		return
	}
	if group.Width > 0 || group.Height > 0 {
		// A declared size wins.
		return
	}

	children := s.childrenLocked(id)
	if len(children) == 0 {
		return
	}

	width, height := 0.0, 0.0
	for _, childID := range children {
		child, ok := s.nodes[childID]
		if !ok {
			continue
		}
		size := child.EffectiveSize()
		width = mathMax(width, child.Position.X+size.Width)
		height = mathMax(height, child.Position.Y+size.Height)
	}

	if width <= 0 && height <= 0 {
		return
	}

	defaultWidth, defaultHeight := model.DefaultNodeSize(*group)
	width = mathMax(width, defaultWidth)
	height = mathMax(height, defaultHeight)

	current := group.EffectiveSize()
	if current.Width == width && current.Height == height {
		return
	}

	group.Width = width
	group.Height = height

	s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{
		Kind:       model.ChangeDimensions,
		ID:         group.ID,
		Dimensions: &model.Dimensions{Width: width, Height: height},
		Node:       group,
	})
	s.revision++
}

// sizeGroupsLocked sizes every unsized group to fit its children.
//
// The caller holds the lock.
func (s *Store) sizeGroupsLocked() {
	for _, id := range s.nodeOrder {
		s.sizeGroupLocked(id)
	}
}

// mathMax returns the larger of two floats.
func mathMax(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
