package core

// This file holds the interaction machine: the shared state, the dispatch and
// the gesture lifecycle. Each gesture lives in its own file:
//
//	drag.go      dragging nodes
//	pan.go       panning the viewport
//	select.go    rubber-band selection
//	connect.go   connecting and reconnecting
//	resize.go    resizing nodes
//	keyboard.go  key bindings
//
// hit.go holds the hit-testing that decides which gesture a pointer event
// starts.

// interactionState is the mutable state of the interaction machine. Exactly
// one gesture is in progress at a time.
type interactionState struct {
	gesture Gesture

	// drag
	dragAnchor  Point
	dragStart   map[string]Point
	dragPrimary string
	dragActive  bool

	// pan
	panAnchor   Point
	panViewport Viewport
	panActive   bool

	// selection
	selectAnchor Point
	selectRect   Rect
	selectStart  Selection

	// connect
	connection    ConnectionState
	reconnectEdge string
	reconnectEnd  string

	// resize
	resizeNode   string
	resizeCorner ResizeCorner
	resizeStart  Dimensions
	resizeAnchor Point

	// moving reports whether the viewport is being moved by a gesture, which
	// is what distinguishes a move gesture from a programmatic change.
	moving bool

	// secondary is what a secondary (right) click landed on, and
	// secondarySet says whether there was one.
	secondary    SecondaryTarget
	secondarySet bool
}

// secondaryTargetLocked describes what a hit landed on, for a secondary
// click.
//
// The caller holds the lock.
func (s *Store) secondaryTargetLocked(target hit) SecondaryTarget {
	switch target.kind {
	case hitNode:
		if node, ok := s.nodes[target.nodeID]; ok {
			return SecondaryTarget{Kind: SecondaryTargetNode, Node: *node}
		}
	case hitEdge:
		if edge, ok := s.edges[target.edgeID]; ok {
			return SecondaryTarget{Kind: SecondaryTargetEdge, Edge: *edge}
		}
	}
	return SecondaryTarget{Kind: SecondaryTargetPane}
}

// deferred collects the callbacks that must run once the store's lock has been
// released. Handlers may call back into the store, so they must never run
// while the lock is held (REQ-EVENT-004).
//
// The callbacks come in two phases:
//
//   - the *prepare* phase runs first. A prepare callback asks the host a
//     question — may this connection be made, may these elements be deleted —
//     and applies the answer. It is the only phase that mutates the store,
//     and it takes the lock itself.
//   - the *commit* phase runs afterwards and reports what happened.
type deferred struct {
	prepare []func()
	commit  []func()
}

// addPrepare appends a callback to the prepare phase.
func (d *deferred) addPrepare(fn func()) {
	if fn != nil && d != nil {
		d.prepare = append(d.prepare, fn)
	}
}

// add appends a callback to the commit phase.
func (d *deferred) add(fn func()) {
	if fn != nil && d != nil {
		d.commit = append(d.commit, fn)
	}
}

// runPrepare executes the prepare callbacks in order.
//
// The caller must not hold the lock.
func (d deferred) runPrepare() {
	for _, fn := range d.prepare {
		fn()
	}
}

// HandlePointer feeds a pointer event to the interaction machine.
//
// It reports whether the flow consumed the event. A host that draws its own
// chrome should resolve chrome hits first and only forward the events it did
// not consume.
func (s *Store) HandlePointer(ev PointerEvent) bool {
	if !s.opts.Interaction.EnableMouse {
		return false
	}

	handled := false
	s.withLock(func(d *deferred) {
		handled = s.pointerLocked(ev, d)
	})
	return handled
}

// withLock runs fn while the store's lock is held, then releases the lock,
// runs the queued callbacks and publishes the changes.
//
// The lock is always released, even if fn panics: a host handler that panics
// propagates the panic (REQ-EVENT-005), but it must not leave the store
// unusable.
//
// The prepare phase runs first and outside the lock, so that a host handler
// may call back into the store.
func (s *Store) withLock(fn func(d *deferred)) {
	s.mu.Lock()

	var d deferred
	func() {
		defer s.mu.Unlock()

		fn(&d)
	}()

	// The prepare phase asks the host and applies the answer. It runs
	// outside the lock.
	d.runPrepare()

	// The commit phase reports what happened.
	s.mu.Lock()
	s.events = append(s.events, d.commit...)
	s.mu.Unlock()

	s.runEvents()
	s.publish()
}

