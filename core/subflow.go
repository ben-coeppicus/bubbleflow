package core

import "fmt"

// subflow.go — grouping.
//
// A node with a `ParentID` is a *child*: its `Position` is measured from its
// parent's origin point, not from the flow's origin. That single rule makes
// the rest of the subflow behaviour fall out:
//
//   - dragging a group moves its whole subtree, because the children are
//     positioned relative to it;
//   - a child's box is its parent's anchor plus its own offset, so the
//     children of a group move with it for free;
//   - a group is a container: it is drawn behind its children, and its
//     children are clipped to it.
//
// The store resolves the parent chain once, whenever the graph changes, and
// writes the result back onto each node. A node therefore knows its position
// in flow space without reaching for the store, which is what lets the
// renderer, the hit-tester and the path maths all agree.

// absolutePosition returns a node's anchor in flow space.
//
// A node that the store has resolved knows its absolute position; a node that
// has not — one built by hand, outside a store — is its own root.
func (n Node) absolutePosition() Point {
	if n.absoluteSet {
		return n.absolute
	}
	return n.Position
}

// AbsolutePosition returns the node's position in flow space, composed through
// its ancestor chain (REQ-SUB-002).
//
// The zero value and a node outside a store are their own root, so the
// absolute position is the node's own position.
func (n Node) AbsolutePosition() Point {
	return n.absolutePosition()
}

// resolveAbsoluteLocked recomputes every node's absolute position.
//
// The caller holds the lock.
func (s *Store) resolveAbsoluteLocked() {
	for _, id := range s.nodeOrder {
		node, ok := s.nodes[id]
		if !ok {
			continue
		}
		node.absolute = node.Position
		node.absoluteSet = false
	}

	resolved := make(map[string]bool, len(s.nodes))
	visiting := make(map[string]bool, len(s.nodes))

	var resolve func(id string) Point
	resolve = func(id string) Point {
		node, ok := s.nodes[id]
		if !ok {
			return Point{}
		}
		if resolved[id] {
			return node.absolute
		}
		if visiting[id] {
			// A cycle. The store rejects cycles, so this is a belt-and-
			// braces guard: the node is treated as its own root rather than
			// sending the resolver into a loop.
			return node.Position
		}

		visiting[id] = true
		base := Point{}
		if node.ParentID != "" {
			if _, ok := s.nodes[node.ParentID]; ok {
				base = resolve(node.ParentID)
			}
		}
		delete(visiting, id)

		node.absolute = Point{X: base.X + node.Position.X, Y: base.Y + node.Position.Y}

		// A child pinned by its own extent stays where it is, even when
		// its group moves (REQ-SUB-031). The relative position is
		// adjusted so that the two agree.
		if node.Extent != nil && !node.Extent.Parent {
			clamped := clampBoxToExtent(node.absolute, node.EffectiveSize(), *node.Extent)
			if clamped != node.absolute {
				node.absolute = clamped
				node.Position = Point{X: clamped.X - base.X, Y: clamped.Y - base.Y}
			}
		}

		node.absoluteSet = true
		resolved[id] = true

		return node.absolute
	}

	for _, id := range s.nodeOrder {
		resolve(id)
	}
}

// clampBoxToExtent moves a node's box so that it lies inside the extent.
//
// The extent is in flow space and the box is the node's absolute position.
// The node's size is taken into account, so that the whole box fits.
//
// When the extent is narrower than the node, the node is placed at the
// extent's origin (REQ-MODEL-023).
func clampBoxToExtent(position Point, size Dimensions, extent Extent) Point {
	x := clampToSpan(position.X, extent.MinX, extent.MaxX-size.Width)
	y := clampToSpan(position.Y, extent.MinY, extent.MaxY-size.Height)

	return Point{X: x, Y: y}
}

// parentCycle reports whether making `id` a child of `parentID` would create
// a cycle in the parent chain (REQ-SUB-003).
//
// The lookup is done in `nodes`, so that a batch of nodes can be validated
// against the set that is about to exist rather than the one that does.
func parentCycle(nodes map[string]*Node, id, parentID string) bool {
	if parentID == "" {
		return false
	}

	seen := map[string]bool{}
	current := parentID

	for current != "" {
		if current == id {
			return true
		}
		if seen[current] {
			// The graph already has a cycle. Do not compound it.
			return true
		}
		seen[current] = true

		parent, ok := nodes[current]
		if !ok {
			return false
		}
		current = parent.ParentID
	}

	return false
}

