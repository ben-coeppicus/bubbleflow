package render

import (
	"image/color"
	"reflect"
)

// options.go — how the renderer draws.
//
// The renderer is configured on its own, separately from the engine. The
// engine owns the graph and the interaction; the renderer owns the
// appearance. A knob that only one of them reads belongs to that one.
//
// The two exceptions are the controls: the engine has to know which buttons
// exist, because they are keyboard focus targets, and the renderer has to
// know where to put them. Those settings live in [engine.ControlsOptions]
// and reach the renderer through the snapshot.

// GlyphSet is a set of glyphs used to draw the graph.
//
// The three sets are interchangeable and are selected through
// [Options.GlyphSet] (REQ-RENDER-044).
type GlyphSet int

// The glyph sets.
const (
	// GlyphSetUnicode uses Unicode box-drawing characters. It is the
	// default.
	GlyphSetUnicode GlyphSet = iota

	// GlyphSetASCII uses plain ASCII, for terminals that mangle Unicode.
	GlyphSetASCII

	// GlyphSetNerdFont uses Nerd Font glyphs. It must be selected
	// explicitly, because a Nerd Font cannot be detected at runtime.
	GlyphSetNerdFont
)

// BackgroundVariant is the shape of the background pattern.
type BackgroundVariant int

// The background patterns.
const (
	BackgroundNone BackgroundVariant = iota
	BackgroundDots
	BackgroundLines
	BackgroundCross
)

// BackgroundOptions configures the background pattern.
type BackgroundOptions struct {
	// Variant is the pattern. Defaults to [BackgroundNone].
	Variant BackgroundVariant

	// Gap is the pattern's spacing, in cells. Defaults to 2.
	Gap int

	// Color is the pattern's colour. Nil uses the theme's colour.
	Color *color.Color
}

// RenderingOptions configures how the graph is drawn.
type RenderingOptions struct {
	// OnlyRenderVisibleElements skips elements outside the canvas. It
	// defaults to true; set it to false to render everything.
	OnlyRenderVisibleElements bool

	// AlwaysShowHandles draws the handles of every node, whether or not the
	// node is relevant to the current gesture. Defaults to false.
	AlwaysShowHandles bool

	// ElevateNodesOnSelect raises selected nodes above their peers.
	// Defaults to true.
	ElevateNodesOnSelect bool

	// ElevateEdgesOnSelect raises selected edges above their peers.
	// Defaults to true.
	ElevateEdgesOnSelect bool

	// BudgetedModeThreshold is the number of visible elements above which
	// the renderer switches to a reduced-detail mode. Defaults to 300.
	BudgetedModeThreshold int

	// TextZoomThreshold is the zoom below which node text and edge labels
	// are not drawn. Defaults to 0.6.
	TextZoomThreshold float64
}

// withDefaults returns the options with the defaults filled in.
//
// The rules are the same as the engine's: a group whose fields are all zero
// takes the default group, and a group that is mentioned is taken as it was
// written, except for the fields whose zero value is not usable.
//
// A boolean cannot be merged automatically: false and "unset" are the same
// value. To turn a default-on behaviour off, start from [DefaultOptions] and
// set the field to false.
func (o Options) withDefaults() Options {
	defaults := DefaultOptions()

	if reflect.DeepEqual(o, Options{}) {
		return defaults
	}

	if reflect.DeepEqual(o.Rendering, RenderingOptions{}) {
		o.Rendering = defaults.Rendering
	} else {
		if o.Rendering.BudgetedModeThreshold == 0 {
			o.Rendering.BudgetedModeThreshold = defaults.Rendering.BudgetedModeThreshold
		}
		if o.Rendering.TextZoomThreshold == 0 {
			o.Rendering.TextZoomThreshold = defaults.Rendering.TextZoomThreshold
		}
	}

	if reflect.DeepEqual(o.Background, BackgroundOptions{}) {
		o.Background = defaults.Background
	} else if o.Background.Gap == 0 {
		o.Background.Gap = defaults.Background.Gap
	}

	return o
}

// DefaultOptions returns the default configuration.
//
//	TextZoomThreshold 0.6
//	BudgetedModeThreshold 300 elements
//	Background gap    2 cells
func DefaultOptions() Options {
	return Options{
		Rendering: RenderingOptions{
			OnlyRenderVisibleElements: true,
			ElevateNodesOnSelect:      true,
			ElevateEdgesOnSelect:      true,
			BudgetedModeThreshold:     300,
			TextZoomThreshold:         0.6,
		},
		Background: BackgroundOptions{
			Variant: BackgroundNone,
			Gap:     2,
		},
	}
}
