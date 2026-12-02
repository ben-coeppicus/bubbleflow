package model

import (
	"testing"
	"time"
)

// animation_test.go — the viewport animation: the easing, the progress and the interpolation.

func TestTheDefaultEasingIsSmoothStep(t *testing.T) {
	if got := DefaultEase(0); got != 0 {
		t.Errorf("the easing at 0 = %v, want 0", got)
	}
	if got := DefaultEase(1); got != 1 {
		t.Errorf("the easing at 1 = %v, want 1", got)
	}
	if got := DefaultEase(0.5); got != 0.5 {
		t.Errorf("the easing at the middle = %v, want 0.5", got)
	}
}

func TestTheAnimationProgressIsBounded(t *testing.T) {
	a := AnimationState{Duration: 100 * time.Millisecond}

	if got := a.Progress(); got != 0 {
		t.Errorf("the progress at the start = %v, want 0", got)
	}

	a.Elapsed = 50 * time.Millisecond
	if got := a.Progress(); got != 0.5 {
		t.Errorf("the progress at the half = %v, want 0.5", got)
	}

	a.Elapsed = time.Second
	if got := a.Progress(); got != 1 {
		t.Errorf("the progress past the end = %v, want 1", got)
	}
}

func TestAnAnimationWithoutADurationIsFinished(t *testing.T) {
	a := AnimationState{}

	if got := a.Progress(); got != 1 {
		t.Errorf("the progress of an animation without a duration = %v, want 1", got)
	}
}

func TestTheEasingFallsBackToTheDefault(t *testing.T) {
	a := AnimationState{}

	if a.Easing() == nil {
		t.Fatal("the easing should never be nil")
	}
	if got := a.Easing()(0.5); got != DefaultEase(0.5) {
		t.Errorf("the fallback easing = %v, want the default", got)
	}
}

func TestTheViewportIsInterpolated(t *testing.T) {
	from := Viewport{X: 0, Y: 0, Zoom: 1}
	to := Viewport{X: 10, Y: 20, Zoom: 3}

	if got := InterpolateViewport(from, to, 0, nil); got != from {
		t.Errorf("the viewport at 0 = %v, want %v", got, from)
	}
	if got := InterpolateViewport(from, to, 1, nil); got != to {
		t.Errorf("the viewport at 1 = %v, want %v", got, to)
	}

	mid := InterpolateViewport(from, to, 0.5, func(float64) float64 { return 0.5 })
	if mid.X != 5 || mid.Y != 10 || mid.Zoom != 2 {
		t.Errorf("the viewport at the half = %v, want {5 10 2}", mid)
	}
}
