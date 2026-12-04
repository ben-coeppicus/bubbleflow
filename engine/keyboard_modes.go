package engine

import (
	"math"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// keyboard_modes.go — the keyboard-only gestures.
//
// Every gesture the pointer can start has a keyboard equivalent, because the
// keyboard model has to be complete on its own (REQ-QUAL-030, REQ-QUAL-042):
//
//   - connecting:   press the connect key on the source node, move the focus
//     to the target node, and press the connect key again;
//   - reconnecting: press the reconnect key on an edge, move the focus to the
//     node that should take its target end, and press the key again;
//   - resizing:     press the resize key on a node, and the arrow keys resize
//     it until the key is pressed again.
//
// The mode belongs to the store rather than to the pointer machine, because it
// has to survive the focus moving from one element to the next.
//
// Every pointer gesture has a keyboard equivalent (REQ-KEYS-011a).

// keyboardModeKind is the kind of keyboard gesture in progress.
type keyboardModeKind int

// The keyboard modes.
const (
	// keyboardModeNone means no keyboard gesture is in progress.
	keyboardModeNone keyboardModeKind = iota
	// keyboardModeConnect means a connection is being made.
	keyboardModeConnect
	// keyboardModeReconnect means an edge's end is being re-attached.
	keyboardModeReconnect
	// keyboardModeResize means the arrow keys resize the focused node.
	keyboardModeResize
)

// keyboardMode is the state of a keyboard-driven gesture.
type keyboardMode struct {
	// kind is the kind of gesture in progress.
	kind keyboardModeKind

	// sourceNodeID is the node a connection starts from.
	sourceNodeID string

	// sourceHandle is the handle a connection starts from.
	sourceHandle model.Handle

	// nodeID is the node being resized.
	nodeID string

	// edgeID is the edge being re-attached.
	edgeID string

	// reconnectEnd is the end of the edge being re-attached: "source" or
	// "target".
	reconnectEnd string
}

// active reports whether a keyboard gesture is in progress.
func (m keyboardMode) active() bool { return m.kind != keyboardModeNone }

// handleConnectLocked starts or completes a keyboard connection.
//
// The connect key on a focused source node starts the mode; the focus then
// moves to the target node, and the same key completes it
// (REQ-KEYS-011a).
//
// The caller holds the lock.
func (s *Store) handleConnectLocked(ev model.KeyEvent, d *deferred) bool {
	if s.keyboard.kind == keyboardModeConnect {
		return s.completeKeyboardConnectLocked(d)
	}

	node, ok := s.nodes[s.focusedID]
	if !ok {
		return false
	}
	if !node.IsConnectable(s.opts.Nodes.Connectable) {
		return false
	}

	handle, ok := s.keyboardSourceHandle(*node)
	if !ok {
		return false
	}

	s.keyboard = keyboardMode{
		kind:         keyboardModeConnect,
		sourceNodeID: node.ID,
		sourceHandle: handle,
	}

	// Mirror the pending connection into the pointer machine's state, so
	// that the renderer draws the preview line.
	s.state = interactionState{
		gesture: model.Gesture{
			Kind:   model.GestureConnect,
			NodeID: node.ID,
		},
		connection: model.ConnectionState{
			InProgress: true,
			From:       node.HandlePosition(handle),
			FromHandle: handle,
			FromNode:   *node,
			FromPos:    handle.Side,
			To:         node.HandlePosition(handle),
		},
	}

	s.revision++
	return true
}

// completeKeyboardConnectLocked connects the remembered source to the
// focused node.
//
// The caller holds the lock.
func (s *Store) completeKeyboardConnectLocked(d *deferred) bool {
	source, ok := s.nodes[s.keyboard.sourceNodeID]
	if !ok {
		s.clearKeyboardModeLocked()
		return false
	}

	target, ok := s.nodes[s.focusedID]
	if !ok {
		// Nothing to connect to yet; stay in the mode.
		return true
	}

	handle, ok := s.keyboardTargetHandle(*target)
	if !ok {
		return true
	}

	if !s.connectionAllowedLocked(*source, handle.Type, *target) {
		return true
	}

	connection := model.Connection{
		Source:         source.ID,
		Target:         target.ID,
		SourceHandleID: handleIDPointer(s.keyboard.sourceHandle.ID),
		TargetHandleID: handleIDPointer(handle.ID),
	}

	// The host's handlers are consulted outside the lock, so that they may
	// call back into the store (REQ-EVENT-004).
	d.addPrepare(func() {
		modified := connection
		if validator := s.opts.Events.IsValidConnection; validator != nil {
			if !validator(connection) {
				s.applyLocked(func() { s.clearKeyboardModeLocked() })
				return
			}
		}
		if handler := s.opts.Events.OnBeforeConnect; handler != nil {
			result, allowed := handler(connection)
			if !allowed {
				s.applyLocked(func() { s.clearKeyboardModeLocked() })
				return
			}
			modified = result
		}

		s.applyLocked(func() {
			s.createEdgeLocked(modified)
			s.clearKeyboardModeLocked()
		})

		d.add(func() {
			if handler := s.opts.Events.OnConnect; handler != nil {
				handler(modified)
			}
		})
	})

	return true
}

// handleReconnectLocked starts or completes a keyboard reconnection.
//
// The caller holds the lock.
func (s *Store) handleReconnectLocked(ev model.KeyEvent, d *deferred) bool {
	if s.keyboard.kind == keyboardModeReconnect {
		return s.completeKeyboardReconnectLocked(d)
	}

	edge, ok := s.edges[s.focusedID]
	if !ok {
		return false
	}

	s.keyboard = keyboardMode{
		kind:         keyboardModeReconnect,
		edgeID:       edge.ID,
		reconnectEnd: "target",
	}

	s.revision++
	return true
}

// completeKeyboardReconnectLocked re-attaches the edge to the focused node.
//
// The caller holds the lock.
func (s *Store) completeKeyboardReconnectLocked(d *deferred) bool {
	edge, ok := s.edges[s.keyboard.edgeID]
	if !ok {
		s.clearKeyboardModeLocked()
		return false
	}

	node, ok := s.nodes[s.focusedID]
	if !ok {
		// Nothing to attach to yet; stay in the mode.
		return true
	}

	handle, ok := s.keyboardTargetHandle(*node)
	if !ok {
		return true
	}

	source, ok := s.nodes[edge.Source]
	if !ok {
		s.clearKeyboardModeLocked()
		return false
	}

	if !s.connectionAllowedLocked(*source, handle.Type, *node) {
		return true
	}

	connection := model.Connection{
		Source:         edge.Source,
		Target:         edge.Target,
		SourceHandleID: edge.SourceHandleID,
		TargetHandleID: edge.TargetHandleID,
	}

	switch s.keyboard.reconnectEnd {
	case "source":
		connection.Source = node.ID
		connection.SourceHandleID = handleIDPointer(handle.ID)
	default:
		connection.Target = node.ID
		connection.TargetHandleID = handleIDPointer(handle.ID)
	}

	// The host's handlers are consulted outside the lock, so that they may
	// call back into the store (REQ-EVENT-004).
	d.addPrepare(func() {
		modified := connection
		if validator := s.opts.Events.IsValidConnection; validator != nil {
			if !validator(connection) {
				s.applyLocked(func() { s.clearKeyboardModeLocked() })
				return
			}
		}
		if handler := s.opts.Events.OnBeforeReconnect; handler != nil {
			result, allowed := handler(*edge, connection)
			if !allowed {
				s.applyLocked(func() { s.clearKeyboardModeLocked() })
				return
			}
			modified = result
		}

		s.applyLocked(func() {
			s.updateEdgeLocked(edge.ID, modified)
			s.clearKeyboardModeLocked()
		})

		d.add(func() {
			if handler := s.opts.Events.OnReconnect; handler != nil {
				handler(*edge, modified)
			}
		})
		d.add(func() {
			if handler := s.opts.Events.OnReconnectEnd; handler != nil {
				handler(*edge, model.PointerEvent{})
			}
		})
	})

	return true
}

// handleResizeLocked turns the resize mode on and off.
//
// The caller holds the lock.
func (s *Store) handleResizeLocked(ev model.KeyEvent, d *deferred) bool {
	if s.keyboard.kind == keyboardModeResize {
		s.clearKeyboardModeLocked()
		return true
	}

	node, ok := s.nodes[s.focusedID]
	if !ok {
		return false
	}

	s.keyboard = keyboardMode{
		kind:   keyboardModeResize,
		nodeID: node.ID,
	}

	s.revision++
	return true
}

// resizeByKeyboardLocked resizes the node the resize mode is on.
//
// The caller holds the lock.
func (s *Store) resizeByKeyboardLocked(ev model.KeyEvent, dx, dy int) bool {
	node, ok := s.nodes[s.keyboard.nodeID]
	if !ok {
		s.clearKeyboardModeLocked()
		return false
	}

	step := s.opts.Interaction.KeyMap.MoveStep
	if ev.Mods.Has(model.ModShift) {
		step = s.opts.Interaction.KeyMap.MoveStepLarge
	}
	if step <= 0 {
		step = 1
	}

	size := node.EffectiveSize()
	resized := model.Dimensions{
		Width:  math.Max(2, size.Width+float64(dx)*step),
		Height: math.Max(2, size.Height+float64(dy)*step),
	}
	if resized == size {
		return true
	}

	node.Width = resized.Width
	node.Height = resized.Height
	s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{
		Kind:       model.ChangeDimensions,
		ID:         node.ID,
		Dimensions: &resized,
		Node:       node,
	})
	s.revision++

	return true
}

