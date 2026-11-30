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
	s.mu.Lock()
	var d deferred
	handled := s.handleKeyLocked(ev, &d)
	s.mu.Unlock()

	d.run()
	s.publish()
	return handled
}

// handleKeyLocked dispatches a key event to the binding that matches it.
//
// The caller holds the lock.
func (s *Store) handleKeyLocked(ev KeyEvent, d *deferred) bool {
	keymap := s.opts.Interaction.KeyMap

	switch {
	case matchesKey(keymap.Cancel, ev):
		return s.handleCancelLocked(ev, d)
	case matchesKey(keymap.Delete, ev):
		return s.handleDeleteLocked(ev, d)
	case matchesKey(keymap.SelectAll, ev):
		return s.handleSelectAllLocked(ev)
	case matchesKey(keymap.Confirm, ev):
		return s.handleConfirmLocked(ev)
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
		s.cancelGestureLocked()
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
			nodes = append(nodes, *node)
		}
	}
	edges := make([]Edge, 0, len(s.selection.Edges))
	for _, id := range s.selection.Edges {
		if edge, ok := s.edges[id]; ok && edge.IsEdgeDeletable(true) {
			edges = append(edges, *edge)
		}
	}

	if len(nodes) == 0 && len(edges) == 0 {
		return false
	}

	if handler := s.opts.Events.OnBeforeDelete; handler != nil {
		ok, filteredNodes, filteredEdges := handler(nodes, edges)
		if !ok {
			return true
		}
		nodes, edges = filteredNodes, filteredEdges
	}

	for _, node := range nodes {
		s.removeNodeLocked(node.ID)
	}
	for _, edge := range edges {
		if _, ok := s.edges[edge.ID]; ok {
			delete(s.edges, edge.ID)
			s.edgeOrder = remove(s.edgeOrder, edge.ID)
			s.pending.EdgeChanges = append(s.pending.EdgeChanges, Change{Kind: ChangeRemove, ID: edge.ID})
		}
	}

	s.revision++

	if handler := s.opts.Events.OnDelete; handler != nil {
		d.add(func() { handler(nodes, edges) })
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
func (s *Store) handleConfirmLocked(ev KeyEvent) bool {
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
	s.focusedID = ids[next]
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
func matchesKey(keys []string, ev KeyEvent) bool {
	for _, key := range keys {
		if strings.EqualFold(key, ev.Key) {
			return true
		}
	}
	return false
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
