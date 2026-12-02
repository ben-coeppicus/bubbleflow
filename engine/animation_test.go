package engine

import (
	"testing"
	"time"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// animation_test.go — the viewport animation.

// TestAFitViewAnimates checks REQ-VIEW-060.
func TestAFitViewAnimates(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	n := model.NewNode("a", model.Point{X: 0, Y: 0}, "A")
	n.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{n}); err != nil {
		t.Fatal(err)
	}

	before := store.Viewport()

	if err := store.FitView(FitViewOptions{Duration: 200}); err != nil {
		t.Fatal(err)
	}

	// The animation is running.
	animation, ok := store.Animation()
	if !ok {
		t.Fatal("the fit did not start an animation")
	}
	if animation.Duration != 200*time.Millisecond {
		t.Errorf("the duration is %v, want 200ms", animation.Duration)
	}
	if animation.From != before {
		t.Errorf("the animation starts at %v, want %v", animation.From, before)
	}

	// The viewport has not jumped yet.
	if store.Viewport() != before {
		t.Errorf("the viewport jumped to %v", store.Viewport())
	}

	// Half way through, it is between the two.
	store.AdvanceAnimation(100 * time.Millisecond)
	mid := store.Viewport()
	if mid == before {
		t.Errorf("the viewport did not move after half the duration")
	}

	// At the end, it is the target.
	target := animation.To
	store.AdvanceAnimation(100 * time.Millisecond)
	if _, ok := store.Animation(); ok {
		t.Error("the animation is still running")
	}

	final := store.Viewport()
	if final != target {
		t.Errorf("the viewport is %v, want the target %v", final, target)
	}
}

// TestTheAnimationFiresAMoveEventPerFrame checks REQ-VIEW-060.
func TestTheAnimationFiresAMoveEventPerFrame(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	n := model.NewNode("a", model.Point{X: 0, Y: 0}, "A")
	n.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{n}); err != nil {
		t.Fatal(err)
	}

	moves := 0
	store.opts.Events.OnMove = func(v model.Viewport) {
		moves++
	}

	if err := store.FitView(FitViewOptions{Duration: 200}); err != nil {
		t.Fatal(err)
	}

	store.AdvanceAnimation(50 * time.Millisecond)
	store.AdvanceAnimation(50 * time.Millisecond)
	store.AdvanceAnimation(100 * time.Millisecond)

	if moves < 2 {
		t.Errorf("the animation fired %d move events, want at least 2", moves)
	}
}

// TestTheDefaultEasingIsSmoothStep checks REQ-VIEW-061.
func TestTheDefaultEasingIsSmoothStep(t *testing.T) {
	if got := model.DefaultEase(0); got != 0 {
		t.Errorf("DefaultEase(0) = %v, want 0", got)
	}
	if got := model.DefaultEase(1); got != 1 {
		t.Errorf("DefaultEase(1) = %v, want 1", got)
	}
	if got := model.DefaultEase(0.5); got != 0.5 {
		t.Errorf("DefaultEase(0.5) = %v, want 0.5", got)
	}

	// It is flat at both ends.
	if model.DefaultEase(0.1) >= 0.1 {
		t.Error("the easing is not flat at the start")
	}
	if model.DefaultEase(0.9) <= 0.9 {
		t.Error("the easing is not flat at the end")
	}
}

// TestACustomEasingIsUsed checks REQ-VIEW-061.
func TestACustomEasingIsUsed(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	n := model.NewNode("a", model.Point{X: 0, Y: 0}, "A")
	n.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{n}); err != nil {
		t.Fatal(err)
	}

	linear := func(t float64) float64 { return t }

	if err := store.FitView(FitViewOptions{Duration: 200, Ease: linear}); err != nil {
		t.Fatal(err)
	}

	animation, ok := store.Animation()
	if !ok {
		t.Fatal("the fit did not start an animation")
	}
	if animation.Ease == nil {
		t.Error("the custom easing was not kept")
	}
}

// TestUserInputCancelsTheAnimation checks REQ-VIEW-062.
func TestUserInputCancelsTheAnimation(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	n := model.NewNode("a", model.Point{X: 0, Y: 0}, "A")
	n.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{n}); err != nil {
		t.Fatal(err)
	}

	if err := store.FitView(FitViewOptions{Duration: 200}); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.Animation(); !ok {
		t.Fatal("the fit did not start an animation")
	}

	// A pan cancels it.
	store.PanBy(10, 10)

	if _, ok := store.Animation(); ok {
		t.Error("the pan did not cancel the animation")
	}
}

// TestAnAnimationCanBeCancelledExplicitly checks REQ-VIEW-062.
func TestAnAnimationCanBeCancelledExplicitly(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	n := model.NewNode("a", model.Point{X: 0, Y: 0}, "A")
	n.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{n}); err != nil {
		t.Fatal(err)
	}

	if err := store.FitView(FitViewOptions{Duration: 200}); err != nil {
		t.Fatal(err)
	}
	store.AdvanceAnimation(50 * time.Millisecond)
	at := store.Viewport()

	store.CancelAnimation()

	if _, ok := store.Animation(); ok {
		t.Error("the animation was not cancelled")
	}
	if store.Viewport() != at {
		t.Error("the cancellation moved the viewport")
	}
}

// TestAFitWithoutADurationIsInstant checks that a fit with no duration
// changes the viewport at once.
func TestAFitWithoutADurationIsInstant(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	n := model.NewNode("a", model.Point{X: 0, Y: 0}, "A")
	n.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{n}); err != nil {
		t.Fatal(err)
	}

	before := store.Viewport()

	if err := store.FitView(FitViewOptions{}); err != nil {
		t.Fatal(err)
	}

	if _, ok := store.Animation(); ok {
		t.Error("a fit with no duration started an animation")
	}
	if store.Viewport() == before {
		t.Error("the viewport did not change")
	}
}
