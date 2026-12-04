package engine

import "github.com/ben-coeppicus/bubbleflow/model"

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
	gesture model.Gesture

	// drag
	dragAnchor  model.Point
	dragStart   map[string]model.Point
	dragPrimary string
	dragActive  bool

	// pan
	panAnchor   model.Point
	panViewport model.Viewport
	panActive   bool

	// panButton is the mouse button that started the pan. It is the left
	// button for a normal pane press, and the middle or right button for
	// a button pan (REQ-INPUT-042).
	panButton model.MouseButton

	// selection
	selectAnchor model.Point
	selectRect   model.Rect
	selectStart  model.Selection

	// connect
	connection    model.ConnectionState
	reconnectEdge string
	reconnectEnd  string

	// resize
	resizeNode   string
	resizeCorner model.ResizeCorner
	resizeStart  model.Dimensions
	resizeAnchor model.Point

	// moving reports whether the viewport is being moved by a gesture, which
	// is what distinguishes a move gesture from a programmatic change.
	moving bool

	// secondary is what a secondary (right) click landed on, and
	// secondarySet says whether there was one.
	secondary    model.SecondaryTarget
	secondarySet bool

	// clickConnect is a connection that is waiting for its second click.
	//
	// In click-to-connect mode a press on a source handle starts a connection
	// that persists after the release, and the next press on a target handle
	// completes it (REQ-INPUT-067).
	clickConnect    model.ConnectionState
	clickConnectSet bool
}

