package core

import "time"

// animation.go — animating the viewport.
//
// The engine does not run a timer: it holds the animation's state and
// advances it when the host says time has passed. That keeps `core` free of
// clocks, which would make it untestable and non-deterministic
// (REQ-VIEW-063).
//
// The `tea` adapter drives the ticks.

// AnimationState describes an in-progress viewport animation.
type AnimationState struct {
	// From is the viewport the animation started at.
	From Viewport

	// To is the viewport the animation is heading for.
	To Viewport

	// Duration is how long the animation lasts.
	Duration time.Duration

	// Elapsed is how far through the animation the clock has got.
	Elapsed time.Duration

	// Ease maps the animation's progress onto its progress. A nil ease
	// means [DefaultEase].
	Ease func(float64) float64

	// Active says whether the animation is running.
	Active bool
}

// Progress returns the animation's progress, from 0 to 1.
//
// It is the raw progress, before the easing is applied.
func (a AnimationState) Progress() float64 {
	if a.Duration <= 0 {
		return 1
	}
	progress := float64(a.Elapsed) / float64(a.Duration)
	if progress < 0 {
		return 0
	}
	if progress > 1 {
		return 1
	}
	return progress
}

// Easing returns the animation's easing function, or [DefaultEase].
func (a AnimationState) Easing() func(float64) float64 {
	if a.Ease == nil {
		return DefaultEase
	}
	return a.Ease
}

// DefaultEase is the default easing: a smooth ease-in-out.
//
// It maps [0,1] onto [0,1] and is flat at both ends, so an animation starts
// and stops gently (REQ-VIEW-061).
func DefaultEase(t float64) float64 {
	return t * t * (3 - 2*t)
}

// InterpolateViewport returns the viewport between two viewports at the given
// progress.
//
// The progress is eased before it is applied, so the caller passes the raw
// progress and the easing is applied here.
func InterpolateViewport(from, to Viewport, progress float64, ease func(float64) float64) Viewport {
	if ease == nil {
		ease = DefaultEase
	}
	t := ease(progress)

	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}

	return Viewport{
		X:    from.X + (to.X-from.X)*t,
		Y:    from.Y + (to.Y-from.Y)*t,
		Zoom: from.Zoom + (to.Zoom-from.Zoom)*t,
	}
}

// Animation returns the in-progress animation.
//
// The second result is false when no animation is running.
func (s *Store) Animation() (AnimationState, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.animation.Active {
		return AnimationState{}, false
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
	viewport := InterpolateViewport(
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
func (s *Store) startAnimationLocked(to Viewport, duration time.Duration, ease func(float64) float64) {
	if duration <= 0 {
		// No duration means the viewport changes at once.
		s.animation.Active = false
		s.setViewportLocked(to)
		return
	}

	s.animation = AnimationState{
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
