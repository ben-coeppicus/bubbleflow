package model

import "time"

// animation.go — animating the viewport.
//
// The animation is described here, but nothing here runs it: the engine holds
// the state and advances it when the host says time has passed. That keeps
// the model free of clocks, which would make it untestable and
// non-deterministic (REQ-VIEW-063).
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
