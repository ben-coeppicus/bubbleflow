package engine

import "github.com/ben-coeppicus/bubbleflow/model"

// Snapshot is an immutable view of a store, handed to the renderer.
//
// It is a copy: nothing in it can change the store, which is what makes
// rendering a pure function of the snapshot.
type Snapshot struct {
	nodes     []model.Node
	edges     []model.Edge
	selection model.Selection
	focusedID string

	// chromeFocus is the id of the focused chrome element, if any.
	chromeFocus string

	// interactive reports whether pointer gestures may change the graph.
	interactive bool

	// hoverNodeID and hoverEdgeID are the elements the pointer is over.
	hoverNodeID string
	hoverEdgeID string

	viewport model.Viewport
	width    int
	height   int
	opts     Options

	// selectRect is the rubber-band rectangle, in flow space.
	selectRect model.Rect

	// connection is the connection in progress, if any.
	connection model.ConnectionState
}

// Nodes returns the nodes in the snapshot, in insertion order.
func (s Snapshot) Nodes() []model.Node {
	return append([]model.Node(nil), s.nodes...)
}

// Edges returns the edges in the snapshot, in insertion order.
func (s Snapshot) Edges() []model.Edge {
	return append([]model.Edge(nil), s.edges...)
}

// Node returns the node with the given id.
func (s Snapshot) Node(id string) (model.Node, bool) {
	for _, n := range s.nodes {
		if n.ID == id {
			return n, true
		}
	}
	return model.Node{}, false
}

// Edge returns the edge with the given id.
func (s Snapshot) Edge(id string) (model.Edge, bool) {
	for _, e := range s.edges {
		if e.ID == id {
			return e, true
		}
	}
	return model.Edge{}, false
}

// Selection returns the snapshot's selection.
func (s Snapshot) Selection() model.Selection {
	return s.selection.Copy()
}

// FocusedID returns the id of the element that has keyboard focus.
func (s Snapshot) FocusedID() string { return s.focusedID }

// ChromeFocus returns the id of the focused chrome element, if any.
//
// It is empty when the graph's element focus is in charge.
func (s Snapshot) ChromeFocus() string { return s.chromeFocus }

// Interactive reports whether pointer gestures may change the graph.
func (s Snapshot) Interactive() bool { return s.interactive }

// HoveredNodeID returns the id of the node the pointer is over, if any.
func (s Snapshot) HoveredNodeID() string { return s.hoverNodeID }

// HoveredEdgeID returns the id of the edge the pointer is over, if any.
func (s Snapshot) HoveredEdgeID() string { return s.hoverEdgeID }

// Viewport returns the snapshot's viewport.
func (s Snapshot) Viewport() model.Viewport { return s.viewport }

// Size returns the canvas size the snapshot was taken at, in cells.
func (s Snapshot) Size() (width, height int) { return s.width, s.height }

// Options returns the configuration the snapshot was taken under.
func (s Snapshot) Options() Options { return s.opts }

// ConnectionState returns the connection in progress, if any.
func (s Snapshot) ConnectionState() model.ConnectionState {
	return s.connection
}

// SelectionRect returns the rubber-band rectangle, in flow space. It reports
// false when no selection is in progress.
func (s Snapshot) SelectionRect() (model.Rect, bool) {
	if s.selectRect.IsEmpty() {
		return model.Rect{}, false
	}
	return s.selectRect, true
}

// NodeBounds returns the bounds of every node in the snapshot.
func (s Snapshot) NodeBounds() model.Rect {
	return model.GetNodesBounds(s.nodes)
}

// DefaultFitPadding is the margin a fit uses when the caller does not ask
// for one: five per cent of the content's own size (REQ-VIEW-022).
var DefaultFitPadding = model.Padding{Fraction: 0.05}

// FitViewOptions configures [Store.FitView].
type FitViewOptions struct {
	// Padding is the margin around the fitted content. The zero value means
	// [DefaultFitPadding].
	Padding model.Padding

	// Nodes restricts the fit to the given node ids and the edges between
	// them. A nil list fits everything; an empty list fits nothing.
	Nodes []string

	// IncludeHiddenNodes includes hidden nodes in the bounds. Defaults to
	// false.
	//
	// By default a fit ignores the hidden nodes (REQ-VIEW-024).
	IncludeHiddenNodes bool

	// MinZoom and MaxZoom override the store's zoom limits for this call.
	// Zero means "use the store's limits".
	MinZoom, MaxZoom float64

	// Duration is the animation duration in milliseconds. Zero means the
	// viewport changes instantly.
	Duration int

	// Ease is the easing function of the animation.
	Ease func(float64) float64
}

// FitBoundsOptions configures [Store.FitBounds].
type FitBoundsOptions struct {
	// Padding is the margin around the fitted rectangle. The zero value means
	// [DefaultFitPadding].
	Padding model.Padding

	// Duration is the animation duration in milliseconds.
	Duration int

	// Ease is the easing function of the animation.
	Ease func(float64) float64
}

// SetCenterOptions configures [Store.SetCenter].
type SetCenterOptions struct {
	// Zoom sets the zoom as well. Zero means "keep the current zoom".
	Zoom float64

	// Duration is the animation duration in milliseconds.
	Duration int

	// Ease is the easing function of the animation.
	Ease func(float64) float64
}

// ZoomOptions configures a zoom operation.
type ZoomOptions struct {
	// Duration is the animation duration in milliseconds.
	Duration int

	// Ease is the easing function of the animation.
	Ease func(float64) float64
}