// applyLocked runs fn with the store's lock held.
//
// It is how a prepare callback applies the host's answer.
func (s *Store) applyLocked(fn func()) {
	s.mu.Lock()
	fn()
	s.mu.Unlock()
}

// runEvents runs the callbacks queued while the lock was held.
//
// The caller must not hold the lock.
func (s *Store) runEvents() {
	s.mu.Lock()
	events := s.events
	s.events = nil
	s.mu.Unlock()

	for _, fn := range events {
		fn()
	}
}

// queueEventLocked queues a callback to run once the lock is released.
//
// The caller must hold the lock.
func (s *Store) queueEventLocked(fn func()) {
	if fn != nil {
		s.events = append(s.events, fn)
	}
}

// pointerLocked dispatches a pointer event. The caller holds the lock.
func (s *Store) pointerLocked(ev PointerEvent, d *deferred) bool {
	s.pointer = Point{X: ev.X, Y: ev.Y}
	s.pointerMods = ev.Mods

	switch ev.Kind {
	case PointerDown:
		return s.onPointerDownLocked(ev, d)
	case PointerMove:
		return s.onPointerMoveLocked(ev, d)
	case PointerUp:
		return s.onPointerUpLocked(ev, d)
	case PointerWheel:
		return s.onPointerWheelLocked(ev, d)
	case PointerDoubleClick:
		return s.onPointerDoubleClickLocked(ev, d)
	}
	return false
}

// onPointerDownLocked resolves what was pressed and starts the gesture.
//
// The caller holds the lock.
func (s *Store) onPointerDownLocked(ev PointerEvent, d *deferred) bool {
	// The middle and right buttons always pan (REQ-INPUT-042). A right
	// click that does not move is a secondary click.
	if ev.Button == MouseMiddle || ev.Button == MouseRight {
		target := s.hitTestLocked(Point{X: ev.X, Y: ev.Y})
		started := s.panePressLocked(ev, d)
		if started && ev.Button == MouseRight {
			s.state.secondary = s.secondaryTargetLocked(target)
			s.state.secondarySet = true
		}
		return started
	}

	target := s.hitTestLocked(Point{X: ev.X, Y: ev.Y})

	// The pan-activation key turns any press into a pan, whatever is
	// under it (REQ-INPUT-004).
	if s.panActivationHeldLocked() {
		return s.panePressLocked(ev, d)
	}

	// While the graph is locked, no pointer gesture changes it. Panning and
	// zooming still work, so that the graph can be inspected
	// (REQ-CHROME-013).
	if !s.interactive {
		switch target.kind {
		case hitResize, hitReconnect, hitHandle, hitNode, hitEdge:
			return false
		}
	}

	switch target.kind {
	case hitResize:
		return s.resizeStartLocked(target, ev)
	case hitReconnect:
		return s.reconnectStartLocked(target, ev, d)
	case hitHandle:
		if s.connectStartLocked(target, ev, d) {
			return true
		}
		// A target handle in strict mode selects the node instead.
		return s.nodePressLocked(target, ev, d)
	case hitNode:
		return s.nodePressLocked(target, ev, d)
	case hitEdge:
		return s.edgePressLocked(target, ev, d)
	default:
		return s.panePressLocked(ev, d)
	}
}

// onPointerWheelLocked zooms or pans.
//
// The caller holds the lock.
func (s *Store) onPointerWheelLocked(ev PointerEvent, d *deferred) bool {
	// A click on the chrome is not the graph's business; the host resolves
	// chrome before the event reaches the engine.

	switch {
	case s.opts.Interaction.ZoomOnScroll:
		factor := s.opts.Viewport.WheelZoomStep
		if ev.Mods.Has(ModCtrl) || ev.Mods.Has(ModSuper) {
			// The zoom activation key allows zooming even when the wheel
			// pans.
			s.zoomAtLocked(factor, Point{X: ev.X, Y: ev.Y})
			return true
		}
		s.zoomAtLocked(factor, Point{X: ev.X, Y: ev.Y})
		return true

	case s.opts.Interaction.PanOnScroll:
		s.panByWheelLocked(ev)
		return true
	}

	return false
}

