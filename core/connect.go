package core

// connect.go — connecting nodes and reconnecting edges.
//
// A connection starts with a press on a handle and ends with a release. While
// it is in progress the engine tracks the source, the pointer and the handle
// under the pointer, and whether that handle would be accepted.

// connectStartLocked begins a connection from a handle.
//
// The caller holds the lock.
func (s *Store) connectStartLocked(target hit, ev PointerEvent, d *deferred) bool {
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
	if s.opts.Interaction.ConnectionMode == ConnectionStrict && handle.Type != HandleSource {
		return false
	}

	from := node.HandlePosition(handle)

	s.state = interactionState{
		gesture: Gesture{
			Kind:   GestureConnect,
			NodeID: node.ID,
		},
		connection: ConnectionState{
			InProgress: true,
			From:       from,
			FromHandle: handle,
			FromNode:   *node,
			FromPos:    handle.Side,
			To:         from,
			Pointer:    Point{X: ev.X, Y: ev.Y},
		},
	}

	snapshot := *node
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
func (s *Store) reconnectStartLocked(target hit, ev PointerEvent, d *deferred) bool {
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

	handleType := HandleSource
	if target.end == "target" {
		handleType = HandleTarget
	}

	handleID := edge.SourceHandleID
	from := source
	if handleType == HandleTarget {
		handleID = edge.TargetHandleID
		from = targetNode
	}

	handle, ok := from.FindHandle(derefString(handleID), handleType)
	if !ok {
		return false
	}

	point := from.HandlePosition(handle)

	s.state = interactionState{
		gesture: Gesture{
			Kind:   GestureReconnect,
			EdgeID: edge.ID,
		},
		reconnectEdge: edge.ID,
		reconnectEnd:  target.end,
		connection: ConnectionState{
			InProgress: true,
			From:       point,
			FromHandle: handle,
			FromNode:   *from,
			FromPos:    handle.Side,
			To:         point,
			Pointer:    Point{X: ev.X, Y: ev.Y},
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
func (s *Store) connectMoveLocked(ev PointerEvent, d *deferred) {
	flow := s.viewport.Unproject(Point{X: ev.X, Y: ev.Y})

	s.state.connection.To = flow
	s.state.connection.Pointer = Point{X: ev.X, Y: ev.Y}
	s.state.connection.ToHandle = nil
	s.state.connection.ToNode = nil
	s.state.connection.ToPos = nil
	s.state.connection.IsValid = nil

	target := s.hitTestLocked(Point{X: ev.X, Y: ev.Y})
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
	valid := s.connectionAllowedLocked(s.state.connection.FromNode, handle.Type, *node)

	s.state.connection.ToHandle = &handle
	s.state.connection.ToNode = node
	s.state.connection.ToPos = &position
	s.state.connection.IsValid = &valid
}

// connectEndLocked completes or cancels the connection.
//
// The caller holds the lock.
func (s *Store) connectEndLocked(ev PointerEvent, d *deferred) {
	state := s.state.connection
	reconnecting := s.state.gesture.Kind == GestureReconnect
	edgeID := s.state.reconnectEdge

	s.endGestureLocked()

	if reconnecting {
		s.finishReconnectLocked(state, edgeID, ev, d)
		return
	}
	s.finishConnectLocked(state, ev, d)
}

// finishConnectLocked creates the edge for a completed connection.
//
// The caller holds the lock.
func (s *Store) finishConnectLocked(state ConnectionState, ev PointerEvent, d *deferred) {
	if state.ToHandle == nil || state.ToNode == nil || state.IsValid == nil || !*state.IsValid {
		d.add(func() {
			if handler := s.opts.Events.OnConnectEnd; handler != nil {
				handler(state)
			}
		})
		return
	}

	connection := Connection{
		Source:         state.FromNode.ID,
		Target:         state.ToNode.ID,
		SourceHandleID: handleIDPointer(state.FromHandle.ID),
		TargetHandleID: handleIDPointer(state.ToHandle.ID),
	}

	if handler := s.opts.Events.OnBeforeConnect; handler != nil {
		modified, ok := handler(connection)
		if !ok {
			d.add(func() {
				if handler := s.opts.Events.OnConnectEnd; handler != nil {
					handler(state)
				}
			})
			return
		}
		connection = modified
	}

	edge := s.opts.Edges.Default
	edge.ID = ""
	edge.Source = connection.Source
	edge.Target = connection.Target
	edge.SourceHandleID = connection.SourceHandleID
	edge.TargetHandleID = connection.TargetHandleID

	if err := s.addEdgeLocked(edge); err != nil {
		d.add(func() {
			if handler := s.opts.Events.OnConnectEnd; handler != nil {
				handler(state)
			}
		})
		return
	}

	d.add(func() {
		if handler := s.opts.Events.OnConnect; handler != nil {
			handler(connection)
		}
	})
	d.add(func() {
		if handler := s.opts.Events.OnConnectEnd; handler != nil {
			handler(state)
		}
	})
}

// finishReconnectLocked re-attaches an edge to a new handle.
//
// The caller holds the lock.
func (s *Store) finishReconnectLocked(state ConnectionState, edgeID string, ev PointerEvent, d *deferred) {
	if state.ToHandle == nil || state.ToNode == nil || state.IsValid == nil || !*state.IsValid {
		d.add(func() {
			if handler := s.opts.Events.OnConnectEnd; handler != nil {
				handler(state)
			}
		})
		return
	}

	edge, ok := s.edges[edgeID]
	if !ok {
		return
	}

	connection := Connection{
		Source:         edge.Source,
		Target:         edge.Target,
		SourceHandleID: edge.SourceHandleID,
		TargetHandleID: edge.TargetHandleID,
	}

	if s.state.reconnectEnd == "target" {
		connection.Target = state.ToNode.ID
		connection.TargetHandleID = handleIDPointer(state.ToHandle.ID)
	} else {
		connection.Source = state.ToNode.ID
		connection.SourceHandleID = handleIDPointer(state.ToHandle.ID)
	}

	if handler := s.opts.Events.OnBeforeReconnect; handler != nil {
		modified, ok := handler(*edge, connection)
		if !ok {
			d.add(func() {
				if handler := s.opts.Events.OnConnectEnd; handler != nil {
					handler(state)
				}
			})
			return
		}
		connection = modified
	}

	updated := *edge
	updated.Source = connection.Source
	updated.Target = connection.Target
	updated.SourceHandleID = connection.SourceHandleID
	updated.TargetHandleID = connection.TargetHandleID

	s.edges[edgeID] = &updated
	s.pending.EdgeChanges = append(s.pending.EdgeChanges, Change{Kind: ChangeUpdate, ID: edgeID, Edge: &updated})
	s.revision++

	d.add(func() {
		if handler := s.opts.Events.OnReconnect; handler != nil {
			handler(updated, connection)
		}
	})
	d.add(func() {
		if handler := s.opts.Events.OnConnectEnd; handler != nil {
			handler(state)
		}
	})
}

// edgePressLocked handles a press on an edge: it selects the edge.
//
// The caller holds the lock.
func (s *Store) edgePressLocked(target hit, ev PointerEvent, d *deferred) bool {
	edge, ok := s.edges[target.edgeID]
	if !ok {
		return false
	}

	if s.opts.Interaction.ElementsSelectable && edge.IsEdgeSelectable(true) {
		switch {
		case s.modifierHeldLocked(ev, s.opts.Interaction.KeyMap.MultiSelect):
			if edge.Selected {
				s.setSelectionLocked(s.selection.Nodes, remove(s.selection.Edges, edge.ID))
			} else {
				s.setSelectionLocked(s.selection.Nodes, append(s.selection.Edges, edge.ID))
			}
		case s.modifierHeldLocked(ev, s.opts.Interaction.KeyMap.SelectionBox):
			if !edge.Selected {
				s.setSelectionLocked(s.selection.Nodes, append(s.selection.Edges, edge.ID))
			}
		default:
			if !edge.Selected {
				s.setSelectionLocked(nil, []string{edge.ID})
			}
		}
	}

	snapshot := *edge
	d.add(func() {
		if handler := s.opts.Events.OnEdgeClick; handler != nil {
			handler(snapshot, ev)
		}
	})
	return true
}

// connectionAllowedLocked reports whether a handle may be connected to.
//
// The caller holds the lock.
func (s *Store) connectionAllowedLocked(from Node, toType HandleType, to Node) bool {
	if s.opts.Interaction.ConnectionMode == ConnectionStrict {
		// In strict mode a source connects to a target and vice versa.
		if toType == fromHandleType(from) {
			return false
		}
	}

	connection := Connection{
		Source: from.ID,
		Target: to.ID,
	}

	if validator := s.opts.Events.IsValidConnection; validator != nil {
		return validator(connection)
	}
	return true
}

// fromHandleType returns the type of handle a node's connections start from.
func fromHandleType(node Node) HandleType {
	for _, handle := range node.EffectiveHandles() {
		if handle.Type == HandleSource {
			return HandleSource
		}
	}
	return HandleTarget
}

// handleIDPointer returns a pointer to a handle id, or nil for the default
// handle.
func handleIDPointer(id string) *string {
	if id == "" {
		return nil
	}
	return &id
}
