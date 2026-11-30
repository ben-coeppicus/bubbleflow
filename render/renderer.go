// Package render draws a bubbleflow graph into a cell canvas.
//
// The renderer is a pure function of a [core.Snapshot], a canvas size and a
// [Theme]: the same inputs always produce the same output. That is what makes
// the golden-file tests possible, and it is why the renderer never reads the
// clock or any global state.
//
// # Layers
//
// The graph is drawn in the order Svelte Flow uses: the background pattern, then
// the edges, then the nodes, then the overlays, and finally the chrome. Edges
// therefore pass beneath the nodes, exactly as they do in the browser.
package render

import (
	"reflect"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/ben-coeppicus/bubbleflow/core"
)

// Renderer draws graphs.
type Renderer struct {
	theme  Theme
	glyphs glyphs

	nodeRenderers map[string]NodeRenderer
	edgeRenderers map[string]EdgeRenderer
	panels        []PanelContent

	// viewport is the transform of the render in progress. It is a field
	// because the drawing helpers need it, and a renderer is used by one
	// goroutine at a time.
	viewport core.Viewport

	// dashPhase is the position of the dash pattern along an animated
	// edge's path. It advances once per frame, which is what makes an
	// animated edge look like it is moving.
	dashPhase int

	// toolbars produces the toolbars drawn on top of the graph.
	toolbars ToolbarProvider
}

// Options configures a renderer.
type Options struct {
	// Theme is the theme to draw with. Defaults to [DefaultDarkTheme].
	Theme Theme

	// GlyphSet is the set of glyphs to draw with. Defaults to
	// [core.GlyphSetUnicode].
	GlyphSet core.GlyphSet

	// Panels are the blocks of content drawn on top of the graph.
	Panels []PanelContent

	// Toolbars produces the node and edge toolbars drawn on top of the
	// graph. It is nil when there are none.
	Toolbars ToolbarProvider
}

// New returns a renderer.
func New(opts Options) *Renderer {
	theme := opts.Theme
	if reflect.ValueOf(theme).IsZero() {
		theme = DefaultDarkTheme()
	}

	return &Renderer{
		theme:         theme,
		glyphs:        glyphSetFor(opts.GlyphSet),
		nodeRenderers: map[string]NodeRenderer{},
		edgeRenderers: map[string]EdgeRenderer{},
		panels:        opts.Panels,
		toolbars:      opts.Toolbars,
	}
}

// RegisterNodeType registers a renderer for a node type.
//
// The renderer returns the content lines of the node, without the frame.
func (r *Renderer) RegisterNodeType(name string, fn NodeRenderer) {
	if fn == nil {
		delete(r.nodeRenderers, name)
		return
	}
	r.nodeRenderers[name] = fn
}

// RegisterEdgeType registers a renderer for an edge type.
//
// The renderer returns the edge's geometry: a polyline in flow space and the
// position of its label.
func (r *Renderer) RegisterEdgeType(name string, fn EdgeRenderer) {
	if fn == nil {
		delete(r.edgeRenderers, name)
		return
	}
	r.edgeRenderers[name] = fn
}

// NodeRenderer draws the content of a node.
type NodeRenderer func(ctx NodeRenderContext) NodeRenderResult

// NodeRenderResult is what a node renderer produces.
//
// A renderer returns the node's content lines. It may also say that the node
// should not be framed — a free-floating note, say — or report the size it
// needs, which the store then remembers as the node's measured size.
type NodeRenderResult struct {
	// Lines are the node's content, without the frame.
	Lines []string

	// Size is the size the content needs, in cells. It is nil when the
	// renderer does not care.
	Size *core.Dimensions

	// Frame says whether the node is drawn inside a border. It is true
	// unless the renderer says otherwise.
	Frame bool
}

// NodeRenderContext is what a node renderer is given.
type NodeRenderContext struct {
	// Node is the node being drawn.
	Node core.Node

	// Rect is the node's box, in screen cells.
	Rect core.Rect

	// Theme is the active theme.
	Theme Theme
}

// EdgeRenderer draws the geometry of an edge.
type EdgeRenderer func(ctx EdgeRenderContext) EdgeGeometry

// EdgeRenderContext is what an edge renderer is given.
type EdgeRenderContext struct {
	// Edge is the edge being drawn.
	Edge core.Edge

	// Path is the edge's default geometry, in flow space.
	Path core.Path

	// Theme is the active theme.
	Theme Theme
}

// EdgeGeometry is an edge's shape.
type EdgeGeometry struct {
	// Points is the polyline, in flow space.
	Points []core.Point

	// LabelPos is where the label goes, in flow space.
	LabelPos core.Point
}

// Frame is the result of a render pass.
type Frame struct {
	canvas *lipgloss.Canvas
}

// String returns the frame as a styled string, ready for tea.NewView.
func (f *Frame) String() string {
	if f == nil || f.canvas == nil {
		return ""
	}
	return f.canvas.Render()
}