// zoomAtLocked multiplies the zoom, keeping the given screen point fixed.
//
// The caller holds the lock.
func (s *Store) zoomAtLocked(factor float64, anchor Point) {
	before := s.viewport.Zoom
	if before == 0 {
		return
	}

	after := clampFloat(before*factor, s.opts.Viewport.MinZoom, s.opts.Viewport.MaxZoom)
	if after == before {
		return
	}

	flow := s.viewport.Unproject(anchor)
	s.setViewportLocked(Viewport{
		X:    anchor.X - flow.X*after,
		Y:    anchor.Y - flow.Y*after,
		Zoom: after,
	})
}

// panByWheelLocked pans the viewport with the wheel.
//
// The caller holds the lock.
func (s *Store) panByWheelLocked(ev PointerEvent) {
	deltaX, deltaY := 0.0, 0.0

	switch s.opts.Interaction.PanOnScrollMode {
	case PanScrollVertical:
		deltaY = float64(ev.Count)
	case PanScrollHorizontal:
		deltaX = float64(ev.Count)
	default:
		deltaX = float64(ev.Count)
		deltaY = float64(ev.Count)
	}

	viewport := s.viewport
	viewport.X += deltaX
	viewport.Y += deltaY
	s.applyTranslateExtentLocked(&viewport)
	s.setViewportLocked(viewport)
}

// onPointerDoubleClickLocked handles a double click.
//
// A double click on empty canvas zooms in; a double click on a node selects
// it and reports it to the host (REQ-EVENT-021).
//
// The caller holds the lock.
func (s *Store) onPointerDoubleClickLocked(ev PointerEvent, d *deferred) bool {
	target := s.hitTestLocked(Point{X: ev.X, Y: ev.Y})

	if target.kind == hitNode {
		node, ok := s.nodes[target.nodeID]
		if !ok {
			return false
		}
		if s.opts.Interaction.ElementsSelectable && node.IsSelectable(true) {
			s.applyNodeSelectionLocked(node.ID, ev)
		}
		snapshot := *node
		d.add(func() {
			if handler := s.opts.Events.OnNodeDoubleClick; handler != nil {
				handler(snapshot, ev)
			}
		})
		return true
	}

	if !s.opts.Interaction.ZoomOnDoubleClick {
		return false
	}
	if target.kind != hitPane {
		return false
	}

	s.zoomAtLocked(s.opts.Viewport.ZoomStep, Point{X: ev.X, Y: ev.Y})
	return true
}

// onPointerMoveLocked routes a movement to whichever gesture is in progress,
// or updates the hover state.
func (s *Store) onPointerMoveLocked(ev PointerEvent, d *deferred) bool {
	switch s.state.gesture.Kind {
	case GestureDragNodes:
		s.dragMoveLocked(ev, d)
		return true
	case GesturePan:
		s.panMoveLocked(ev)
		return true
	case GestureSelect:
		s.selectMoveLocked(ev, d)
		return true
	case GestureConnect, GestureReconnect:
		s.connectMoveLocked(ev, d)
		return true
	case GestureResize:
		s.resizeMoveLocked(ev, d)
		return true
	}

	s.updateHoverLocked(ev, d)
	return false
}

// onPointerUpLocked ends the gesture in progress.
func (s *Store) onPointerUpLocked(ev PointerEvent, d *deferred) bool {
	switch s.state.gesture.Kind {
	case GestureDragNodes:
		s.dragEndLocked(ev, d)
		return true
	case GesturePan:
		s.panEndLocked(ev, d)
		return true
	case GestureSelect:
		s.selectEndLocked(ev, d)
		return true
	case GestureConnect, GestureReconnect:
		s.connectEndLocked(ev, d)
		return true
	case GestureResize:
		s.resizeEndLocked(ev, d)
		return true
	}
	return false
}