// validateNode checks a node's own invariants.
//
// The handle ids must be unique within the node (REQ-MODEL-018).
func validateNode(node Node) error {
	seen := make(map[string]bool, len(node.Handles))

	// The sides must be real: a handle on an impossible side would be
	// drawn somewhere arbitrary (REQ-MODEL-003).
	if !node.SourcePosition.Valid() {
		return fmt.Errorf("%w: node %s has the invalid source position %d",
			ErrInvalid, node.ID, node.SourcePosition)
	}
	if !node.TargetPosition.Valid() {
		return fmt.Errorf("%w: node %s has the invalid target position %d",
			ErrInvalid, node.ID, node.TargetPosition)
	}

	for _, handle := range node.Handles {
		if !handle.Side.Valid() {
			return fmt.Errorf("%w: node %s has a handle on the invalid side %d",
				ErrInvalid, node.ID, handle.Side)
		}
		if handle.ID == "" {
			// The empty id addresses the node's default handle of that
			// type, so two of them are fine: there is one per type.
			continue
		}
		if seen[handle.ID] {
			return fmt.Errorf("%w: node %s has two handles with the id %q",
				ErrInvalid, node.ID, handle.ID)
		}
		seen[handle.ID] = true
	}

	return nil
}

// validateParentsLocked checks the parent references of a candidate node set.
//
// It returns an error when a node's parent would create a cycle. A parent that
// does not exist is not an error: the node is treated as a root and reported
// through the error channel (REQ-MODEL-022).
//
// The caller holds the lock.
func (s *Store) validateParentsLocked(candidates map[string]*Node) error {
	ids := make([]string, 0, len(candidates))
	for id := range candidates {
		ids = append(ids, id)
	}
	sortStrings(ids)

	for _, id := range ids {
		node := candidates[id]
		if node.ParentID == "" {
			continue
		}
		if parentCycle(candidates, id, node.ParentID) {
			return cycleError(id, node.ParentID)
		}
	}

	return nil
}

// cycleError builds the error reported for a cyclic parent reference.
func cycleError(id, parentID string) error {
	return &ParentCycleError{NodeID: id, ParentID: parentID}
}

// ParentCycleError is the error reported when a mutation would make a node
// its own ancestor.
type ParentCycleError struct {
	// NodeID is the node whose parent would create the cycle.
	NodeID string

	// ParentID is the parent it would have been given.
	ParentID string
}

