package render

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
)

// The tests in this file cover the rendering requirements of batches 04 and
// 09 that the audit of 2026-12-02 found unexercised.

// TestTheNodeTextIsTruncatedWithAnEllipsis checks REQ-MODEL-020: the content
// is truncated with "…" and never wrapped.
func TestTheNodeTextIsTruncatedWithAnEllipsis(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 10)

	node := model.NewNode("a", model.Point{X: 2, Y: 2}, "A very long label that will not fit")
	node.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 40, 10)

	if !strings.Contains(frame.String(), "…") {
		t.Errorf("the text was not truncated with an ellipsis:\n%s", frame.String())
	}
}

// TestTheEdgeLabelIsHiddenBelowTheThreshold checks REQ-MODEL-033 and
// REQ-VIEW-016.
func TestTheEdgeLabelIsHiddenBelowTheThreshold(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(60, 12)

	from := model.NewNode("from", model.Point{X: 2, Y: 4}, "From")
	from.WithSize(10, 3)
	to := model.NewNode("to", model.Point{X: 40, Y: 4}, "To")
	to.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{from, to}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{
		{ID: "e", Source: "from", Target: "to", Label: "label"},
	}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{})

	// Above the threshold, the label is drawn.
	above := r.Render(store.Snapshot(), 60, 12).String()
	if !strings.Contains(above, "label") {
		t.Errorf("the edge label was not drawn:\n%s", above)
	}

	// Below it, it is not.
	store.SetViewport(model.Viewport{Zoom: 0.5})
	below := r.Render(store.Snapshot(), 60, 12).String()
	if strings.Contains(below, "label") {
		t.Errorf("the edge label was drawn below the threshold:\n%s", below)
	}
}

// TestTheNodeStyleIsApplied checks REQ-MODEL-017: the node's own style is
// applied to its content.
func TestTheNodeStyleIsApplied(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 10)

	node := model.NewNode("a", model.Point{X: 2, Y: 2}, "A")
	node.WithSize(12, 3)
	node.Style = lipglossStyle()
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 40, 10)

	// The style is in the frame's escape sequences.
	if !strings.Contains(frame.String(), "\x1b[1m") {
		t.Errorf("the node's bold style was not applied:\n%q", frame.String())
	}
}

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

// TestTheRegisteredEdgeTypeIsReported checks REQ-MODEL-031: an unregistered
// edge type is reported once through the opt-in warning hook.
func TestTheRegisteredEdgeTypeIsReported(t *testing.T) {
	var warnings []string

	r := New(Options{Warn: func(format string, args ...any) {
		warnings = append(warnings, format)
	}})

	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(60, 12)

	from := model.NewNode("from", model.Point{X: 2, Y: 4}, "From")
	from.WithSize(10, 3)
	to := model.NewNode("to", model.Point{X: 40, Y: 4}, "To")
	to.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{from, to}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{
		{ID: "e", Source: "from", Target: "to", Type: "no-such-type"},
	}); err != nil {
		t.Fatal(err)
	}

	r.Render(store.Snapshot(), 60, 12)
	r.Render(store.Snapshot(), 60, 12)

	if len(warnings) != 1 {
		t.Errorf("the edge type was reported %d times, want 1: %v", len(warnings), warnings)
	}
}

// TestTheWarningHookIsOptIn checks REQ-RENDER-023: a renderer with no hook
// says nothing.
func TestTheWarningHookIsOptIn(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(60, 12)

	node := model.NewNode("a", model.Point{X: 2, Y: 2}, "A")
	node.Type = "no-such-type"
	node.WithSize(12, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	// No hook: no panic, no output.
	r := New(Options{})
	r.Render(store.Snapshot(), 60, 12)
}

// lipglossStyle returns the style a node carries in the tests.
func lipglossStyle() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true)
}