// updateHoverLocked reports the element under the pointer, but only when it
// changes.
func (s *Store) updateHoverLocked(ev PointerEvent, d *deferred) {
	target := s.hitTestLocked(Point{X: ev.X, Y: ev.Y})

	nodeID, edgeID := "", ""
	switch target.kind {
	case hitNode:
		nodeID = target.nodeID
	case hitHandle:
		nodeID = target.nodeID
	case hitEdge:
		edgeID = target.edgeID
	}

	// An anchor hovers its edge, so that the anchor becomes live and can
	// be pressed.
	if anchor, ok := s.hitReconnectAnchorLocked(s.viewport.Unproject(Point{X: ev.X, Y: ev.Y}), false); ok {
		edgeID = anchor.edgeID
		nodeID = ""
	}

	if nodeID != s.hoverNodeID {
		previous := s.hoverNodeID
		s.hoverNodeID = nodeID
		if previous != "" {
			if node, ok := s.nodes[previous]; ok {
				snapshot := *node
				d.add(func() {
					if handler := s.opts.Events.OnNodePointerLeave; handler != nil {
						handler(snapshot, ev)
					}
				})
			}
		}
		if nodeID != "" {
			if node, ok := s.nodes[nodeID]; ok {
				snapshot := *node
				d.add(func() {
					if handler := s.opts.Events.OnNodePointerEnter; handler != nil {
						handler(snapshot, ev)
					}
				})
			}
		}
	}

	if edgeID != s.hoverEdgeID {
		previous := s.hoverEdgeID
		s.hoverEdgeID = edgeID
		if previous != "" {
			if edge, ok := s.edges[previous]; ok {
				snapshot := *edge
				d.add(func() {
					if handler := s.opts.Events.OnEdgePointerLeave; handler != nil {
						handler(snapshot, ev)
					}
				})
			}
		}
		if edgeID != "" {
			if edge, ok := s.edges[edgeID]; ok {
				snapshot := *edge
				d.add(func() {
					if handler := s.opts.Events.OnEdgePointerEnter; handler != nil {
						handler(snapshot, ev)
					}
				})
			}
		}
	}
}

// endGestureLocked clears the gesture state.
func (s *Store) endGestureLocked() {
	s.state = interactionState{}
}

// cancelGestureLocked abandons the gesture in progress and restores whatever
// the gesture had changed.
//
// Every gesture can be cancelled: a drag puts the nodes back, a resize puts
// the size back, a pan puts the viewport back and a rubber band puts the
// selection back (REQ-KEYS-009).
func (s *Store) cancelGestureLocked(d *deferred) {
	switch s.state.gesture.Kind {
	case GestureDragNodes:
		for id, position := range s.state.dragStart {
			node, ok := s.nodes[id]
			if !ok {
				continue
			}
			node.Position = position
			node.Dragging = false
			s.pending.NodeChanges = append(s.pending.NodeChanges, Change{
				Kind:     ChangePosition,
				ID:       id,
				Position: &position,
				Node:     node,
			})
		}
		s.revision++

		if s.state.dragPrimary != "" {
			if node, ok := s.nodes[s.state.dragPrimary]; ok {
				snapshot := *node
				d.add(func() {
					if handler := s.opts.Events.OnNodeDragStop; handler != nil {
						handler(snapshot, PointerEvent{})
					}
				})
			}
		}

	case GestureResize:
		if node, ok := s.nodes[s.state.resizeNode]; ok {
			node.Width = s.state.resizeStart.Width
			node.Height = s.state.resizeStart.Height
			node.Resizing = false
			s.pending.NodeChanges = append(s.pending.NodeChanges, Change{
				Kind:       ChangeDimensions,
				ID:         node.ID,
				Dimensions: &Dimensions{Width: node.Width, Height: node.Height},
				Node:       node,
			})
			s.revision++
		}

	case GesturePan:
		s.setViewportLocked(s.state.panViewport)
		s.endMoveLocked(d)

	case GestureSelect:
		s.setSelectionLocked(s.state.selectStart.Nodes, s.state.selectStart.Edges)

	case GestureConnect, GestureReconnect:
		s.state.connection = ConnectionState{}
	}

	s.endGestureLocked()
}