// Error implements the error interface.
func (e *ParentCycleError) Error() string {
	return "node " + e.NodeID + " cannot be a child of " + e.ParentID + ": that would create a cycle"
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
func (s *Store) AbsolutePosition(id string) Point {
	s.mu.RLock()
	defer s.mu.RUnlock()

	node, ok := s.nodes[id]
	if !ok {
		return Point{}
	}
	return node.absolutePosition()
}

// AbsolutePosition returns the given node's position in flow space, composed
// through its ancestor chain.
//
// A node that does not exist has no position, so the zero point is returned.
func (s Snapshot) AbsolutePosition(id string) Point {
	for _, n := range s.nodes {
		if n.ID == id {
			return n.absolutePosition()
		}
	}
	return Point{}
}

// GroupType is the node type of a group: a container for other nodes.
const GroupType = "group"

// DrawOrder returns the nodes in the order they are drawn.
//
// The order is a depth-first walk of the parent tree: a parent comes before
// its children, whatever their z-index (REQ-SUB-012), and within a family the
// nodes are ordered by z-index and then by insertion order (REQ-RENDER-034).
//
// A node whose parent chain is broken or cyclic is treated as a root, so that
// it is never lost.
func DrawOrder(nodes []Node) []Node {
	return DrawOrderFunc(nodes, nil)
}

// DrawOrderFunc returns the nodes in the order they are drawn, with an
// optional elevation rule.
//
// An elevated node is drawn above its unelevated peers, whatever their
// z-index (REQ-RENDER-027).
func DrawOrderFunc(nodes []Node, elevated func(Node) bool) []Node {
	index := make(map[string]int, len(nodes))
	for i, n := range nodes {
		index[n.ID] = i
	}

	children := make(map[string][]int)
	var roots []int
	for i, n := range nodes {
		if n.ParentID == "" {
			roots = append(roots, i)
			continue
		}
		if _, ok := index[n.ParentID]; !ok {
			roots = append(roots, i)
			continue
		}
		children[n.ParentID] = append(children[n.ParentID], i)
	}

	// Sort each family by elevation, then by z-index, keeping the insertion
	// order for the ties.
	sortFamily := func(family []int) {
		for i := 1; i < len(family); i++ {
			for j := i; j > 0; j-- {
				a, b := family[j], family[j-1]
				if !familyBefore(nodes, a, b, elevated) {
					break
				}
				family[j], family[j-1] = family[j-1], family[j]
			}
		}
	}
	sortFamily(roots)
	for _, family := range children {
		sortFamily(family)
	}

	order := make([]Node, 0, len(nodes))
	visited := make([]bool, len(nodes))

	var walk func(i int)
	walk = func(i int) {
		if visited[i] {
			return
		}
		visited[i] = true
		order = append(order, nodes[i])
		for _, child := range children[nodes[i].ID] {
			walk(child)
		}
	}

	for _, root := range roots {
		walk(root)
	}
	// Whatever is left is part of a cycle: treat it as a root.
	for i := range nodes {
		walk(i)
	}

	return order
}

// familyBefore reports whether the node at index a is drawn before the node
// at index b.
func familyBefore(nodes []Node, a, b int, elevated func(Node) bool) bool {
	if elevated != nil {
		aElevated := elevated(nodes[a])
		bElevated := elevated(nodes[b])
		if aElevated != bElevated {
			return !aElevated
		}
	}
	return nodes[a].ZIndex < nodes[b].ZIndex
}

// HiddenNodes returns the ids of the nodes that are hidden, either in their
// own right or through an ancestor.
//
// It is the set version of [EffectiveHidden]: it walks the parent chains once
// for the whole graph, which is what a renderer needs.
func HiddenNodes(nodes []Node) map[string]bool {
	hidden := make(map[string]bool, len(nodes))

	index := make(map[string]Node, len(nodes))
	for _, n := range nodes {
		index[n.ID] = n
	}

	for _, n := range nodes {
		if n.Hidden {
			hidden[n.ID] = true
			continue
		}

		seen := map[string]bool{}
		current := n
		for current.ParentID != "" {
			if seen[current.ID] {
				// A cycle: stop rather than loop.
				break
			}
			seen[current.ID] = true

			parent, ok := index[current.ParentID]
			if !ok {
				break
			}
			if parent.Hidden {
				hidden[n.ID] = true
				break
			}
			current = parent
		}
	}

	return hidden
}

// EffectiveHidden reports whether a node is hidden, either in its own right
// or because one of its ancestors is.
//
// A hidden group hides its whole subtree (REQ-SUB-013).
func EffectiveHidden(nodes []Node, node Node) bool {
	if node.Hidden {
		return true
	}

	index := make(map[string]Node, len(nodes))
	for _, n := range nodes {
		index[n.ID] = n
	}

	seen := map[string]bool{}
	current := node
	for current.ParentID != "" {
		if seen[current.ID] {
			// A cycle: stop rather than loop.
			return false
		}
		seen[current.ID] = true

		parent, ok := index[current.ParentID]
		if !ok {
			return false
		}
		if parent.Hidden {
			return true
		}
		current = parent
	}

	return false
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
	ox := clampFloat(parent.Origin.X, 0, 1)
	oy := clampFloat(parent.Origin.Y, 0, 1)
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

	s.pending.NodeChanges = append(s.pending.NodeChanges, Change{
		Kind:       ChangeDimensions,
		ID:         parent.ID,
		Dimensions: &Dimensions{Width: parent.Width, Height: parent.Height},
		Node:       parent,
	})
}

// sizeGroupLocked sizes an unsized group to the bounding box of its children.
//
// The size is measured from the group's anchor, which is where the children's
// positions are measured from too.
//
// The caller holds the lock.
func (s *Store) sizeGroupLocked(id string) {
	group, ok := s.nodes[id]
	if !ok || group.Type != GroupType {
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

	defaultWidth, defaultHeight := defaultNodeSize(*group)
	width = mathMax(width, defaultWidth)
	height = mathMax(height, defaultHeight)

	current := group.EffectiveSize()
	if current.Width == width && current.Height == height {
		return
	}

	group.Width = width
	group.Height = height

	s.pending.NodeChanges = append(s.pending.NodeChanges, Change{
		Kind:       ChangeDimensions,
		ID:         group.ID,
		Dimensions: &Dimensions{Width: width, Height: height},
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
