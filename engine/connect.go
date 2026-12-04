package engine

import "github.com/ben-coeppicus/bubbleflow/model"

// connect.go — connecting nodes and reconnecting edges.
//
// A connection starts with a press on a handle and ends with a release. While
// it is in progress the engine tracks the source, the pointer and the handle
// under the pointer, and whether that handle would be accepted.

// connectStartLocked begins a connection from a handle.
//
// A press on a source handle starts a connection; in loose mode a target
// handle may start one too (REQ-INPUT-060, REQ-INPUT-062).
//
// The caller holds the lock.
func (s *Store) connectStartLocked(target hit, ev model.PointerEvent, d *deferred) bool {
	node, ok := s.nodes[target.nodeID]
	if !ok {
		return false
	}
	if !node.IsConnectable(s.opts.Nodes.Connectable) {
		return false
	}

	handle, ok := node.FindHandle(target.handleID, target.handleType)
	if !ok {
		return false
	}

	// In strict mode a connection starts from a source handle. In loose mode
	// it may start from either.
	if s.opts.Interaction.ConnectionMode == model.ConnectionStrict && handle.Type != model.HandleSource {
		return false
	}

	from := node.HandlePosition(handle)

	s.state = interactionState{
		gesture: model.Gesture{
			Kind:   model.GestureConnect,
			NodeID: node.ID,
		},
		connection: model.ConnectionState{
			InProgress: true,
			From:       from,
			FromHandle: handle,
			FromNode:   *node,
			FromPos:    handle.Side,
			To:         from,
			Pointer:    model.Point{X: ev.X, Y: ev.Y},
		},
	}

	snapshot := node.Clone()
	d.add(func() {
		if handler := s.opts.Events.OnConnectStart; handler != nil {
			handler(snapshot, handle, ev)
		}
	})
	return true
}

// reconnectStartLocked begins a reconnect from an edge's endpoint anchor.
//
// The caller holds the lock.
func (s *Store) reconnectStartLocked(target hit, ev model.PointerEvent, d *deferred) bool {
	edge, ok := s.edges[target.edgeID]
	if !ok {
		return false
	}

	source, ok := s.nodes[edge.Source]
	if !ok {
		return false
	}
	targetNode, ok := s.nodes[edge.Target]
	if !ok {
		return false
	}

	handleType := model.HandleSource
	if target.end == "target" {
		handleType = model.HandleTarget
	}

	handleID := edge.SourceHandleID
	from := source
	if handleType == model.HandleTarget {
		handleID = edge.TargetHandleID
		from = targetNode
	}

	handle, ok := from.FindHandle(derefString(handleID), handleType)
	if !ok {
		return false
	}

	point := from.HandlePosition(handle)

	s.state = interactionState{
		gesture: model.Gesture{
			Kind:   model.GestureReconnect,
			EdgeID: edge.ID,
		},
		reconnectEdge: edge.ID,
		reconnectEnd:  target.end,
		connection: model.ConnectionState{
			InProgress: true,
			From:       point,
			FromHandle: handle,
			FromNode:   *from,
			FromPos:    handle.Side,
			To:         point,
			Pointer:    model.Point{X: ev.X, Y: ev.Y},
		},
	}

	d.add(func() {
		if handler := s.opts.Events.OnReconnectStart; handler != nil {
			handler(*edge, ev)
		}
	})
	return true
}

// connectMoveLocked updates the connection preview.
//
// The caller holds the lock.
func (s *Store) connectMoveLocked(ev model.PointerEvent, d *deferred) {
	flow := s.viewport.Unproject(model.Point{X: ev.X, Y: ev.Y})

	s.state.connection.To = flow
	s.state.connection.Pointer = model.Point{X: ev.X, Y: ev.Y}
	s.state.connection.ToHandle = nil
	s.state.connection.ToNode = nil
	s.state.connection.ToPos = nil
	s.state.connection.IsValid = nil

	target := s.hitTestLocked(model.Point{X: ev.X, Y: ev.Y})
	if target.kind != hitHandle {
		return
	}

	node, ok := s.nodes[target.nodeID]
	if !ok {
		return
	}
	handle, ok := node.FindHandle(target.handleID, target.handleType)
	if !ok {
		return
	}

	position := handle.Side

	s.state.connection.ToHandle = &handle
	s.state.connection.ToNode = node
	s.state.connection.ToPos = &position

	// A target the engine itself would refuse is marked invalid straight
	// away, so that the preview shows it (REQ-INPUT-064).
	if !s.connectionAllowedLocked(s.state.connection.FromNode, handle.Type, *node) {
		valid := false
		s.state.connection.IsValid = &valid
		return
	}

	// The host's validator is asked outside the lock, so that it may call
	// back into the store (REQ-EVENT-004).
	connection := model.Connection{
		Source:         s.state.connection.FromNode.ID,
		Target:         node.ID,
		SourceHandleID: handleIDPointer(s.state.connection.FromHandle.ID),
		TargetHandleID: handleIDPointer(handle.ID),
	}
	s.validateConnectionLocked(connection, d)
}

