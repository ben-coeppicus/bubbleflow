package engine

import (
	"slices"
	"strings"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// keyboard.go — key bindings.
//
// Every binding comes from the key map, so a host can rebind or disable any
// of them. A key the flow does not bind is never consumed.

// HandleKey feeds a key event to the flow. It reports whether the flow
// consumed the key.
//
// A key the flow does not bind is never consumed, so that the host keeps its
// own shortcuts (REQ-KEYS-002).
func (s *Store) HandleKey(ev model.KeyEvent) bool {
	handled := false
	s.withLock(func(d *deferred) {
		if ev.Released {
			// A release only records that the key is no longer held.
			s.setKeyHeldLocked(ev.Key, false)
			return
		}
		s.setKeyHeldLocked(ev.Key, true)
		handled = s.handleKeyLocked(ev, d)
	})
	return handled
}

// setKeyHeldLocked records that a key is being held, or that it has been
// released.
//
// The caller holds the lock.
func (s *Store) setKeyHeldLocked(key string, held bool) {
	if s.heldKeys == nil {
		s.heldKeys = map[string]bool{}
	}
	if held {
		s.heldKeys[key] = true
	} else {
		delete(s.heldKeys, key)
	}
}

// handleKeyLocked dispatches a key event to the binding that matches it.
//
// The caller holds the lock.
func (s *Store) handleKeyLocked(ev model.KeyEvent, d *deferred) bool {
	// The modifiers are normalised first, so that a host that reports them
	// in the key name and a host that reports them in the modifiers field
	// behave the same (REQ-KEYS-006).
	ev = ev.Normalised()

	role, ok := model.MatchRole(s.opts.Interaction.KeyMap, ev)
	if !ok {
		return false
	}

	switch role {
	case "Cancel":
		return s.handleCancelLocked(ev, d)
	case "Delete":
		return s.handleDeleteLocked(ev, d)
	case "SelectAll":
		return s.handleSelectAllLocked(ev)
	case "Confirm":
		return s.handleConfirmLocked(ev, d)
	case "ToggleSelect":
		return s.handleToggleSelectLocked(ev)
	case "Connect":
		return s.handleConnectLocked(ev, d)
	case "Reconnect":
		return s.handleReconnectLocked(ev, d)
	case "Resize":
		return s.handleResizeLocked(ev, d)
	case "FocusNext":
		return s.focusNextLocked()
	case "FocusPrev":
		return s.focusPreviousLocked()
	case "ChromeFocus":
		return s.focusChromeLocked()
	case "MoveUp":
		return s.nudgeLocked(ev, 0, -1)
	case "MoveDown":
		return s.nudgeLocked(ev, 0, 1)
	case "MoveLeft":
		return s.nudgeLocked(ev, -1, 0)
	case "MoveRight":
		return s.nudgeLocked(ev, 1, 0)
	case "ZoomIn":
		s.zoomAtLocked(s.opts.Viewport.ZoomStep, s.anchorPointLocked())
		return true
	case "ZoomOut":
		s.zoomAtLocked(1/s.opts.Viewport.ZoomStep, s.anchorPointLocked())
		return true
	case "ZoomReset":
		s.zoomToLocked(1, s.anchorPointLocked())
		return true
	case "FitView":
		return s.fitViewLocked(FitViewOptions{}) == nil
	case "FocusSelection":
		return s.focusSelectionLocked()
	case "Quit":
		return s.handleQuitLocked()
	}

	return false
}

// handleCancelLocked cancels a gesture, or clears the selection.
//
// The caller holds the lock.
func (s *Store) handleCancelLocked(ev model.KeyEvent, d *deferred) bool {
	if s.keyboard.active() {
		s.clearKeyboardModeLocked()
		s.revision++
		return true
	}

	if s.state.gesture.Active() {
		s.cancelGestureLocked(d)
		s.revision++
		return true
	}

	// A pending click connection is cancelled by Escape (REQ-INPUT-067).
	if s.state.clickConnectSet {
		pending := s.state.clickConnect
		s.state.clickConnectSet = false
		s.reportConnectEnd(pending, d)
		s.revision++
		return true
	}

	if !s.selection.Empty() {
		s.setSelectionLocked(nil, nil)
		return true
	}
	return false
}

// handleDeleteLocked deletes the selection.
//
// The caller holds the lock.
func (s *Store) handleDeleteLocked(ev model.KeyEvent, d *deferred) bool {
	if s.selection.Empty() {
		return false
	}

	nodes := make([]model.Node, 0, len(s.selection.Nodes))
	for _, id := range s.selection.Nodes {
		if node, ok := s.nodes[id]; ok && node.IsDeletable(true) {
			nodes = append(nodes, node.Clone())
		}
	}
	edges := make([]model.Edge, 0, len(s.selection.Edges))
	for _, id := range s.selection.Edges {
		if edge, ok := s.edges[id]; ok && edge.IsEdgeDeletable(true) {
			edges = append(edges, edge.Clone())
		}
	}

	if len(nodes) == 0 && len(edges) == 0 {
		return false
	}

	// The host's handler is consulted outside the lock, so that it may call
	// back into the store (REQ-EVENT-004).
	d.addPrepare(func() {
		targetNodes, targetEdges := nodes, edges

		if handler := s.opts.Events.OnBeforeDelete; handler != nil {
			ok, filteredNodes, filteredEdges := handler(nodes, edges)
			if !ok {
				return
			}
			// The filtered lists must be a subset of the original;
			// anything else is treated as a veto.
			if !isNodeSubset(filteredNodes, nodes) || !isEdgeSubset(filteredEdges, edges) {
				return
			}
			targetNodes, targetEdges = filteredNodes, filteredEdges
		}

		var removedNodes []model.Node
		var removedEdges []model.Edge

		s.applyLocked(func() {
			removedNodes, removedEdges = s.deleteLocked(targetNodes, targetEdges)
		})

		d.add(func() {
			if handler := s.opts.Events.OnDelete; handler != nil {
				handler(removedNodes, removedEdges)
			}
		})
	})

	return true
}

// deleteLocked removes the given nodes and edges.
//
// It reports everything that was removed, including the descendants of a
// deleted group and the edges that went with them (REQ-EVENT-091).
//
// The caller holds the lock.
func (s *Store) deleteLocked(nodes []model.Node, edges []model.Edge) ([]model.Node, []model.Edge) {
	removedNodes := make([]model.Node, 0, len(nodes))
	removedEdges := make([]model.Edge, 0, len(edges))

	removeEdge := func(id string) {
		edge, ok := s.edges[id]
		if !ok {
			return
		}
		delete(s.edges, id)
		s.edgeOrder = remove(s.edgeOrder, id)
		s.pending.EdgeChanges = append(s.pending.EdgeChanges, model.Change{Kind: model.ChangeRemove, ID: id})
		removedEdges = append(removedEdges, *edge)
	}

	for _, edge := range edges {
		removeEdge(edge.ID)
	}

	for _, node := range nodes {
		if _, ok := s.nodes[node.ID]; !ok {
			continue
		}
		// A group's descendants go with it.
		for _, descendantID := range s.descendantsLocked(node.ID) {
			if descendant, ok := s.nodes[descendantID]; ok {
				removedNodes = append(removedNodes, *descendant)
			}
			removedEdges = append(removedEdges, s.removeOneNodeLocked(descendantID)...)
		}
		if current, ok := s.nodes[node.ID]; ok {
			removedNodes = append(removedNodes, *current)
		}
		removedEdges = append(removedEdges, s.removeOneNodeLocked(node.ID)...)
	}

	s.revision++

	return removedNodes, removedEdges
}

// isNodeSubset reports whether every node of the first list is in the second.
func isNodeSubset(subset, superset []model.Node) bool {
	for _, node := range subset {
		found := false
		for _, candidate := range superset {
			if candidate.ID == node.ID {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// isEdgeSubset reports whether every edge of the first list is in the second.
func isEdgeSubset(subset, superset []model.Edge) bool {
	for _, edge := range subset {
		found := false
		for _, candidate := range superset {
			if candidate.ID == edge.ID {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// handleSelectAllLocked selects every element.
//
// The caller holds the lock.
func (s *Store) handleSelectAllLocked(ev model.KeyEvent) bool {
	s.setSelectionLocked(s.nodeOrder, s.edgeOrder)
	return true
}

// handleConfirmLocked selects the focused element.
//
// Enter or Space selects the focused element, replacing the selection
// (REQ-KEYS-005).
//
// The caller holds the lock.
func (s *Store) handleConfirmLocked(ev model.KeyEvent, d *deferred) bool {
	// The chrome has the focus: activating it performs its action.
	if s.chromeFocus != "" {
		return s.activateControlLocked(s.chromeFocus, d)
	}

	if s.focusedID == "" {
		return false
	}

	if _, ok := s.nodes[s.focusedID]; ok {
		s.setSelectionLocked([]string{s.focusedID}, nil)
		return true
	}
	if _, ok := s.edges[s.focusedID]; ok {
		s.setSelectionLocked(nil, []string{s.focusedID})
		return true
	}
	return false
}

// handleToggleSelectLocked toggles the focused element's membership.
//
// With the toggle modifier, the focused element's membership in the
// selection is toggled rather than replaced (REQ-KEYS-005).
//
// The caller holds the lock.
func (s *Store) handleToggleSelectLocked(ev model.KeyEvent) bool {
	if s.focusedID == "" {
		return false
	}

	if _, ok := s.nodes[s.focusedID]; ok {
		if s.selection.HasNode(s.focusedID) {
			s.setSelectionLocked(remove(s.selection.Nodes, s.focusedID), s.selection.Edges)
		} else {
			s.setSelectionLocked(append(s.selection.Nodes, s.focusedID), s.selection.Edges)
		}
		return true
	}
	if _, ok := s.edges[s.focusedID]; ok {
		if s.selection.HasEdge(s.focusedID) {
			s.setSelectionLocked(s.selection.Nodes, remove(s.selection.Edges, s.focusedID))
		} else {
			s.setSelectionLocked(s.selection.Nodes, append(s.selection.Edges, s.focusedID))
		}
		return true
	}
	return false
}

// focusNextLocked moves the keyboard focus to the next focusable element.
//
// The caller holds the lock.
func (s *Store) focusNextLocked() bool {
	return s.focusBy(1)
}

// focusPreviousLocked moves the keyboard focus to the previous focusable
// element.
//
// The caller holds the lock.
func (s *Store) focusPreviousLocked() bool {
	return s.focusBy(-1)
}

// focusBy moves the focus by delta places through the focusable elements.
//
// The focus order is the elements: the nodes in z-order and then the edges.
// The chrome has its own focus, reached with the chrome-focus key, so that
// the flow does not take Tab away from the host (REQ-CHROME-012).
//
// The caller holds the lock.
func (s *Store) focusBy(delta int) bool {
	ids := s.focusableIDsLocked()
	if len(ids) == 0 {
		return false
	}

	// An unfocused store starts before the first element, so that Tab lands
	// on the first one.
	index := -1
	for i, id := range ids {
		if id == s.focusedID {
			index = i
			break
		}
	}

	next := (index + delta + len(ids)) % len(ids)
	if next < 0 {
		next += len(ids)
	}

	s.focusedID = ids[next]
	s.chromeFocus = ""
	s.revision++
	return true
}

// focusChromeLocked moves the chrome focus to the next control.
//
// The caller holds the lock.
func (s *Store) focusChromeLocked() bool {
	controls := s.controlIDsLocked()
	if len(controls) == 0 {
		return false
	}

	index := -1
	for i, id := range controls {
		if id == s.chromeFocus {
			index = i
			break
		}
	}

	next := (index + 1) % len(controls)
	s.chromeFocus = controls[next]
	s.focusedID = ""
	s.revision++
	return true
}

// focusableIDsLocked returns the ids of the focusable elements, in order.
//
// The caller holds the lock.
func (s *Store) focusableIDsLocked() []string {
	ids := make([]string, 0, len(s.nodeOrder)+len(s.edgeOrder))

	for _, node := range s.nodesInDrawOrder() {
		if node.Hidden {
			continue
		}
		if !node.IsFocusable(s.opts.Nodes.Focusable) {
			continue
		}
		ids = append(ids, node.ID)
	}
	for _, id := range s.edgeOrder {
		edge, ok := s.edges[id]
		if !ok || edge.Hidden {
			continue
		}
		ids = append(ids, id)
	}
	return ids
}

// nudgeLocked moves the selection by one step.
//
// If the resize mode is on, the arrow keys resize the node instead.
//
// The caller holds the lock.
func (s *Store) nudgeLocked(ev model.KeyEvent, dx, dy int) bool {
	if s.keyboard.kind == keyboardModeResize {
		return s.resizeByKeyboardLocked(ev, dx, dy)
	}

	step := s.opts.Interaction.KeyMap.MoveStep
	if ev.Mods.Has(model.ModShift) {
		step = s.opts.Interaction.KeyMap.MoveStepLarge
	}
	if step <= 0 {
		step = 1
	}

	ids := s.selection.Nodes
	if len(ids) == 0 {
		if s.focusedID == "" {
			return false
		}
		ids = []string{s.focusedID}
	}

	delta := model.Point{X: float64(dx) * step, Y: float64(dy) * step}

	for _, id := range ids {
		node, ok := s.nodes[id]
		if !ok {
			continue
		}
		position := node.Position.Add(delta.X, delta.Y)
		position = s.snapPositionLocked(position)
		position = s.clampPositionLocked(id, position)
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
	}

	s.revision++
	return true
}

// focusSelectionLocked frames the current selection.
//
// The caller holds the lock.
func (s *Store) focusSelectionLocked() bool {
	if len(s.selection.Nodes) == 0 {
		return false
	}

	nodes := make([]model.Node, 0, len(s.selection.Nodes))
	for _, id := range s.selection.Nodes {
		if node, ok := s.nodes[id]; ok {
			nodes = append(nodes, *node)
		}
	}
	if len(nodes) == 0 {
		return false
	}

	bounds := model.GetNodesBounds(nodes)
	return s.fitBoundsLocked(bounds, FitBoundsOptions{}) == nil
}

// modifierHeldLocked reports whether any of the named modifier keys was held.
//
// The caller holds the lock.
func (s *Store) modifierHeldLocked(ev model.PointerEvent, names []string) bool {
	for _, name := range names {
		switch strings.ToLower(name) {
		case "shift":
			if ev.Mods.Has(model.ModShift) {
				return true
			}
		case "alt", "option":
			if ev.Mods.Has(model.ModAlt) {
				return true
			}
		case "ctrl", "control":
			if ev.Mods.Has(model.ModCtrl) {
				return true
			}
		case "cmd", "command", "super", "meta":
			if ev.Mods.Has(model.ModSuper) {
				return true
			}
		}
	}
	return false
}

// sortStrings sorts a slice of ids.
func sortStrings(ids []string) {
	slices.Sort(ids)
}