// Width returns the frame's width, in cells.
func (f *Frame) Width() int {
	if f == nil || f.canvas == nil {
		return 0
	}
	return f.canvas.Width()
}

// Height returns the frame's height, in cells.
func (f *Frame) Height() int {
	if f == nil || f.canvas == nil {
		return 0
	}
	return f.canvas.Height()
}

// CellAt returns the rune at a screen position, for hit-testing and tests.
func (f *Frame) CellAt(x, y int) rune {
	if f == nil || f.canvas == nil {
		return 0
	}
	cell := f.canvas.CellAt(x, y)
	if cell == nil {
		return 0
	}
	return []rune(cell.Content)[0]
}

// Canvas returns the underlying cell buffer.
func (f *Frame) Canvas() *lipgloss.Canvas {
	if f == nil {
		return nil
	}
	return f.canvas
}

// Render draws a snapshot into a canvas of the given size.
//
// The drawing is a pure function of the snapshot, the size and the theme.
func (r *Renderer) Render(snapshot core.Snapshot, width, height int) *Frame {
	return r.RenderFrame(snapshot, width, height, 0)
}

// RenderFrame draws a snapshot at a given dash phase.
//
// The phase shifts the dash pattern of an animated edge along its path, so
// drawing the same snapshot at successive phases is what makes the animation
// move. Render is RenderFrame with a phase of zero.
func (r *Renderer) RenderFrame(snapshot core.Snapshot, width, height int, phase int) *Frame {
	if width <= 0 || height <= 0 {
		return &Frame{canvas: lipgloss.NewCanvas(0, 0)}
	}

	canvas := lipgloss.NewCanvas(width, height)
	r.viewport = snapshot.Viewport()
	r.dashPhase = phase

	r.drawBackground(canvas, snapshot, width, height)
	r.drawEdges(canvas, snapshot)
	r.drawNodes(canvas, snapshot)
	r.drawToolbars(canvas, snapshot)
	r.drawOverlays(canvas, snapshot)
	r.drawPanels(canvas, snapshot)

	return &Frame{canvas: canvas}
}

// drawBackground fills the canvas with the background pattern.
func (r *Renderer) drawBackground(canvas *lipgloss.Canvas, snapshot core.Snapshot, width, height int) {
	opts := snapshot.Options()
	if opts.Chrome.Background.Variant == core.BackgroundNone {
		return
	}

	style := styleOf(r.theme.Background)
	gap := opts.Chrome.Background.Gap
	if gap < 2 {
		gap = 2
	}

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			switch opts.Chrome.Background.Variant {
			case core.BackgroundDots:
				if x%gap == 0 && y%gap == 0 {
					setCell(canvas, x, y, r.glyphs.backgroundDot, style)
				}
			case core.BackgroundLines:
				if x%gap == 0 {
					setCell(canvas, x, y, r.glyphs.backgroundLineV, style)
				} else if y%gap == 0 {
					setCell(canvas, x, y, r.glyphs.backgroundLineH, style)
				}
			case core.BackgroundCross:
				if x%gap == 0 && y%gap == 0 {
					setCell(canvas, x, y, r.glyphs.backgroundLineH, style)
				}
			}
		}
	}
}

// drawEdges draws every visible edge.
//
// Edges are drawn before the nodes, so a node covers the edges that pass
// beneath it.
//
// The paths are drawn first and the labels afterwards. A label belongs to one
// edge, but it may lie across another edge's path — and a label is text, so
// the edge under it must not be drawn on top.
func (r *Renderer) drawEdges(canvas *lipgloss.Canvas, snapshot core.Snapshot) {
	opts := snapshot.Options()
	textThreshold := opts.Viewport.TextZoomThreshold
	viewport := snapshot.Viewport()
	_ = viewport

	type labelledEdge struct {
		edge     core.Edge
		geometry edgeGeometry
	}

	var labelled []labelledEdge

	for _, edge := range snapshot.Edges() {
		if edge.Hidden {
			continue
		}

		path, ok := r.edgePath(snapshot, edge)
		if !ok {
			continue
		}

		geometry := screenPath(path, viewport)

		style := r.theme.Edge
		if edge.Selected {
			style = style.Inherit(r.theme.EdgeSelected)
		}
		style = edge.Style.Inherit(style)

		// An animated edge's dash pattern shifts along the path, which is
		// what makes it look like it is moving. The phase is a render
		// parameter, so the animation is deterministic under test.
		phase := 0
		if edge.Animated {
			phase = r.dashPhase
		}

		r.drawEdge(canvas, geometry, styleOf(style), r.glyphs, edge.Animated, phase)

		// The markers are drawn after the path, so that they sit on top of
		// it, and outside the node they point at.
		r.drawMarker(canvas, geometry, edge.MarkerStart, false, styleOf(style), r.glyphs)
		r.drawMarker(canvas, geometry, edge.MarkerEnd, true, styleOf(style), r.glyphs)

		// The label is hidden when the graph is zoomed out.
		if edge.Label == "" || viewport.Zoom < textThreshold {
			continue
		}
		labelled = append(labelled, labelledEdge{edge: edge, geometry: geometry})
	}

	for _, l := range labelled {
		r.drawEdgeLabel(canvas, l.edge, l.geometry)
	}
}

