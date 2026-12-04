package engine

import "github.com/ben-coeppicus/bubbleflow/model"

// pan.go — panning the viewport.
//
// A press on empty canvas starts a pan, unless the selection modifier is
// held, in which case it starts a rubber-band selection instead.
//
// The middle and right mouse buttons always pan, whatever is under them.

// panePressLocked handles a press on empty canvas.
//
// A left-button drag on empty canvas pans the viewport, unless the
// additive-selection modifier is held, in which case it starts a rubber-band
// selection (REQ-INPUT-040, REQ-INPUT-043).
//
// The caller holds the lock.
func (s *Store) panePressLocked(ev model.PointerEvent, d *deferred) bool {
	// The selection modifier turns a pane press into a rubber band.
	if s.opts.Interaction.SelectionOnDrag ||
		s.modifierHeldLocked(ev, s.opts.Interaction.KeyMap.SelectionBox) {
		return s.selectStartLocked(ev, d)
	}

	// The pan modifier turns a press into a pan whatever is under it.
	if s.opts.Interaction.PanOnDrag {
		return s.panStartLocked(ev)
	}

	return false
}

// panStartLocked begins a pan gesture.
//
// The caller holds the lock.
func (s *Store) panStartLocked(ev model.PointerEvent) bool {
	s.state = interactionState{
		gesture:     model.Gesture{Kind: model.GesturePan},
		panAnchor:   model.Point{X: ev.X, Y: ev.Y},
		panViewport: s.viewport,
		panButton:   ev.Button,
	}
	return true
}

// buttonPanStartLocked begins a pan gesture for the middle and right mouse
// buttons.
//
// Those buttons always pan, whatever `PanOnDrag` says and whatever modifier
// is held (REQ-INPUT-042).
//
// The caller holds the lock.
func (s *Store) buttonPanStartLocked(ev model.PointerEvent) bool {
	return s.panStartLocked(ev)
}

// panMoveLocked moves the viewport with the pointer.
//
// The pan only starts once the pointer has moved past the pane's drag
// threshold, so that a click on the canvas is a click and not a pan
// (REQ-INPUT-041).
//
// The pan never changes the zoom (REQ-VIEW-032).
//
// The caller holds the lock.
func (s *Store) panMoveLocked(ev model.PointerEvent) {
	deltaX := ev.X - s.state.panAnchor.X
	deltaY := ev.Y - s.state.panAnchor.Y

	if !s.state.panActive {
		threshold := s.opts.Interaction.PaneDragThreshold
		if threshold <= 0 {
			threshold = 1
		}
		// A release *within* the threshold is a pane click, so the
		// comparison is inclusive (REQ-INPUT-041).
		if absFloat(deltaX) <= threshold && absFloat(deltaY) <= threshold {
			return
		}
		s.state.panActive = true
		s.beginMoveLocked()
	}

	viewport := s.state.panViewport
	viewport.X += deltaX
	viewport.Y += deltaY
	s.applyTranslateExtentLocked(&viewport)

	if viewport == s.viewport {
		return
	}

	s.viewport = viewport
	s.revision++
	s.queueMoveEventLocked(viewport)
}

// panEndLocked finishes a pan.
//
// A press that never moved past the threshold was a click on the canvas: it
// clears the selection and reports the pane click (REQ-EVENT-070).
//
// The caller holds the lock.
func (s *Store) panEndLocked(ev model.PointerEvent, d *deferred) bool {
	active := s.state.panActive
	secondary := s.state.secondary
	secondarySet := s.state.secondarySet
	button := s.state.panButton
	s.endMoveLocked(d)

	if !active {
		if secondarySet {
			// A secondary click: the host decides what it means
			// (REQ-EVENT-071).
			target := secondary
			d.add(func() {
				if handler := s.opts.Events.OnSecondaryClick; handler != nil {
					handler(target, ev)
				}
			})
			s.endGestureLocked()
			return true
		}

		// A click on empty canvas clears the selection, unless the
		// multi-select modifier is held. A middle-button press is a pan,
		// not a click, so it leaves the selection alone (REQ-INPUT-042).
		if button == model.MouseLeft {
			if !s.modifierHeldLocked(ev, s.opts.Interaction.KeyMap.MultiSelect) {
				s.setSelectionLocked(nil, nil)
			}
			d.add(func() {
				if handler := s.opts.Events.OnPaneClick; handler != nil {
					handler(ev)
				}
			})
		}
	}

	s.endGestureLocked()
	return true
}

// absFloat returns the absolute value of a float.
func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
