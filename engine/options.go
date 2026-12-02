package engine

import (
	"image/color"
	"reflect"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// Options configures a [Store]. Every field has a sensible default; build one
// with [DefaultOptions] and override what you need.
//
// Options is grouped by concern so that each group can grow independently.
// The groups are values, not pointers, so a partially-specified Options is
// still valid — start from [DefaultOptions].
//
// # The zero Options
//
// The zero Options means "the defaults": [NewStore] treats it exactly as
// [DefaultOptions]. That is what makes `engine.NewStore(engine.Options{})` a
// usable store (REQ-STORE-001).
//
// # How the groups are merged
//
// Each group is merged on its own:
//
//   - A group whose fields are all zero is replaced by the default group. A
//     host that mentions one group therefore keeps the defaults of all the
//     others.
//   - A group that is mentioned is taken as written, except for the zoom
//     fields, whose zero values are not usable: a zero MinZoom, MaxZoom,
//     ZoomStep or WheelZoomStep takes the default instead, so that a
//     partially-specified Options is always accepted.
//
// # Booleans
//
// Because the fields are plain values, a boolean cannot be told apart from
// "unset". A group whose booleans are all zero therefore looks like a group
// that was never mentioned, and it inherits the defaults. To turn a
// default-on behaviour off, start from [DefaultOptions] and set the field to
// false:
//
//	opts := engine.DefaultOptions()
//	opts.Interaction.EnableMouse = false
//	store, err := engine.NewStore(opts)
//
// Writing `engine.Options{Interaction: engine.InteractionOptions{EnableMouse:
// false}}` instead cannot work: that literal is indistinguishable from an
// unset group, so it inherits the defaults and the mouse stays on.
type Options struct {
	// Viewport configures zoom, pan and the coordinate system.
	Viewport ViewportOptions

	// Nodes configures node behaviour.
	Nodes NodeOptions

	// Edges configures edge behaviour.
	Edges EdgeOptions

	// Interaction configures pointer and keyboard behaviour.
	Interaction InteractionOptions

	// Chrome configures the background, the controls and the panels.
	Chrome ChromeOptions

	// Rendering configures how the graph is drawn.
	Rendering RenderingOptions

	// Events holds the host's callbacks.
	Events model.EventHandlers

	// Warn receives a message when the engine notices a configuration that
	// is probably not what the host meant. It is opt-in: a store with no
	// hook says nothing.
	Warn func(message string)
}

// ViewportOptions configures the camera.
type ViewportOptions struct {
	// MinZoom and MaxZoom bound the zoom. Defaults are 0.2 and 5.
	MinZoom, MaxZoom float64

	// InitialViewport is the viewport a new store starts with.
	// Defaults to {Zoom: 1}.
	InitialViewport model.Viewport

	// TranslateExtent bounds the region of flow space the viewport may show.
	// Nil means unbounded.
	TranslateExtent *model.Extent

	// SnapGrid is the grid, in cells, that dragged nodes snap to.
	// Nil means no snapping.
	SnapGrid *model.Point

	// NodeOrigin is the anchor point of a node within its box.
	// Defaults to {0, 0}, the top left.
	NodeOrigin model.Origin

	// TextZoomThreshold is the zoom below which node text and edge labels
	// are not drawn. Defaults to 0.6.
	TextZoomThreshold float64

	// ZoomStep is the multiplicative step of the zoom-in and zoom-out
	// operations. Defaults to 1.2.
	ZoomStep float64

	// WheelZoomStep is the multiplicative step of one wheel notch.
	// Defaults to 1.1.
	WheelZoomStep float64
}

// NodeOptions configures node behaviour.
type NodeOptions struct {
	// Draggable, Connectable and Focusable are the flow-level defaults for
	// the matching per-node flags. Defaults are true.
	Draggable, Connectable, Focusable bool

	// DefaultWidth and DefaultHeight are the minimum size of a node that does
	// not declare one. Defaults are 20 and 3.
	DefaultWidth, DefaultHeight float64

	// HandleMode is the default handle mode for nodes that do not declare
	// one. Defaults to [HandleModeAuto].
	HandleMode model.HandleMode
}

// EdgeOptions configures edge behaviour.
type EdgeOptions struct {
	// Default is applied to every edge the store creates.
	Default model.Edge

	// InteractionWidth is the default hit radius around an edge's path, in
	// cells. Defaults to 1.
	InteractionWidth float64

	// DefaultMarkerColor is the colour of edge markers that do not set
	// their own. Nil uses the theme's edge colour.
	DefaultMarkerColor *color.Color
}

// InteractionOptions configures pointer and keyboard behaviour.
type InteractionOptions struct {
	// ElementsSelectable allows nodes and edges to be selected. Defaults to
	// true.
	ElementsSelectable bool

	// PanOnDrag allows a drag on the pane to pan the viewport. Defaults to
	// true.
	PanOnDrag bool

	// SelectionOnDrag allows a drag on the pane to start a rubber-band
	// selection without the selection modifier. Defaults to false.
	SelectionOnDrag bool

	// SelectionMode says how much of a node must be inside the selection
	// rectangle. Defaults to [SelectionFull].
	SelectionMode model.SelectionMode

	// ConnectionMode says which handles may connect to which. Defaults to
	// [ConnectionStrict].
	ConnectionMode model.ConnectionMode

	// ConnectionRadius is the hit radius around a handle, in cells.
	// Defaults to 1.
	ConnectionRadius float64

	// AutoPanOnConnect, AutoPanOnNodeDrag and AutoPanOnSelection pan the
	// viewport when a gesture reaches the edge of the canvas.
	// Defaults are true.
	AutoPanOnConnect, AutoPanOnNodeDrag, AutoPanOnSelection bool

	// AutoPanMargin is how close to the canvas edge a gesture must be
	// before the viewport pans, in cells. Defaults to 2.
	AutoPanMargin float64

	// AutoPanSpeed is how fast the viewport auto-pans, in cells per
	// second. Defaults to 20.
	AutoPanSpeed float64

	// ZoomOnScroll makes the wheel zoom. Defaults to true.
	ZoomOnScroll bool

	// PanOnScroll makes the wheel pan. Defaults to false.
	PanOnScroll bool

	// PanOnScrollMode restricts the direction of wheel panning. Defaults to
	// [PanScrollFree].
	PanOnScrollMode model.PanScrollMode

	// ZoomOnDoubleClick makes a double click on the pane zoom in.
	// Defaults to true.
	ZoomOnDoubleClick bool

	// NodeDragThreshold is how far the pointer must move before a node
	// drag begins, in cells. Defaults to 1.
	NodeDragThreshold float64

	// NodeExtent constrains every node to a region of flow space. Nil means
	// unbounded. A node's own extent narrows it further.
	NodeExtent *model.Extent

	// DragHandleLookup resolves the content token at a screen position
	// inside a node. It is what makes a node's drag handle work: the
	// handle is the token, and the rest of the node belongs to the host
	// (REQ-MODEL-021).
	//
	// It is nil by default, which makes the whole node draggable.
	DragHandleLookup func(node model.Node, screen model.Point) (string, bool)

	// PaneDragThreshold is how far the pointer must move before a pane
	// drag begins, in cells. Defaults to 1.
	PaneDragThreshold float64

	// ClickConnect makes a click on a handle start a connection that
	// persists until the next click. Defaults to false.
	ClickConnect bool

	// EnableMouse enables the pointer gestures. Defaults to true. When it
	// is false the flow is fully usable with the keyboard alone.
	EnableMouse bool

	// KeyMap binds the keyboard actions.
	KeyMap model.KeyMap
}

// ChromeOptions configures the fixed overlays.
type ChromeOptions struct {
	// Background is the background pattern.
	Background BackgroundOptions

	// Controls configures the zoom and fit-view buttons.
	Controls ControlsOptions

	// Panels configures the standard panels.
	Panels PanelsOptions

	// ShowToolbars draws a toolbar above the selected node or edge.
	// Defaults to false.
	ShowToolbars bool
}

// BackgroundOptions configures the background pattern.
type BackgroundOptions struct {
	// Variant is the pattern. Defaults to [BackgroundNone].
	Variant BackgroundVariant

	// Gap is the pattern's spacing, in cells. Defaults to 2.
	Gap int

	// Size is the size of the pattern's marks. Defaults to 1.
	Size int

	// Color is the pattern's colour. Nil uses the theme's colour.
	Color *color.Color
}

// BackgroundVariant is the shape of the background pattern.
type BackgroundVariant int

// The background patterns.
const (
	BackgroundNone BackgroundVariant = iota
	BackgroundDots
	BackgroundLines
	BackgroundCross
)

// ControlsOptions configures the controls.
type ControlsOptions struct {
	// Enabled draws the controls. Defaults to true.
	Enabled bool

	// Position is where the controls sit. Defaults to
	// [PanelBottomLeft].
	Position PanelPosition

	// Vertical stacks the controls. Defaults to true.
	Vertical bool

	// ShowZoom, ShowFitView and ShowLock choose which buttons appear.
	// Defaults are true.
	ShowZoom, ShowFitView, ShowLock bool
}

// PanelsOptions configures the standard panels.
type PanelsOptions struct {
	// EnableHelp shows the key-binding help bar. Defaults to false.
	EnableHelp bool

	// EnableInspector shows the focused node's properties. Defaults to
	// false.
	EnableInspector bool

	// EnablePalette shows the registered node types. Defaults to false.
	EnablePalette bool
}

// PanelPosition is where a panel or the controls sit on the canvas.
type PanelPosition int

// The nine panel positions.
const (
	PanelTopLeft PanelPosition = iota
	PanelTopCenter
	PanelTopRight
	PanelBottomLeft
	PanelBottomCenter
	PanelBottomRight
	PanelCenterLeft
	PanelCenter
	PanelCenterRight
)

// String returns the lower-case name of the position.
func (p PanelPosition) String() string {
	switch p {
	case PanelTopLeft:
		return "top-left"
	case PanelTopCenter:
		return "top-center"
	case PanelTopRight:
		return "top-right"
	case PanelBottomLeft:
		return "bottom-left"
	case PanelBottomCenter:
		return "bottom-center"
	case PanelBottomRight:
		return "bottom-right"
	case PanelCenterLeft:
		return "center-left"
	case PanelCenter:
		return "center"
	case PanelCenterRight:
		return "center-right"
	}
	return "unknown"
}

// RenderingOptions configures how the graph is drawn.
type RenderingOptions struct {
	// GlyphSet is the set of glyphs used to draw the graph. Defaults to
	// [GlyphSetUnicode].
	GlyphSet GlyphSet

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
}

// GlyphSet is a set of glyphs used to draw the graph.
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

// withDefaults returns the options with the defaults filled in.
//
// The rules are:
//
//   - The zero Options means the defaults in full (REQ-STORE-001).
//   - Each option group is merged on its own. A group whose fields are all
//     zero is replaced by the default group, so that mentioning one group
//     does not cost you the defaults of the others (REQ-STORE-007).
//   - Within a group that is mentioned, the zoom fields fall back to their
//     defaults when they are zero, because a zero zoom limit or step would
//     make the store reject its own configuration.
//
// A boolean cannot be merged automatically: false and "unset" are the same
// value, so a group whose booleans are all zero is indistinguishable from a
// group that was never mentioned. Such a group inherits the defaults. To turn
// a default-on behaviour off, start from [DefaultOptions] and set the field
// to false, which also keeps the rest of its group at its default.
func (o Options) withDefaults() Options {
	defaults := DefaultOptions()

	// Options holds function fields, so it cannot be compared with ==.
	// reflect.DeepEqual is the test for "the caller said nothing at all".
	if reflect.DeepEqual(o, Options{}) {
		return defaults
	}

	if reflect.DeepEqual(o.Viewport, ViewportOptions{}) {
		o.Viewport = defaults.Viewport
	} else {
		if o.Viewport.MinZoom == 0 {
			o.Viewport.MinZoom = defaults.Viewport.MinZoom
		}
		if o.Viewport.MaxZoom == 0 {
			o.Viewport.MaxZoom = defaults.Viewport.MaxZoom
		}
		if o.Viewport.ZoomStep == 0 {
			o.Viewport.ZoomStep = defaults.Viewport.ZoomStep
		}
		if o.Viewport.WheelZoomStep == 0 {
			o.Viewport.WheelZoomStep = defaults.Viewport.WheelZoomStep
		}
	}

	if reflect.DeepEqual(o.Nodes, NodeOptions{}) {
		o.Nodes = defaults.Nodes
	}

	if reflect.DeepEqual(o.Edges, EdgeOptions{}) {
		o.Edges = defaults.Edges
	}

	if reflect.DeepEqual(o.Interaction, InteractionOptions{}) {
		o.Interaction = defaults.Interaction
	}

	if reflect.DeepEqual(o.Chrome.Background, BackgroundOptions{}) {
		o.Chrome.Background = defaults.Chrome.Background
	}

	if reflect.DeepEqual(o.Chrome.Controls, ControlsOptions{}) {
		o.Chrome.Controls = defaults.Chrome.Controls
	}

	if reflect.DeepEqual(o.Chrome.Panels, PanelsOptions{}) {
		o.Chrome.Panels = defaults.Chrome.Panels
	}

	if reflect.DeepEqual(o.Rendering, RenderingOptions{}) {
		o.Rendering = defaults.Rendering
	}

	return o
}

// DefaultOptions returns the default configuration.
//
//	MinZoom          0.2
//	MaxZoom          5
//	ZoomStep         1.2
//	WheelZoomStep    1.1
//	TextZoomThreshold 0.6
//	ConnectionRadius 1 cell
//	AutoPanMargin    2 cells
//	AutoPanSpeed     20 cells/second
//	Default node     20x3 cells
func DefaultOptions() Options {
	return Options{
		Viewport: ViewportOptions{
			MinZoom:           0.2,
			MaxZoom:           5,
			InitialViewport:   model.Viewport{Zoom: 1},
			TextZoomThreshold: 0.6,
			ZoomStep:          1.2,
			WheelZoomStep:     1.1,
		},
		Nodes: NodeOptions{
			Draggable:     true,
			Connectable:   true,
			Focusable:     true,
			DefaultWidth:  20,
			DefaultHeight: 3,
			HandleMode:    model.HandleModeAuto,
		},
		Edges: EdgeOptions{
			InteractionWidth: 1,
		},
		Interaction: InteractionOptions{
			ElementsSelectable: true,
			PanOnDrag:          true,
			SelectionMode:      model.SelectionFull,
			ConnectionMode:     model.ConnectionStrict,
			ConnectionRadius:   1,
			AutoPanOnConnect:   true,
			AutoPanOnNodeDrag:  true,
			AutoPanOnSelection: true,
			AutoPanMargin:      2,
			AutoPanSpeed:       20,
			ZoomOnScroll:       true,
			PanOnScroll:        false,
			PanOnScrollMode:    model.PanScrollFree,
			ZoomOnDoubleClick:  true,
			NodeDragThreshold:  1,
			PaneDragThreshold:  1,
			EnableMouse:        true,
			KeyMap:             model.DefaultKeyMap(),
		},
		Chrome: ChromeOptions{
			Background: BackgroundOptions{
				Variant: BackgroundNone,
				Gap:     2,
				Size:    1,
			},
			Controls: ControlsOptions{
				Enabled:     true,
				Position:    PanelBottomLeft,
				Vertical:    true,
				ShowZoom:    true,
				ShowFitView: true,
				ShowLock:    true,
			},
		},
		Rendering: RenderingOptions{
			GlyphSet:                  GlyphSetUnicode,
			OnlyRenderVisibleElements: true,
			ElevateNodesOnSelect:      true,
			ElevateEdgesOnSelect:      true,
			BudgetedModeThreshold:     300,
		},
	}
}