// drawEdgeLabel draws an edge's label at the middle of its path.
//
// The label sits on top of the path, so the path is cleared under it first:
// the text has to be readable, not sit on a line.
func (r *Renderer) drawEdgeLabel(canvas *lipgloss.Canvas, edge core.Edge, geometry edgeGeometry) {
	style := edge.LabelStyle.Inherit(r.theme.EdgeLabel)
	width := ansiWidth(edge.Label)

	x := int(geometry.LabelPos.X) - width/2
	y := int(geometry.LabelPos.Y)

	// A cell of padding on each side of the text.
	for i := -1; i <= width+1; i++ {
		setCell(canvas, x+i, y, ' ', uv.Style{})
	}

	drawText(canvas, x, y, edge.Label, style, width+2)
}

// drawNodes draws every visible node.
func (r *Renderer) drawNodes(canvas *lipgloss.Canvas, snapshot core.Snapshot) {
	focused := snapshot.FocusedID()

	for _, node := range snapshot.Nodes() {
		if node.Hidden {
			continue
		}

		rect := r.nodeRect(snapshot, node)
		if rect.IsEmpty() {
			continue
		}

		r.drawNode(canvas, node, rect, r.theme, node.ID == focused)
		r.drawHandles(canvas, node, rect, r.theme, r.glyphs, r.handlesVisible(snapshot, node))
	}
}

// nodeRect returns a node's box in screen space.
func (r *Renderer) nodeRect(snapshot core.Snapshot, node core.Node) core.Rect {
	bounds := node.Bounds()
	topLeft := snapshot.Viewport().Project(core.Point{X: bounds.X, Y: bounds.Y})
	bottomRight := snapshot.Viewport().Project(core.Point{X: bounds.X + bounds.Width, Y: bounds.Y + bounds.Height})

	return core.Rect{
		X:      topLeft.X,
		Y:      topLeft.Y,
		Width:  bottomRight.X - topLeft.X,
		Height: bottomRight.Y - topLeft.Y,
	}
}

// handlesVisible reports whether a node's handles should be drawn.
func (r *Renderer) handlesVisible(snapshot core.Snapshot, node core.Node) bool {
	if node.Selected || node.ID == snapshot.FocusedID() {
		return true
	}
	if snapshot.ConnectionState().InProgress {
		return true
	}
	return false
}

// edgePath returns an edge's path, in flow space.
func (r *Renderer) edgePath(snapshot core.Snapshot, edge core.Edge) (core.Path, bool) {
	if custom, ok := r.edgeRenderers[edge.Type]; ok {
		geometry := custom(EdgeRenderContext{
			Edge:  edge,
			Path:  core.Path{},
			Theme: r.theme,
		})
		return core.Path{
			Points:   geometry.Points,
			LabelPos: geometry.LabelPos,
		}, true
	}

	source, ok := snapshot.Node(edge.Source)
	if !ok {
		return core.Path{}, false
	}
	target, ok := snapshot.Node(edge.Target)
	if !ok {
		return core.Path{}, false
	}

	sourcePoint := handlePoint(source, edge.SourceHandleID, core.HandleSource)
	targetPoint := handlePoint(target, edge.TargetHandleID, core.HandleTarget)

	params := core.PathParams{
		SourceX:        sourcePoint.X,
		SourceY:        sourcePoint.Y,
		TargetX:        targetPoint.X,
		TargetY:        targetPoint.Y,
		SourcePosition: handleSide(source, edge.SourceHandleID, core.HandleSource),
		TargetPosition: handleSide(target, edge.TargetHandleID, core.HandleTarget),
	}

	return core.EdgePath(edge.Type, params), true
}

// handlePoint returns the flow-space position of a node's handle.
func handlePoint(node core.Node, handleID *string, handleType core.HandleType) core.Point {
	handle, ok := node.FindHandle(derefString(handleID), handleType)
	if !ok {
		side := node.SourcePosition
		if handleType == core.HandleTarget {
			side = node.TargetPosition
		}
		handle = core.Handle{Type: handleType, Side: side, Offset: 0.5}
	}
	return node.HandlePosition(handle)
}

// handleSide returns the side a handle sits on.
func handleSide(node core.Node, handleID *string, handleType core.HandleType) core.Position {
	handle, ok := node.FindHandle(derefString(handleID), handleType)
	if !ok {
		side := node.SourcePosition
		if handleType == core.HandleTarget {
			side = node.TargetPosition
		}
		return side
	}
	return handle.Side
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// uvStyle is the cell style used for the parts drawn cell by cell.
type uvStyle = uv.Style