// validateConnectionLocked asks the host whether a connection is allowed.
//
// The validator is consulted whenever the gesture hovers a candidate target
// (REQ-EVENT-100).
//
// The answer arrives in the prepare phase, so it is not available
// synchronously: the caller either waits for the state to be filled in, or
// applies the answer itself.
//
// The caller holds the lock.
func (s *Store) validateConnectionLocked(connection model.Connection, d *deferred) {
	validator := s.opts.Events.IsValidConnection
	if validator == nil {
		return
	}

	d.addPrepare(func() {
		valid := validator(connection)
		s.applyLocked(func() {
			if !s.state.connection.InProgress {
				return
			}
			s.state.connection.IsValid = &valid
		})
	})
}

// connectEndLocked completes or cancels the connection.
//
// The caller holds the lock.
func (s *Store) connectEndLocked(ev model.PointerEvent, d *deferred) {
	state := s.state.connection
	reconnecting := s.state.gesture.Kind == model.GestureReconnect
	edgeID := s.state.reconnectEdge
	reconnectEnd := s.state.reconnectEnd

	s.endGestureLocked()

	if reconnecting {
		s.finishReconnectLocked(state, edgeID, reconnectEnd, ev, d)
		return
	}
	s.finishConnectLocked(state, ev, d)
}

// finishConnectLocked creates the edge for a completed connection.
//
// The host's `OnBeforeConnect` handler is consulted in the prepare phase, so
// that it runs outside the lock and may modify the connection or veto it
// (REQ-EVENT-041).
//
// The host's validator is consulted too, and a veto cancels the connection
// (REQ-INPUT-063). A self-connection is subject to the same rules as any
// other connection (REQ-INPUT-066).
//
// The caller holds the lock.
func (s *Store) finishConnectLocked(state model.ConnectionState, ev model.PointerEvent, d *deferred) {
	if state.ToHandle == nil || state.ToNode == nil {
		s.reportConnectEnd(state, d)
		return
	}

	// The connection mode still applies: in strict mode a source cannot
	// connect to another source.
	if !s.connectionAllowedLocked(state.FromNode, state.ToHandle.Type, *state.ToNode) {
		s.reportConnectEnd(state, d)
		return
	}

	connection := model.Connection{
		Source:         state.FromNode.ID,
		Target:         state.ToNode.ID,
		SourceHandleID: handleIDPointer(state.FromHandle.ID),
		TargetHandleID: handleIDPointer(state.ToHandle.ID),
	}

	d.addPrepare(func() {
		modified := connection
		if validator := s.opts.Events.IsValidConnection; validator != nil {
			if !validator(connection) {
				s.reportConnectEnd(state, d)
				return
			}
		}
		if handler := s.opts.Events.OnBeforeConnect; handler != nil {
			result, allowed := handler(connection)
			if !allowed {
				s.reportConnectEnd(state, d)
				return
			}
			modified = result
		}

		s.applyLocked(func() {
			s.createEdgeLocked(modified)
		})

		d.add(func() {
			if handler := s.opts.Events.OnConnect; handler != nil {
				handler(modified)
			}
		})
		s.reportConnectEnd(state, d)
	})
}

// reportConnectEnd queues the end-of-connection event.
func (s *Store) reportConnectEnd(state model.ConnectionState, d *deferred) {
	d.add(func() {
		if handler := s.opts.Events.OnConnectEnd; handler != nil {
			handler(state)
		}
	})
}

// createEdgeLocked adds the edge for a connection.
//
// The edge's endpoints come from the gesture, and the edge's other fields
// come from the default edge options (REQ-INPUT-068).
//
// The caller holds the lock.
func (s *Store) createEdgeLocked(connection model.Connection) {
	edge := s.opts.Edges.Default
	edge.ID = ""
	edge.Source = connection.Source
	edge.Target = connection.Target
	edge.SourceHandleID = connection.SourceHandleID
	edge.TargetHandleID = connection.TargetHandleID

	_ = s.addEdgeLocked(edge)
}

