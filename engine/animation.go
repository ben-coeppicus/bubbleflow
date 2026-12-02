package engine

import (
	"time"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// animation.go — animating the viewport.
//
// The engine does not run a timer: it holds the animation's state and
// advances it when the host says time has passed. That keeps the engine free
// of clocks, which would make it untestable and non-deterministic
// (REQ-VIEW-063).
//
// The `tea` adapter drives the ticks.

// Animation returns the in-progress animation.
//
// The second result is false when no animation is running.
func (s *Store) Animation() (model.AnimationState, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.animation.Active {
		return model.AnimationState{}, false
	}
	return s.animation, true
}

// AdvanceAnimation advances the animation by the given duration and applies
// the new viewport.
//
// It reports whether the animation is still running. When it returns false
// the animation has finished and the viewport is the target.
//
// The `tea` adapter calls this on a tick (REQ-VIEW-060).
func (s *Store) AdvanceAnimation(dt time.Duration) bool {
	s.mu.Lock()

	if !s.animation.Active {
		s.mu.Unlock()
		return false
	}

	s.animation.Elapsed += dt

	progress := s.animation.Progress()
	viewport := model.InterpolateViewport(
		s.animation.From, s.animation.To, progress, s.animation.Ease)

	if progress >= 1 {
		s.animation.Active = false
	}

	// The change is the animation's own, so it must not cancel it.
	s.animationDriving = true
	s.setViewportLocked(viewport)
	s.animationDriving = false

	s.mu.Unlock()

	s.finish()
	return s.animation.Active
}

// CancelAnimation stops the animation where it is.
//
// The viewport stays where it has got to (REQ-VIEW-062).
func (s *Store) CancelAnimation() {
	s.mu.Lock()

	if !s.animation.Active {
		s.mu.Unlock()
		return
	}

	s.animation.Active = false

	s.mu.Unlock()

	s.finish()
}

// startAnimationLocked begins an animation towards the target viewport.
//
// The caller holds the lock.
func (s *Store) startAnimationLocked(to model.Viewport, duration time.Duration, ease func(float64) float64) {
	if duration <= 0 {
		// No duration means the viewport changes at once.
		s.animation.Active = false
		s.setViewportLocked(to)
		return
	}

	s.animation = model.AnimationState{
		From:     s.viewport,
		To:       to,
		Duration: duration,
		Elapsed:  0,
		Ease:     ease,
		Active:   true,
	}

	// The first frame is the current viewport, so the animation starts
	// where it is rather than jumping.
	s.animationDriving = true
	s.setViewportLocked(s.viewport)
	s.animationDriving = false
}

// cancelAnimationLocked stops any animation in progress.
//
// It is called when the user moves the viewport: an animation that fights
// the user is worse than no animation (REQ-VIEW-062).
//
// The caller holds the lock.
func (s *Store) cancelAnimationLocked() {
	if s.animation.Active {
		s.animation.Active = false
	}
}
