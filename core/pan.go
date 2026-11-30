package core

// pan.go — panning the viewport.
//
// A press on empty canvas starts a pan, unless the selection modifier is
// held, in which case it starts a rubber-band selection instead.

// panePressLocked handles a press on empty canvas.
//
// The caller holds the lock.
func (s *Store) panePressLocked(ev PointerEvent, d *deferred) bool {
	// The selection modifier turns a pane press into a rubber band.
	if s.opts.Interaction.SelectionOnDrag ||
		s.modifierHeldLocked(ev, s.opts.Interaction.KeyMap.SelectionBox) {
		return s.selectStartLocked(ev, d)
	}

	// The pan modifier turns a press into a pan whatever is under it.
	if s.opts.Interaction.PanOnDrag {
		s.state = interactionState{
			gesture:     Gesture{Kind: GesturePan},
			panAnchor:   Point{X: ev.X, Y: ev.Y},
			panViewport: s.viewport,
		}
		return true
	}

	return false
}

// panMoveLocked moves the viewport with the pointer.
//
// The caller holds the lock.
func (s *Store) panMoveLocked(ev PointerEvent) {
	deltaX := ev.X - s.state.panAnchor.X
	deltaY := ev.Y - s.state.panAnchor.Y

	viewport := s.state.panViewport
	viewport.X += deltaX
	viewport.Y += deltaY
	s.applyTranslateExtentLocked(&viewport)

	if viewport == s.viewport {
		return
	}

	s.viewport = viewport
	s.revision++
}

// panEndLocked finishes a pan.
//
// The caller holds the lock.
func (s *Store) panEndLocked() {
	s.endGestureLocked()
}
