package core

import (
	"slices"
	"strings"
)

// keyboard.go — key bindings.
//
// Every binding comes from the key map, so a host can rebind or disable any
// of them. A key the flow does not bind is never consumed.

// HandleKey feeds a key event to the flow. It reports whether the flow
// consumed the key.
func (s *Store) HandleKey(ev KeyEvent) bool {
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
func (s *Store) handleKeyLocked(ev KeyEvent, d *deferred) bool {
	// The modifiers are normalised first, so that a host that reports them
	// in the key name and a host that reports them in the modifiers field
	// behave the same (REQ-KEYS-006).
	ev = ev.normalised()

	keymap := s.opts.Interaction.KeyMap

	switch {
	case matchesKey(keymap.Cancel, ev):
		return s.handleCancelLocked(ev, d)
	case matchesKey(keymap.Delete, ev):
		return s.handleDeleteLocked(ev, d)
	case matchesKey(keymap.SelectAll, ev):
		return s.handleSelectAllLocked(ev)
	case matchesKey(keymap.Confirm, ev):
		return s.handleConfirmLocked(ev, d)
	case matchesKey(keymap.ToggleSelect, ev):
		return s.handleToggleSelectLocked(ev)
	case matchesKey(keymap.Connect, ev):
		return s.handleConnectLocked(ev, d)
	case matchesKey(keymap.Reconnect, ev):
		return s.handleReconnectLocked(ev, d)
	case matchesKey(keymap.Resize, ev):
		return s.handleResizeLocked(ev, d)
	case matchesKey(keymap.FocusNext, ev):
		return s.focusNextLocked()
	case matchesKey(keymap.FocusPrev, ev):
		return s.focusPreviousLocked()
	case matchesKey(keymap.ChromeFocus, ev):
		return s.focusChromeLocked()
	case matchesKey(keymap.MoveUp, ev):
		return s.nudgeLocked(ev, 0, -1)
	case matchesKey(keymap.MoveDown, ev):
		return s.nudgeLocked(ev, 0, 1)
	case matchesKey(keymap.MoveLeft, ev):
		return s.nudgeLocked(ev, -1, 0)
	case matchesKey(keymap.MoveRight, ev):
		return s.nudgeLocked(ev, 1, 0)
	case matchesKey(keymap.ZoomIn, ev):
		s.zoomAtLocked(s.opts.Viewport.ZoomStep, s.anchorPointLocked())
		return true
	case matchesKey(keymap.ZoomOut, ev):
		s.zoomAtLocked(1/s.opts.Viewport.ZoomStep, s.anchorPointLocked())
		return true
	case matchesKey(keymap.ZoomReset, ev):
		s.zoomToLocked(1, s.anchorPointLocked())
		return true
	case matchesKey(keymap.FitView, ev):
		return s.fitViewLocked(FitViewOptions{}) == nil
	case matchesKey(keymap.FocusSelection, ev):
		return s.focusSelectionLocked()
	}

	return false
}

// handleCancelLocked cancels a gesture, or clears the selection.
//
// The caller holds the lock.
func (s *Store) handleCancelLocked(ev KeyEvent, d *deferred) bool {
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
func (s *Store) handleDeleteLocked(ev KeyEvent, d *deferred) bool {
	if s.selection.Empty() {
		return false
	}

	nodes := make([]Node, 0, len(s.selection.Nodes))
	for _, id := range s.selection.Nodes {
		if node, ok := s.nodes[id]; ok && node.IsDeletable(true) {
			nodes = append(nodes, node.clone())
		}
	}
	edges := make([]Edge, 0, len(s.selection.Edges))
	for _, id := range s.selection.Edges {
		if edge, ok := s.edges[id]; ok && edge.IsEdgeDeletable(true) {
			edges = append(edges, edge.clone())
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

		var removedNodes []Node
		var removedEdges []Edge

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
func (s *Store) deleteLocked(nodes []Node, edges []Edge) ([]Node, []Edge) {
	removedNodes := make([]Node, 0, len(nodes))
	removedEdges := make([]Edge, 0, len(edges))

	removeEdge := func(id string) {
		edge, ok := s.edges[id]
		if !ok {
			return
		}
		delete(s.edges, id)
		s.edgeOrder = remove(s.edgeOrder, id)
		s.pending.EdgeChanges = append(s.pending.EdgeChanges, Change{Kind: ChangeRemove, ID: id})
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
func isNodeSubset(subset, superset []Node) bool {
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
func isEdgeSubset(subset, superset []Edge) bool {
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
func (s *Store) handleSelectAllLocked(ev KeyEvent) bool {
	s.setSelectionLocked(s.nodeOrder, s.edgeOrder)
	return true
}

// handleConfirmLocked selects the focused element.
//
// The caller holds the lock.
func (s *Store) handleConfirmLocked(ev KeyEvent, d *deferred) bool {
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
// The caller holds the lock.
func (s *Store) handleToggleSelectLocked(ev KeyEvent) bool {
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
func (s *Store) nudgeLocked(ev KeyEvent, dx, dy int) bool {
	if s.keyboard.kind == keyboardModeResize {
		return s.resizeByKeyboardLocked(ev, dx, dy)
	}

	step := s.opts.Interaction.KeyMap.MoveStep
	if ev.Mods.Has(ModShift) {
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

	delta := Point{X: float64(dx) * step, Y: float64(dy) * step}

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
		s.pending.NodeChanges = append(s.pending.NodeChanges, Change{
			Kind:     ChangePosition,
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

	nodes := make([]Node, 0, len(s.selection.Nodes))
	for _, id := range s.selection.Nodes {
		if node, ok := s.nodes[id]; ok {
			nodes = append(nodes, *node)
		}
	}
	if len(nodes) == 0 {
		return false
	}

	bounds := GetNodesBounds(nodes)
	return s.fitBoundsLocked(bounds, FitBoundsOptions{}) == nil
}

// matchesKey reports whether the event matches any of the key names.
//
// A key name may carry modifiers, such as "ctrl+a"; the bare modifier names
// in the multi-select and selection-box roles are handled separately.
//
// "cmd" is accepted as an alias for "meta" and "super", so that a host can
// write the name its users know (REQ-KEYS-011).
func matchesKey(keys []string, ev KeyEvent) bool {
	for _, key := range keys {
		if keyMatches(key, ev) {
			return true
		}
	}
	return false
}

// keyMatches reports whether a binding names the event's key.
//
// The event is expected to be normalised, so that its modifiers are in
// `Mods` and its key is the bare name.
//
// The base key must be the same. The modifiers must then agree:
//
//   - every modifier the binding names must be held;
//   - no *command* modifier — ctrl, alt or super — may be held unless the
//     binding names it.
//
// Shift is not a command modifier: it varies an action rather than replacing
// it, so the binding "right" matches "shift+right", and the action itself
// decides what a shift means. That is how "shift+right" nudges further than
// "right" (REQ-KEYS-006).
func keyMatches(binding string, ev KeyEvent) bool {
	bindingBase, bindingMods := splitKey(binding)

	if !sameKey(bindingBase, ev.Key) {
		return false
	}

	// Every modifier the binding names must be held.
	if bindingMods&^ev.Mods != 0 {
		return false
	}

	// No command modifier may be held unless the binding names it.
	const commandMods = ModCtrl | ModAlt | ModSuper
	return ev.Mods&commandMods&^bindingMods == 0
}

// splitKey splits a key name into its base key and its modifiers.
//
// The base key is the part after the modifiers, so "ctrl+shift+a" is the key
// "a" with the ctrl and shift modifiers.
func splitKey(name string) (string, Modifiers) {
	name = strings.ToLower(name)

	var mods Modifiers

	for {
		prefix, rest, ok := strings.Cut(name, "+")
		if !ok {
			break
		}

		switch prefix {
		case "ctrl", "control":
			mods |= ModCtrl
		case "alt", "option":
			mods |= ModAlt
		case "shift":
			mods |= ModShift
		case "cmd", "command", "super", "meta":
			mods |= ModSuper
		default:
			// Not a modifier: the rest of the name is the key.
			return name, mods
		}

		name = rest
	}

	return name, mods
}

// sameKey reports whether two key names are the same.
//
// The comparison is case-insensitive, and "cmd" and "super" are aliases for
// "meta" (REQ-KEYS-011).
func sameKey(a, b string) bool {
	return strings.EqualFold(a, b)
}

// modifierHeldLocked reports whether any of the named modifier keys was held.
//
// The caller holds the lock.
func (s *Store) modifierHeldLocked(ev PointerEvent, names []string) bool {
	for _, name := range names {
		switch strings.ToLower(name) {
		case "shift":
			if ev.Mods.Has(ModShift) {
				return true
			}
		case "alt", "option":
			if ev.Mods.Has(ModAlt) {
				return true
			}
		case "ctrl", "control":
			if ev.Mods.Has(ModCtrl) {
				return true
			}
		case "cmd", "command", "super", "meta":
			if ev.Mods.Has(ModSuper) {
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
