package render

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/core"
)

// The tests in this file cover the reduced-detail mode and the resize
// corners.

func TestTheReducedModeLeavesOutTheText(t *testing.T) {
	opts := core.DefaultOptions()
	opts.Rendering.BudgetedModeThreshold = 1

	store, err := core.NewStore(opts)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 12)

	build := core.NewNode("build", core.Point{X: 2, Y: 2}, "Build")
	build.WithSize(16, 3)
	deploy := core.NewNode("deploy", core.Point{X: 38, Y: 2}, "Deploy")
	deploy.WithSize(16, 3)

	if err := store.SetNodes([]core.Node{build, deploy}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 12)

	text := screenText(frame)
	if strings.Contains(text, "Build") {
		t.Error("the reduced mode should leave the text out")
	}
	if !strings.Contains(text, "╭") {
		t.Error("the reduced mode should still draw the frames")
	}
}

func TestTheFullModeDrawsTheText(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 12)

	if !strings.Contains(screenText(frame), "Build") {
		t.Error("the text should be drawn")
	}
}

func TestTheResizeCornersAreDrawn(t *testing.T) {
	store := buildStore(t, 60, 12)
	store.SetFocused("build")

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 12)

	found := false
	for y := 0; y < frame.Height(); y++ {
		for x := 0; x < frame.Width(); x++ {
			if frame.CellAt(x, y) == '▪' {
				found = true
			}
		}
	}

	if !found {
		t.Error("the resize corners should be drawn")
	}
}

func TestTheResizeCornersAreNotDrawnWithoutAFocus(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 12)

	for y := 0; y < frame.Height(); y++ {
		for x := 0; x < frame.Width(); x++ {
			if frame.CellAt(x, y) == '▪' {
				t.Error("the resize corners should not be drawn without a focus")
			}
		}
	}
}
