package tea

import (
	"testing"
	"time"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/render"
)

// TestTheAdapterDrivesTheViewportAnimation checks that the adapter advances
// the engine's viewport animation (REQ-VIEW-060).
func TestTheAdapterDrivesTheViewportAnimation(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(120, 40)

	node := model.NewNode("a", model.Point{X: 0, Y: 0}, "A")
	node.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	flow, err := New(Options{
		Store:    store,
		Renderer: render.New(render.Options{}),
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := store.FitView(engine.FitViewOptions{Duration: 200}); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.Animation(); !ok {
		t.Fatal("the fit did not start an animation")
	}

	// The adapter advances the animation when the tick arrives.
	if handled, _ := flow.Handle(viewportAnimationMsg{}); !handled {
		t.Error("the adapter did not handle the animation tick")
	}

	animation, ok := store.Animation()
	if !ok {
		t.Fatal("the animation finished after a single tick")
	}
	if animation.Elapsed != viewportAnimationInterval {
		t.Errorf("the animation advanced by %v, want %v", animation.Elapsed, viewportAnimationInterval)
	}
}

// TestTheAdapterSchedulesTheAnimationTick checks that the adapter asks for
// another tick while the animation runs.
func TestTheAdapterSchedulesTheAnimationTick(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(120, 40)

	node := model.NewNode("a", model.Point{X: 0, Y: 0}, "A")
	node.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	flow, err := New(Options{
		Store:    store,
		Renderer: render.New(render.Options{}),
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := store.FitView(engine.FitViewOptions{Duration: 200}); err != nil {
		t.Fatal(err)
	}

	_, cmd := flow.Handle(nil)
	if cmd == nil {
		t.Error("the adapter did not schedule an animation tick")
	}

	// The animation interval is short enough to look smooth.
	if viewportAnimationInterval > 50*time.Millisecond {
		t.Errorf("the animation interval is %v, which is too long to look smooth", viewportAnimationInterval)
	}
}