// finishReconnectLocked re-attaches an edge to a new handle.
//
// The end that is re-attached is the one the gesture started from, so
// dragging the target anchor moves the target and dragging the source anchor
// moves the source (REQ-INPUT-080).
//
// The host's `OnBeforeReconnect` handler is consulted in the prepare phase,
// and may veto the reconnect, which leaves the edge unchanged
// (REQ-INPUT-082, REQ-EVENT-051).
//
// The caller holds the lock.
func (s *Store) finishReconnectLocked(state model.ConnectionState, edgeID, reconnectEnd string, ev model.PointerEvent, d *deferred) {
	edge, ok := s.edges[edgeID]
	if !ok {
		s.reportReconnectEnd(*edge, ev, d)
		return
	}

	if state.ToHandle == nil || state.ToNode == nil {
		s.reportReconnectEnd(*edge, ev, d)
		return
	}

	if !s.connectionAllowedLocked(state.FromNode, state.ToHandle.Type, *state.ToNode) {
		s.reportReconnectEnd(*edge, ev, d)
		return
	}

	connection := model.Connection{
		Source:         edge.Source,
		Target:         edge.Target,
		SourceHandleID: edge.SourceHandleID,
		TargetHandleID: edge.TargetHandleID,
	}

	if reconnectEnd == "target" {
		connection.Target = state.ToNode.ID
		connection.TargetHandleID = handleIDPointer(state.ToHandle.ID)
	} else {
		connection.Source = state.ToNode.ID
		connection.SourceHandleID = handleIDPointer(state.ToHandle.ID)
	}

	d.addPrepare(func() {
		modified := connection
		if validator := s.opts.Events.IsValidConnection; validator != nil {
			if !validator(connection) {
				s.reportReconnectEnd(*edge, ev, d)
				return
			}
		}
		if handler := s.opts.Events.OnBeforeReconnect; handler != nil {
			result, allowed := handler(*edge, connection)
			if !allowed {
				s.reportReconnectEnd(*edge, ev, d)
				return
			}
			modified = result
		}

		s.applyLocked(func() {
			s.updateEdgeLocked(edgeID, modified)
		})

		d.add(func() {
			if handler := s.opts.Events.OnReconnect; handler != nil {
				handler(*edge, modified)
			}
		})
		s.reportReconnectEnd(*edge, ev, d)
	})
}

// reportReconnectEnd queues the end-of-reconnect event.
func (s *Store) reportReconnectEnd(edge model.Edge, ev model.PointerEvent, d *deferred) {
	d.add(func() {
		if handler := s.opts.Events.OnReconnectEnd; handler != nil {
			handler(edge, ev)
		}
	})
}

// updateEdgeLocked rewires an edge.
//
// The edge keeps its identity: only its endpoints change, so its label, its
// data and its id survive the reconnect (REQ-INPUT-081).
//
// The caller holds the lock.
func (s *Store) updateEdgeLocked(edgeID string, connection model.Connection) {
	edge, ok := s.edges[edgeID]
	if !ok {
		return
	}

	updated := *edge
	updated.Source = connection.Source
	updated.Target = connection.Target
	updated.SourceHandleID = connection.SourceHandleID
	updated.TargetHandleID = connection.TargetHandleID

	s.edges[edgeID] = &updated
	s.pending.EdgeChanges = append(s.pending.EdgeChanges, model.Change{
		Kind: model.ChangeUpdate,
		ID:   edgeID,
		Edge: &updated,
	})
	s.revision++
}

// edgePressLocked handles a press on an edge: it selects the edge.
//
// The caller holds the lock.
func (s *Store) edgePressLocked(target hit, ev model.PointerEvent, d *deferred) bool {
	edge, ok := s.edges[target.edgeID]
	if !ok {
		return false
	}

	if s.opts.Interaction.ElementsSelectable && edge.IsEdgeSelectable(true) {
		switch {
		case s.modifierHeldLocked(ev, s.opts.Interaction.KeyMap.SelectionBox):
			if !edge.Selected {
				s.setSelectionLocked(s.selection.Nodes, append(s.selection.Edges, edge.ID))
			}
		case s.modifierHeldLocked(ev, s.opts.Interaction.KeyMap.MultiSelect):
			if edge.Selected {
				s.setSelectionLocked(s.selection.Nodes, remove(s.selection.Edges, edge.ID))
			} else {
				s.setSelectionLocked(s.selection.Nodes, append(s.selection.Edges, edge.ID))
			}
		default:
			if !edge.Selected {
				s.setSelectionLocked(nil, []string{edge.ID})
			}
		}
	}

	snapshot := edge.Clone()
	d.add(func() {
		if handler := s.opts.Events.OnEdgeClick; handler != nil {
			handler(snapshot, ev)
		}
	})
	return true
}

// connectionAllowedLocked reports whether a handle may be connected to.
//
// The host's validator is not consulted here: it is asked in the prepare
// phase, outside the lock.
//
// The caller holds the lock.
func (s *Store) connectionAllowedLocked(from model.Node, toType model.HandleType, to model.Node) bool {
	if s.opts.Interaction.ConnectionMode == model.ConnectionStrict {
		// In strict mode a source connects to a target and vice versa.
		if toType == fromHandleType(from) {
			return false
		}
	}
	return true
}

// fromHandleType returns the type of handle a node's connections start from.
func fromHandleType(node model.Node) model.HandleType {
	for _, handle := range node.EffectiveHandles() {
		if handle.Type == model.HandleSource {
			return model.HandleSource
		}
	}
	return model.HandleTarget
}

// handleIDPointer returns a pointer to a handle id, or nil for the default
// handle.
func handleIDPointer(id string) *string {
	if id == "" {
		return nil
	}
	return &id
}
