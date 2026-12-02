package render

import "testing"

// options_test.go — the renderer's own options: the background, the glyph set
// and the culling.

func TestTheRenderersDefaults(t *testing.T) {
	opts := DefaultOptions()

	if !opts.Rendering.OnlyRenderVisibleElements {
		t.Error("the culling should be on by default")
	}
	if !opts.Rendering.ElevateNodesOnSelect {
		t.Error("the selected nodes should be raised by default")
	}
	if !opts.Rendering.ElevateEdgesOnSelect {
		t.Error("the selected edges should be raised by default")
	}
	if opts.Rendering.BudgetedModeThreshold != 300 {
		t.Errorf("the budget threshold = %v, want 300", opts.Rendering.BudgetedModeThreshold)
	}
	if opts.Rendering.TextZoomThreshold != 0.6 {
		t.Errorf("the text threshold = %v, want 0.6", opts.Rendering.TextZoomThreshold)
	}
	if opts.Background.Gap != 2 {
		t.Errorf("the background gap = %v, want 2", opts.Background.Gap)
	}
}

func TestTheRenderersOptionsAreMerged(t *testing.T) {
	// A renderer with no options at all gets the defaults.
	r := New(Options{})
	if !r.opts.Rendering.OnlyRenderVisibleElements {
		t.Error("the culling should be on by default")
	}
	if r.opts.Rendering.BudgetedModeThreshold != 300 {
		t.Errorf("the budget threshold = %v, want 300", r.opts.Rendering.BudgetedModeThreshold)
	}

	// A group that is mentioned is taken as it was written.
	r = New(Options{Rendering: RenderingOptions{BudgetedModeThreshold: 10}})
	if r.opts.Rendering.BudgetedModeThreshold != 10 {
		t.Errorf("the budget threshold = %v, want 10", r.opts.Rendering.BudgetedModeThreshold)
	}
	if r.opts.Rendering.OnlyRenderVisibleElements {
		t.Error("the rendering group should have been taken as it was written")
	}
}

func TestTheZeroThresholdIsFilledIn(t *testing.T) {
	// A zero threshold is not a usable value, so it takes the default.
	r := New(Options{Rendering: RenderingOptions{TextZoomThreshold: 0}})
	if r.opts.Rendering.TextZoomThreshold != 0.6 {
		t.Errorf("the text threshold = %v, want 0.6", r.opts.Rendering.TextZoomThreshold)
	}
}