// secondaryTargetLocked describes what a hit landed on, for a secondary
// click.
//
// The caller holds the lock.
func (s *Store) secondaryTargetLocked(target hit) model.SecondaryTarget {
	switch target.kind {
	case hitNode:
		if node, ok := s.nodes[target.nodeID]; ok {
			return model.SecondaryTarget{Kind: model.SecondaryTargetNode, Node: *node}
		}
	case hitEdge:
		if edge, ok := s.edges[target.edgeID]; ok {
			return model.SecondaryTarget{Kind: model.SecondaryTargetEdge, Edge: *edge}
		}
	}
	return model.SecondaryTarget{Kind: model.SecondaryTargetPane}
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
//
// The event is a [model.PointerEvent] and nothing else: the machine is driven
// exclusively by that type, and the position it carries is in screen cells,
// which the engine converts to flow space with the current viewport
// (REQ-INPUT-001, REQ-INPUT-003, REQ-STORE-041, REQ-STORE-042).
func (s *Store) HandlePointer(ev model.PointerEvent) bool {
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
//
// The event's kind decides which gesture the event feeds: a press starts one,
// a move drives it, a release ends it, and the wheel and the double click
// have their own handlers (REQ-INPUT-002).
func (s *Store) pointerLocked(ev model.PointerEvent, d *deferred) bool {
	s.pointer = model.Point{X: ev.X, Y: ev.Y}
	s.pointerMods = ev.Mods

	switch ev.Kind {
	case model.PointerDown:
		return s.onPointerDownLocked(ev, d)
	case model.PointerMove:
		return s.onPointerMoveLocked(ev, d)
	case model.PointerUp:
		return s.onPointerUpLocked(ev, d)
	case model.PointerWheel:
		return s.onPointerWheelLocked(ev, d)
	case model.PointerDoubleClick:
		return s.onPointerDoubleClickLocked(ev, d)
	}
	return false
}

// onPointerDownLocked resolves what was pressed and starts the gesture.
//
// The caller holds the lock.
func (s *Store) onPointerDownLocked(ev model.PointerEvent, d *deferred) bool {
	// The middle and right buttons always pan, whatever `PanOnDrag` says and
	// whatever modifier is held (REQ-INPUT-042). A right click that does not
	// move is a secondary click (REQ-INPUT-130, REQ-INPUT-131).
	if ev.Button == model.MouseMiddle || ev.Button == model.MouseRight {
		target := s.hitTestLocked(model.Point{X: ev.X, Y: ev.Y})
		s.buttonPanStartLocked(ev)
		if ev.Button == model.MouseRight {
			s.state.secondary = s.secondaryTargetLocked(target)
			s.state.secondarySet = true
		}
		return true
	}

	target := s.hitTestLocked(model.Point{X: ev.X, Y: ev.Y})

	// The pan-activation key turns any press into a pan, whatever is
	// under it (REQ-INPUT-004).
	if s.panActivationHeldLocked() {
		return s.panePressLocked(ev, d)
	}

	// A press on the graph moves the focus onto the element under the
	// pointer, so that the pointer and the keyboard leave the flow in the
	// same state (REQ-KEYS-013).
	s.focusTargetLocked(target)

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
		// In click-to-connect mode a press on a handle starts a
		// connection that persists until the next press (REQ-INPUT-067).
		if s.opts.Interaction.ClickConnect {
			if s.clickConnectPressLocked(target, ev, d) {
				return true
			}
		}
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
		// A press on the pane cancels a pending click connection.
		s.cancelClickConnectLocked()
		// A press that hits nothing else targets the pane: it is where
		// panning and the rubber band start (REQ-INPUT-015).
		return s.panePressLocked(ev, d)
	}
}

// focusTargetLocked moves the element focus onto the element under the
// pointer.
//
// A press on the graph takes the focus off the chrome — the same way `Tab`
// does — and puts it on the element that was pressed, so that the pointer and
// the keyboard leave the flow in the same state (REQ-KEYS-013).
//
// An element that cannot be focused is not focused: the pointer and the
// keyboard agree on which elements can hold the focus.
//
// The caller holds the lock.
func (s *Store) focusTargetLocked(target hit) {
	switch target.kind {
	case hitNode, hitHandle, hitResize:
		s.focusElementLocked(target.nodeID)
	case hitEdge, hitReconnect:
		s.focusElementLocked(target.edgeID)
	}
}

// focusElementLocked moves the element focus to an element.
//
// The chrome focus goes with it: the graph and the chrome do not hold the
// focus at the same time (REQ-CHROME-012).
//
// The caller holds the lock.
func (s *Store) focusElementLocked(id string) {
	if id == "" {
		return
	}

	if node, ok := s.nodes[id]; ok {
		if !node.IsFocusable(s.opts.Nodes.Focusable) {
			return
		}
	} else if _, ok := s.edges[id]; !ok {
		return
	}

	if s.focusedID == id && s.chromeFocus == "" {
		return
	}

	s.focusedID = id
	s.chromeFocus = ""
	s.revision++
}

// clickConnectPressLocked handles a press on a handle in click-to-connect
// mode.
//
// The first press on a source handle starts a connection that persists after
// the release. The next press on a target handle completes it. Pressing the
// source handle again, or pressing anything else, cancels it
// (REQ-INPUT-067).
//
// The caller holds the lock.
func (s *Store) clickConnectPressLocked(target hit, ev model.PointerEvent, d *deferred) bool {
	node, ok := s.nodes[target.nodeID]
	if !ok {
		return false
	}
	handle, ok := node.FindHandle(target.handleID, target.handleType)
	if !ok {
		return false
	}

	// A pending connection is waiting for its target.
	if s.state.clickConnectSet {
		pending := s.state.clickConnect
		s.state.clickConnectSet = false

		// Pressing the source handle again cancels the connection.
		if pending.FromNode.ID == node.ID && pending.FromHandle.ID == handle.ID {
			s.reportConnectEnd(pending, d)
			return true
		}

		// The target must be a target handle, and the engine must allow
		// the connection.
		if handle.Type != model.HandleTarget || !s.connectionAllowedLocked(pending.FromNode, handle.Type, *node) {
			s.reportConnectEnd(pending, d)
			return true
		}

		completed := pending
		completed.ToHandle = &handle
		completed.ToNode = node
		completed.To = node.HandlePosition(handle)
		completed.ToPos = &handle.Side
		completed.Pointer = model.Point{X: ev.X, Y: ev.Y}

		s.finishConnectLocked(completed, ev, d)
		return true
	}

	// The first press starts a connection from a source handle.
	if s.opts.Interaction.ConnectionMode == model.ConnectionStrict && handle.Type != model.HandleSource {
		return false
	}
	if !node.IsConnectable(s.opts.Nodes.Connectable) {
		return false
	}

	from := node.HandlePosition(handle)

	s.state.clickConnect = model.ConnectionState{
		InProgress: true,
		From:       from,
		FromHandle: handle,
		FromNode:   node.Clone(),
		FromPos:    handle.Side,
		To:         from,
		Pointer:    model.Point{X: ev.X, Y: ev.Y},
	}
	s.state.clickConnectSet = true

	snapshot := node.Clone()
	d.add(func() {
		if handler := s.opts.Events.OnConnectStart; handler != nil {
			handler(snapshot, handle, ev)
		}
	})

	return true
}

// cancelClickConnectLocked cancels a pending click connection.
//
// The caller holds the lock.
func (s *Store) cancelClickConnectLocked() {
	s.state.clickConnectSet = false
}

// onPointerWheelLocked zooms or pans.
//
// The caller holds the lock.
func (s *Store) onPointerWheelLocked(ev model.PointerEvent, d *deferred) bool {
	// A click on the chrome is not the graph's business; the host resolves
	// chrome before the event reaches the engine.

	switch {
	case s.opts.Interaction.ZoomOnScroll:
		factor := s.opts.Viewport.WheelZoomStep

		// A wheel down zooms out, a wheel up zooms in. The count is
		// negative for a wheel down (REQ-VIEW-040).
		if ev.Count < 0 {
			factor = 1 / factor
		}

		// The zoom activation key allows zooming even when the wheel
		// pans (REQ-VIEW-043).
		if s.zoomActivationHeldLocked(ev) {
			s.zoomAtLocked(factor, model.Point{X: ev.X, Y: ev.Y})
			return true
		}

		s.zoomAtLocked(factor, model.Point{X: ev.X, Y: ev.Y})
		return true

	case s.opts.Interaction.PanOnScroll:
		// The zoom activation key overrides the pan: holding it zooms
		// even when ZoomOnScroll is false (REQ-VIEW-043).
		if s.zoomActivationHeldLocked(ev) {
			factor := s.opts.Viewport.WheelZoomStep
			if ev.Count < 0 {
				factor = 1 / factor
			}
			s.zoomAtLocked(factor, model.Point{X: ev.X, Y: ev.Y})
			return true
		}

		s.panByWheelLocked(ev)
		return true
	}

	return false
}

// zoomActivationHeldLocked reports whether the zoom activation key was held.
//
// The key list comes from the key map, so a host can rebind it or clear it
// to disable the behaviour (REQ-VIEW-043).
//
// The caller holds the lock.
func (s *Store) zoomActivationHeldLocked(ev model.PointerEvent) bool {
	return s.modifierHeldLocked(ev, s.opts.Interaction.KeyMap.ZoomActivation)
}

// zoomAtLocked multiplies the zoom, keeping the given screen point fixed.
//
// The caller holds the lock.
func (s *Store) zoomAtLocked(factor float64, anchor model.Point) {
	before := s.viewport.Zoom
	if before == 0 {
		return
	}

	after := model.Clamp(before*factor, s.opts.Viewport.MinZoom, s.opts.Viewport.MaxZoom)
	if after == before {
		return
	}

	flow := s.viewport.Unproject(anchor)
	s.setViewportLocked(model.Viewport{
		X:    anchor.X - flow.X*after,
		Y:    anchor.Y - flow.Y*after,
		Zoom: after,
	})
}

// panByWheelLocked pans the viewport with the wheel.
//
// The delta is scaled by the zoom, so that the content under the pointer
// moves with it (REQ-VIEW-041).
//
// The caller holds the lock.
func (s *Store) panByWheelLocked(ev model.PointerEvent) {
	deltaX, deltaY := 0.0, 0.0

	switch s.opts.Interaction.PanOnScrollMode {
	case model.PanScrollVertical:
		deltaY = float64(ev.Count)
	case model.PanScrollHorizontal:
		deltaX = float64(ev.Count)
	default:
		deltaX = float64(ev.Count)
		deltaY = float64(ev.Count)
	}

	viewport := s.viewport
	viewport.X += deltaX * viewport.Zoom
	viewport.Y += deltaY * viewport.Zoom
	s.applyTranslateExtentLocked(&viewport)
	s.setViewportLocked(viewport)
}

// onPointerDoubleClickLocked handles a double click.
//
// A double click on empty canvas zooms in, anchored at the click position; a
// double click on a node selects it and reports it to the host
// (REQ-EVENT-021).
//
// The engine never infers the double click from timing: the adapter supplies
// the click count (REQ-INPUT-121, REQ-INPUT-122).
//
// The caller holds the lock.
func (s *Store) onPointerDoubleClickLocked(ev model.PointerEvent, d *deferred) bool {
	target := s.hitTestLocked(model.Point{X: ev.X, Y: ev.Y})

	if target.kind == hitNode {
		node, ok := s.nodes[target.nodeID]
		if !ok {
			return false
		}
		if s.opts.Interaction.ElementsSelectable && node.IsSelectable(true) {
			s.applyNodeSelectionLocked(node.ID, ev)
		}
		snapshot := node.Clone()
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

	// The zoom is anchored at the click position (REQ-VIEW-044).
	s.zoomAtLocked(s.opts.Viewport.ZoomStep, model.Point{X: ev.X, Y: ev.Y})
	return true
}

// onPointerMoveLocked routes a movement to whichever gesture is in progress,
// or updates the hover state.
func (s *Store) onPointerMoveLocked(ev model.PointerEvent, d *deferred) bool {
	switch s.state.gesture.Kind {
	case model.GestureDragNodes:
		s.dragMoveLocked(ev, d)
		return true
	case model.GesturePan:
		s.panMoveLocked(ev)
		return true
	case model.GestureSelect:
		s.selectMoveLocked(ev, d)
		return true
	case model.GestureConnect, model.GestureReconnect:
		s.connectMoveLocked(ev, d)
		return true
	case model.GestureResize:
		s.resizeMoveLocked(ev, d)
		return true
	}

	s.updateHoverLocked(ev, d)
	return false
}

// onPointerUpLocked ends the gesture in progress.
func (s *Store) onPointerUpLocked(ev model.PointerEvent, d *deferred) bool {
	switch s.state.gesture.Kind {
	case model.GestureDragNodes:
		s.dragEndLocked(ev, d)
		return true
	case model.GesturePan:
		s.panEndLocked(ev, d)
		return true
	case model.GestureSelect:
		s.selectEndLocked(ev, d)
		return true
	case model.GestureConnect, model.GestureReconnect:
		s.connectEndLocked(ev, d)
		return true
	case model.GestureResize:
		s.resizeEndLocked(ev, d)
		return true
	}
	return false
}

// updateHoverLocked reports the element under the pointer, but only when it
// changes.
func (s *Store) updateHoverLocked(ev model.PointerEvent, d *deferred) {
	target := s.hitTestLocked(model.Point{X: ev.X, Y: ev.Y})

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
	if anchor, ok := s.hitReconnectAnchorLocked(s.viewport.Unproject(model.Point{X: ev.X, Y: ev.Y}), false); ok {
		edgeID = anchor.edgeID
		nodeID = ""
	}

	if nodeID != s.hoverNodeID {
		previous := s.hoverNodeID
		s.hoverNodeID = nodeID
		if previous != "" {
			if node, ok := s.nodes[previous]; ok {
				snapshot := node.Clone()
				d.add(func() {
					if handler := s.opts.Events.OnNodePointerLeave; handler != nil {
						handler(snapshot, ev)
					}
				})
			}
		}
		if nodeID != "" {
			if node, ok := s.nodes[nodeID]; ok {
				snapshot := node.Clone()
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
				snapshot := edge.Clone()
				d.add(func() {
					if handler := s.opts.Events.OnEdgePointerLeave; handler != nil {
						handler(snapshot, ev)
					}
				})
			}
		}
		if edgeID != "" {
			if edge, ok := s.edges[edgeID]; ok {
				snapshot := edge.Clone()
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
//
// A cancelled drag restores the node's original position exactly, and the
// change set says so (REQ-INPUT-026).
func (s *Store) cancelGestureLocked(d *deferred) {
	switch s.state.gesture.Kind {
	case model.GestureDragNodes:
		for id, position := range s.state.dragStart {
			node, ok := s.nodes[id]
			if !ok {
				continue
			}
			node.Position = position
			node.Dragging = false
			s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{
				Kind:     model.ChangePosition,
				ID:       id,
				Position: &position,
				Node:     node,
			})
		}
		s.revision++

		if s.state.dragPrimary != "" {
			if node, ok := s.nodes[s.state.dragPrimary]; ok {
				snapshot := node.Clone()
				d.add(func() {
					if handler := s.opts.Events.OnNodeDragStop; handler != nil {
						handler(snapshot, model.PointerEvent{})
					}
				})
			}
		}

	case model.GestureResize:
		if node, ok := s.nodes[s.state.resizeNode]; ok {
			node.Width = s.state.resizeStart.Width
			node.Height = s.state.resizeStart.Height
			node.Resizing = false
			s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{
				Kind:       model.ChangeDimensions,
				ID:         node.ID,
				Dimensions: &model.Dimensions{Width: node.Width, Height: node.Height},
				Node:       node,
			})
			s.revision++
		}

	case model.GesturePan:
		s.setViewportLocked(s.state.panViewport)
		s.endMoveLocked(d)

	case model.GestureSelect:
		s.setSelectionLocked(s.state.selectStart.Nodes, s.state.selectStart.Edges)

	case model.GestureConnect, model.GestureReconnect:
		s.state.connection = model.ConnectionState{}
	}

	s.endGestureLocked()
}