// clearKeyboardModeLocked leaves the keyboard gesture in progress, if any.
//
// The caller holds the lock.
func (s *Store) clearKeyboardModeLocked() {
	if s.keyboard.kind == keyboardModeConnect || s.keyboard.kind == keyboardModeReconnect {
		s.state = interactionState{}
	}
	s.keyboard = keyboardMode{}
}

// keyboardSourceHandle returns the handle a keyboard connection starts from.
//
// In strict mode that is the node's source handle; in loose mode it may be
// either.
func (s *Store) keyboardSourceHandle(node model.Node) (model.Handle, bool) {
	if s.opts.Interaction.ConnectionMode == model.ConnectionStrict {
		return node.FindHandle("", model.HandleSource)
	}
	if handle, ok := node.FindHandle("", model.HandleSource); ok {
		return handle, true
	}
	return node.FindHandle("", model.HandleTarget)
}

// keyboardTargetHandle returns the handle a keyboard connection ends on.
//
// A target handle is preferred, but a node that only has a source handle is
// still a candidate — the connection rules decide.
func (s *Store) keyboardTargetHandle(node model.Node) (model.Handle, bool) {
	if handle, ok := node.FindHandle("", model.HandleTarget); ok {
		return handle, true
	}
	return node.FindHandle("", model.HandleSource)
}
