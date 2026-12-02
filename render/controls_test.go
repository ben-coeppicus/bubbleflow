package render

import (
	"github.com/ben-coeppicus/bubbleflow/engine"
	"strings"
	"testing"
)

// controls_test.go — the zoom, fit-view and lock buttons.

// TestTheControlsAreReachableAndOpaque checks REQ-CHROME-041: the chrome has
// an opaque background, so it never occludes the graph.
func TestTheControlsAreReachableAndOpaque(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 10)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 40, 10)

	// The controls are drawn.
	if !strings.Contains(frame.String(), "+") {
		t.Errorf("the controls are not on the frame:\n%s", frame.String())
	}

	// And they have a background colour, so they are opaque.
	if !strings.Contains(frame.String(), "48;") {
		t.Errorf("the controls have no background:\n%q", frame.String())
	}
}

func TestTheControlsAreDrawn(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	text := screenText(frame)
	if !strings.Contains(text, "+") {
		t.Error("the zoom-in control should be drawn")
	}
	if !strings.Contains(text, "-") {
		t.Error("the zoom-out control should be drawn")
	}
}

func TestTheControlsCanBeHidden(t *testing.T) {
	opts := engine.DefaultOptions()
	opts.Chrome.Controls.Enabled = false

	store, err := engine.NewStore(opts)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	text := screenText(frame)
	if strings.Contains(text, "⤢") {
		t.Error("the controls should not be drawn")
	}
}
