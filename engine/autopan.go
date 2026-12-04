package engine

import (
	"time"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// autopan.go — the viewport's automatic panning.
//
// When a gesture reaches the edge of the canvas, the viewport follows it, so
// that the user does not have to let go of the mouse to see what is off the
// screen (REQ-INPUT-140).
//
// The engine does not run a timer of its own: the adapter calls [Store.Tick]
// from its own tick, so that the pacing belongs to the host (REQ-INPUT-142).

// Tick advances the engine's time-dependent state.
//
// The adapter calls it from a timer while a gesture is in progress. It
// reports whether anything changed.
//
// The tick comes from the adapter, not from a timer inside the engine, so
// that the engine holds no clock (REQ-INPUT-142, REQ-VIEW-063).
func (s *Store) Tick(dt time.Duration) bool {
	if dt <= 0 {
		return false
	}

	s.mu.Lock()

	if !s.state.gesture.Active() || !s.autoPanEnabledLocked() {
		s.mu.Unlock()
		return false
	}

	// The alt modifier suspends the auto-pan, so that a precise placement
	// is possible near the edge of the canvas (REQ-INPUT-141).
	if s.pointerMods.Has(model.ModAlt) {
		s.mu.Unlock()
		return false
	}

	margin := s.opts.Interaction.AutoPanMargin
	speed := s.opts.Interaction.AutoPanSpeed
	if margin <= 0 || speed <= 0 {
		s.mu.Unlock()
		return false
	}

	dx, dy := 0.0, 0.0
	switch {
	case s.pointer.X < margin:
		dx = -1
	case s.pointer.X > float64(s.width)-margin:
		dx = 1
	}
	switch {
	case s.pointer.Y < margin:
		dy = -1
	case s.pointer.Y > float64(s.height)-margin:
		dy = 1
	}

	if dx == 0 && dy == 0 {
		s.mu.Unlock()
		return false
	}

	seconds := dt.Seconds()

	viewport := s.viewport
	viewport.X += dx * speed * seconds
	viewport.Y += dy * speed * seconds
	s.applyTranslateExtentLocked(&viewport)

	if viewport == s.viewport {
		s.mu.Unlock()
		return false
	}

	s.setViewportLocked(viewport)
	s.mu.Unlock()

	s.finish()
	return true
}

// autoPanEnabledLocked reports whether the gesture in progress should
// auto-pan.
//
// The caller holds the lock.
func (s *Store) autoPanEnabledLocked() bool {
	switch s.state.gesture.Kind {
	case model.GestureDragNodes:
		return s.opts.Interaction.AutoPanOnNodeDrag
	case model.GestureConnect, model.GestureReconnect:
		return s.opts.Interaction.AutoPanOnConnect
	case model.GestureSelect:
		return s.opts.Interaction.AutoPanOnSelection
	}
	return false
}
