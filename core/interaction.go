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

	// selection
	selectAnchor Point
	selectRect   Rect

	// connect
	connection    ConnectionState
	reconnectEdge string
	reconnectEnd  string

	// resize
	resizeNode   string
	resizeCorner Position
	resizeStart  Dimensions
	resizeAnchor Point
}

// deferred collects the callbacks that must run once the store's lock has been
// released. Handlers may call back into the store, so they must never run
// while the lock is held.
type deferred []func()

// add appends a callback, ignoring nil ones.
func (d *deferred) add(fn func()) {
	if fn != nil {
		*d = append(*d, fn)
	}
}

// run executes the collected callbacks in order.
func (d deferred) run() {
	for _, fn := range d {
		fn()
	}
}

// HandlePointer feeds a pointer event to the interaction machine.
//
// It reports whether the flow consumed the event. A host that draws its own
// chrome should resolve chrome hits first and only forward the events it did
// not consume.
func (s *Store) HandlePointer(ev PointerEvent) bool {
	if !s.opts.Interaction.EnableMouse && ev.Kind != PointerWheel {
		return false
	}

	s.mu.Lock()
	var d deferred
	handled := s.pointerLocked(ev, &d)
	s.mu.Unlock()

	d.run()
	s.publish()
	return handled
}

// pointerLocked dispatches a pointer event. The caller holds the lock.
func (s *Store) pointerLocked(ev PointerEvent, d *deferred) bool {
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
	target := s.hitTestLocked(Point{X: ev.X, Y: ev.Y})

	switch target.kind {
	case hitResize:
		return s.resizeStartLocked(target, ev)
	case hitReconnect:
		return s.reconnectStartLocked(target, ev, d)
	case hitHandle:
		return s.connectStartLocked(target, ev, d)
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

// onPointerDoubleClickLocked zooms in on empty canvas.
//
// The caller holds the lock.
func (s *Store) onPointerDoubleClickLocked(ev PointerEvent, d *deferred) bool {
	if !s.opts.Interaction.ZoomOnDoubleClick {
		return false
	}

	target := s.hitTestLocked(Point{X: ev.X, Y: ev.Y})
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
		s.panEndLocked()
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
func (s *Store) cancelGestureLocked() {
	switch s.state.gesture.Kind {
	case GestureDragNodes:
		for id, position := range s.state.dragStart {
			node, ok := s.nodes[id]
			if !ok {
				continue
			}
			node.Position = position
			node.Dragging = false
		}
	case GestureConnect, GestureReconnect:
		s.state.connection = ConnectionState{}
	}
	s.endGestureLocked()
}
