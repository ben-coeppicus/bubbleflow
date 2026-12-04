package render

import (
	"math"
	"reflect"

	"charm.land/lipgloss/v2"
	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	uv "github.com/charmbracelet/ultraviolet"
)

// Renderer draws graphs.
type Renderer struct {
	theme  Theme
	glyphs glyphs

	// opts is the configuration the renderer was built with.
	opts Options

	nodeRenderers map[string]NodeRenderer
	edgeRenderers map[string]EdgeRenderer
	panels        []PanelContent

	// viewport is the transform of the render in progress. It is a field
	// because the drawing helpers need it, and a renderer is used by one
	// goroutine at a time.
	viewport model.Viewport

	// dashPhase is the position of the dash pattern along an animated
	// edge's path. It advances once per frame, which is what makes an
	// animated edge look like it is moving.
	dashPhase int

	// toolbars produces the toolbars drawn on top of the graph.
	toolbars ToolbarProvider

	// nodeInfo holds the display names and descriptions of the registered
	// node types.
	nodeInfo map[string]NodeTypeInfo

	// brailleTypes are the edge types that are drawn with braille dots
	// (REQ-RENDER-039).
	brailleTypes map[string]bool

	// warned holds the node and edge types that have already been reported,
	// so that an unregistered type is reported once and not once per
	// element (REQ-RENDER-023).
	warned map[string]bool

	// warn receives the warnings. It defaults to the standard logger.
	warn func(format string, args ...any)

	// canvasWidth and canvasHeight are the size of the frame in progress.
	canvasWidth  int
	canvasHeight int

	// reduced says that the frame is drawn in the reduced-detail mode: the
	// text, the handles and the labels are left out, because there are
	// more elements on the canvas than the frame budget allows
	// (REQ-RENDER-082).
	reduced bool

	// The background of the frame in progress, kept so that a cell erased
	// by a group's clipping can be given the pattern again.
	bgVariant BackgroundVariant
	bgGap     int
	bgStyle   uv.Style

	// paths caches the flow-space path of every edge (REQ-RENDER-081).
	paths pathCache
}

// Options configures a renderer.
type Options struct {
	// Theme is the theme to draw with. Defaults to [DefaultDarkTheme].
	Theme Theme

	// GlyphSet is the set of glyphs to draw with. Defaults to
	// [GlyphSetUnicode].
	//
	// The three sets are interchangeable: ASCII, Unicode and Nerd Font
	// (REQ-RENDER-044).
	GlyphSet GlyphSet

	// Panels are the blocks of content drawn on top of the graph.
	Panels []PanelContent

	// Toolbars produces the node and edge toolbars drawn on top of the
	// graph. It is nil when there are none.
	Toolbars ToolbarProvider

	// Warn receives the warnings about unregistered node and edge types. It
	// is nil by default: a library that writes to the host's log unbidden
	// is rude, and a warning on every frame would be worse. A host that
	// wants to know sets it (REQ-RENDER-023).
	Warn func(format string, args ...any)

	// Rendering configures how the graph is drawn.
	Rendering RenderingOptions

	// Background configures the background pattern.
	Background BackgroundOptions
}

// New returns a renderer.
func New(opts Options) *Renderer {
	opts = opts.withDefaults()

	theme := opts.Theme
	if reflect.ValueOf(theme).IsZero() {
		theme = DefaultDarkTheme()
	}

	warn := opts.Warn

	return &Renderer{
		theme:         theme,
		glyphs:        glyphSetFor(opts.GlyphSet),
		nodeRenderers: map[string]NodeRenderer{},
		edgeRenderers: map[string]EdgeRenderer{},
		brailleTypes:  map[string]bool{},
		panels:        opts.Panels,
		toolbars:      opts.Toolbars,
		warned:        map[string]bool{},
		warn:          warn,
		opts:          opts,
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
//
// The registry maps an edge type to the renderer that draws it, and the
// renderer is invoked with the edge, its computed path and the theme
// (REQ-RENDER-040).
func (r *Renderer) RegisterEdgeType(name string, fn EdgeRenderer) {
	if fn == nil {
		delete(r.edgeRenderers, name)
		return
	}
	r.edgeRenderers[name] = fn
}

// NodeTypes returns the names of the registered node types.
//
// It is what the node palette reads, so that the palette and the registry
// cannot disagree (REQ-CHROME-025).
func (r *Renderer) NodeTypes() []string {
	types := make([]string, 0, len(r.nodeRenderers))
	for name := range r.nodeRenderers {
		types = append(types, name)
	}
	sortStrings(types)
	return types
}

// DescribeNodeType gives a node type a display name and a description.
//
// The palette reads them, so that the palette and the registry cannot
// disagree (REQ-CHROME-025).
func (r *Renderer) DescribeNodeType(nodeType, name, description string) {
	if r.nodeInfo == nil {
		r.nodeInfo = map[string]NodeTypeInfo{}
	}
	r.nodeInfo[nodeType] = NodeTypeInfo{
		Type:        nodeType,
		Name:        name,
		Description: description,
	}
}

// NodeTypeInfo returns a node type's display name and description.
//
// Either may be empty.
//
// It is what makes the renderer satisfy [panels.PaletteRegistry].
func (r *Renderer) NodeTypeInfo(nodeType string) (string, string) {
	info, ok := r.nodeInfo[nodeType]
	if !ok {
		return "", ""
	}
	return info.Name, info.Description
}

// NodeTypeInfo describes a registered node type.
type NodeTypeInfo struct {
	// Type is the node type's name.
	Type string

	// Name is the type's display name.
	Name string

	// Description says what the type is for.
	Description string
}

// RegisterBrailleEdgeType registers an edge renderer that draws its edges
// with braille dots.
//
// A braille cell is a dot matrix of two columns by four rows, so the edge has
// sub-cell resolution: a smooth curve reads as a curve rather than as a
// staircase. The cost is that a braille cell cannot share its space with
// anything else (REQ-RENDER-039).
func (r *Renderer) RegisterBrailleEdgeType(name string, fn EdgeRenderer) {
	r.RegisterEdgeType(name, fn)
	if fn == nil {
		delete(r.brailleTypes, name)
		return
	}
	r.brailleTypes[name] = true
}

// EdgeTypes returns the names of the registered edge types.
func (r *Renderer) EdgeTypes() []string {
	types := make([]string, 0, len(r.edgeRenderers))
	for name := range r.edgeRenderers {
		types = append(types, name)
	}
	sortStrings(types)
	return types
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
	Size *model.Dimensions

	// NoFrame says that the node is drawn without a border. It is false
	// unless the renderer says otherwise, so a renderer that returns only
	// its lines gets the standard frame (REQ-RENDER-024).
	NoFrame bool
}

// NodeRenderContext is what a node renderer is given.
type NodeRenderContext struct {
	// Node is the node being drawn.
	Node model.Node

	// Rect is the node's box, in screen cells.
	Rect model.Rect

	// Theme is the active theme.
	Theme Theme
}

// EdgeRenderer draws the geometry of an edge.
type EdgeRenderer func(ctx EdgeRenderContext) EdgeGeometry

// EdgeRenderContext is what an edge renderer is given.
type EdgeRenderContext struct {
	// Edge is the edge being drawn.
	Edge model.Edge

	// Path is the edge's default geometry, in flow space. A custom renderer
	// may adapt it rather than replace it.
	Path model.Path

	// Theme is the active theme.
	Theme Theme
}

// EdgeGeometry is an edge's shape.
type EdgeGeometry struct {
	// Points is the polyline, in flow space.
	Points []model.Point

	// LabelPos is where the label goes, in flow space.
	LabelPos model.Point
}

// Frame is the result of a render pass.
//
// It is a wrapper rather than a bare [lipgloss.Canvas], so that the Charm
// type stays out of the headline API and the substrate can be swapped later
// without a breaking change (REQ-RENDER-006).
type Frame struct {
	canvas *lipgloss.Canvas

	// chrome is the compositor of the chrome layers, which knows where every
	// panel, toolbar and control is.
	chrome *lipgloss.Compositor
}

// String returns the frame as a styled string, ready for tea.NewView.
//
// It is the styled string form of the canvas (REQ-RENDER-003).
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
	if cell == nil || cell.Content == "" {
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

// ChromeHit returns the id of the chrome element under a screen position.
//
// It is how a host finds out that a click landed on a panel, a toolbar or a
// control rather than on the graph (REQ-CHROME-040).
func (f *Frame) ChromeHit(x, y int) (string, bool) {
	if f == nil || f.chrome == nil {
		return "", false
	}
	hit := f.chrome.Hit(x, y)
	if hit.Empty() {
		return "", false
	}
	return hit.ID(), true
}

// Render draws a snapshot into a canvas of the given size.
//
// The canvas is exactly `width × height` cells, and the result is a
// [Frame] (REQ-RENDER-001).
//
// The drawing is a pure function of the snapshot, the size and the theme: it
// reads no clock, uses no randomness, and mutates nothing
// (REQ-RENDER-002, REQ-QUAL-003).
func (r *Renderer) Render(snapshot engine.Snapshot, width, height int) *Frame {
	return r.RenderFrame(snapshot, width, height, 0)
}

// RenderFrame draws a snapshot at a given dash phase.
//
// The frame is exactly `width × height` cells, and the renderer accepts a
// changed canvas size: the content is re-rendered from the snapshot
// (REQ-RENDER-005).
//
// The phase shifts the dash pattern of an animated edge along its path, so
// drawing the same snapshot at successive phases is what makes the animation
// move. Render is RenderFrame with a phase of zero.
//
// The layers are drawn from bottom to top: the background pattern, the
// edges, the nodes, the overlays — the selection rectangle and the connection
// line — the handles, and finally the chrome. The chrome is composited on
// top and never moves with the viewport (REQ-RENDER-010, REQ-RENDER-013).
func (r *Renderer) RenderFrame(snapshot engine.Snapshot, width, height int, phase int) *Frame {
	if width <= 0 || height <= 0 {
		return &Frame{canvas: lipgloss.NewCanvas(0, 0)}
	}

	canvas := lipgloss.NewCanvas(width, height)
	r.viewport = snapshot.Viewport()
	r.dashPhase = phase
	r.canvasWidth = width
	r.canvasHeight = height

	// The reduced-detail mode is a frame budget, not a setting: a graph
	// with too many elements on the canvas is drawn without its text.
	r.reduced = false
	if threshold := r.opts.Rendering.BudgetedModeThreshold; threshold > 0 {
		if r.visibleCount(snapshot) > threshold {
			r.reduced = true
		}
	}

	r.drawBackground(canvas, snapshot, width, height)
	r.drawEdges(canvas, snapshot)
	r.drawNodes(canvas, snapshot)
	r.drawOverlays(canvas, snapshot)
	r.drawAllHandles(canvas, snapshot)

	// The chrome is composited on top of the graph: the panels, the
	// toolbars and the controls.
	compositor := lipgloss.NewCompositor()
	for _, layer := range r.chromeLayers(snapshot) {
		compositor.AddLayers(layer)
	}
	compositor.Draw(canvas, canvas.Bounds())

	return &Frame{canvas: canvas, chrome: compositor}
}

// visibleCount returns the number of elements that are on the canvas.
//
// It is what the frame budget is measured against (REQ-RENDER-082).
func (r *Renderer) visibleCount(snapshot engine.Snapshot) int {
	nodes := snapshot.Nodes()
	hidden := model.HiddenNodes(nodes)

	count := 0

	for _, node := range nodes {
		if hidden[node.ID] {
			continue
		}
		if !r.visible(r.nodeRect(snapshot, node)) {
			continue
		}
		count++
	}

	for _, edge := range snapshot.Edges() {
		if edge.Hidden {
			continue
		}
		count++
	}

	return count
}

// canvasRect returns the canvas's own rectangle, in screen cells.
func canvasRect(width, height int) model.Rect {
	return model.Rect{X: 0, Y: 0, Width: float64(width), Height: float64(height)}
}

// visible reports whether a rectangle is on the canvas.
//
// Culling is what keeps the cost of a frame proportional to what is on screen
// rather than to the size of the graph (REQ-QUAL-012).
func (r *Renderer) visible(rect model.Rect) bool {
	if !r.opts.Rendering.OnlyRenderVisibleElements {
		return true
	}
	return rect.Intersects(canvasRect(r.canvasWidth, r.canvasHeight))
}

// drawBackground fills the canvas with the background pattern.
//
// The pattern is drawn in screen space, so its density stays constant as the
// viewport zooms (REQ-CHROME-002). It is configurable with a variant, a gap,
// a glyph size and a colour (REQ-CHROME-003).
//
// With no background configured, the background layer draws nothing
// (REQ-CHROME-004).
func (r *Renderer) drawBackground(canvas *lipgloss.Canvas, snapshot engine.Snapshot, width, height int) {
	r.canvasWidth = width
	r.canvasHeight = height
	r.bgVariant = r.opts.Background.Variant
	r.bgGap = r.opts.Background.Gap
	if r.bgGap < 2 {
		r.bgGap = 2
	}

	background := r.theme.Background
	if color := r.opts.Background.Color; color != nil {
		background = background.Foreground(*color)
	}
	r.bgStyle = styleOf(background)

	// The background colour is painted over the whole canvas, so that the
	// pattern sits on it and the canvas does not show through
	// (REQ-RENDER-012).
	if r.opts.Background.Variant != BackgroundNone || background.GetBackground() != (lipgloss.NoColor{}) {
		fillRect(canvas, canvasRect(width, height), r.bgStyle)
	}

	if r.opts.Background.Variant == BackgroundNone {
		return
	}

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r.drawBackgroundCell(canvas, x, y)
		}
	}
}

// drawBackgroundCell draws the background pattern's mark at a position, if
// there is one.
//
// The pattern comes in three variants — dots, lines and cross — and each one
// marks the cells its own gap gives it (REQ-CHROME-001).
func (r *Renderer) drawBackgroundCell(canvas *lipgloss.Canvas, x, y int) {
	switch r.bgVariant {
	case BackgroundDots:
		if x%r.bgGap == 0 && y%r.bgGap == 0 {
			setCell(canvas, x, y, r.glyphs.backgroundDot, r.bgStyle)
		}
	case BackgroundLines:
		if x%r.bgGap == 0 && y%r.bgGap == 0 {
			setCell(canvas, x, y, r.glyphs.backgroundCross, r.bgStyle)
		} else if x%r.bgGap == 0 {
			setCell(canvas, x, y, r.glyphs.backgroundLineV, r.bgStyle)
		} else if y%r.bgGap == 0 {
			setCell(canvas, x, y, r.glyphs.backgroundLineH, r.bgStyle)
		}
	case BackgroundCross:
		if x%r.bgGap == 0 && y%r.bgGap == 0 {
			setCell(canvas, x, y, r.glyphs.backgroundCross, r.bgStyle)
		}
	}
}

// eraseCell clears a cell and gives it the background pattern again.
//
// It is how a group clips the parts of its children that fall outside it.
func (r *Renderer) eraseCell(canvas *lipgloss.Canvas, x, y int) {
	setCell(canvas, x, y, ' ', uv.Style{})
	r.drawBackgroundCell(canvas, x, y)
}

// drawEdges draws every visible edge.
//
// Edges are drawn before the nodes, so a node covers the edges that pass
// beneath it (REQ-RENDER-011).
//
// The paths are drawn first and the labels afterwards. A label belongs to one
// edge, but it may lie across another edge's path — and a label is text, so
// the edge under it must not be drawn on top.
func (r *Renderer) drawEdges(canvas *lipgloss.Canvas, snapshot engine.Snapshot) {
	textThreshold := r.opts.Rendering.TextZoomThreshold
	viewport := snapshot.Viewport()

	type labelledEdge struct {
		edge     model.Edge
		geometry edgeGeometry
	}

	var labelled []labelledEdge

	// The edges of this frame are the ones the cache keeps: the entries of
	// the edges that are gone are dropped at the end of the frame, so that
	// the cache does not grow for ever (REQ-RENDER-081).
	live := map[string]bool{}

	for _, edge := range r.orderedEdges(snapshot) {
		live[edge.ID] = true

		if edge.Hidden {
			continue
		}

		path, ok := r.edgePath(snapshot, edge)
		if !ok {
			continue
		}

		geometry := screenPath(path, viewport)

		if r.opts.Rendering.OnlyRenderVisibleElements && !geometry.visible(r.canvasWidth, r.canvasHeight) {
			continue
		}

		// The edge is drawn with the theme's edge style, the selected
		// style when it is selected, and its own style when it has one
		// (REQ-RENDER-035).
		style := r.theme.Edge
		if edge.Selected {
			style = inherit(style, r.theme.EdgeSelected)
		}
		style = inherit(style, edge.Style)
		// An animated edge's dash pattern shifts along the path, which is
		// what makes it look like it is moving. The phase is a render
		// parameter, so the animation is deterministic under test.
		phase := 0
		if edge.Animated {
			phase = r.dashPhase
		}

		if r.brailleTypes[edge.Type] {
			r.drawBrailleEdge(canvas, geometry, styleOf(style))
		} else {
			r.drawEdge(canvas, geometry, styleOf(style), r.glyphs, edge.Animated, phase)
		}

		// The markers are drawn after the path, so that they sit on top of
		// it, and outside the node they point at.
		r.drawMarker(canvas, geometry, edge.MarkerStart, false, styleOf(style), r.glyphs)
		r.drawMarker(canvas, geometry, edge.MarkerEnd, true, styleOf(style), r.glyphs)

		// The label is hidden when the graph is zoomed out, and in the
		// reduced-detail mode.
		if edge.Label == "" || r.reduced || viewport.Zoom < textThreshold {
			continue
		}
		labelled = append(labelled, labelledEdge{edge: edge, geometry: geometry})
	}

	for _, l := range labelled {
		r.drawEdgeLabel(canvas, l.edge, l.geometry)
	}

	r.paths.prune(live)
}

// orderedEdges returns the edges in the order they are drawn: by z-index,
// then by insertion order (REQ-RENDER-034).
func (r *Renderer) orderedEdges(snapshot engine.Snapshot) []model.Edge {
	edges := snapshot.Edges()

	ordered := make([]model.Edge, 0, len(edges))
	for _, edge := range edges {
		if r.opts.Rendering.ElevateEdgesOnSelect && edge.Selected {
			edge.ZIndex++
		}
		ordered = append(ordered, edge)
	}

	for i := 1; i < len(ordered); i++ {
		for j := i; j > 0 && ordered[j].ZIndex < ordered[j-1].ZIndex; j-- {
			ordered[j], ordered[j-1] = ordered[j-1], ordered[j]
		}
	}
	return ordered
}

// drawEdgeLabel draws an edge's label at the middle of its path.
//
// The label is drawn centred on the edge's label position, in the theme's
// label style, over an opaque background (REQ-RENDER-037).
//
// The label sits on top of the path, so the path is cleared under it first:
// the text has to be readable, not sit on a line.
func (r *Renderer) drawEdgeLabel(canvas *lipgloss.Canvas, edge model.Edge, geometry edgeGeometry) {
	style := inherit(r.theme.EdgeLabel, edge.LabelStyle)
	width := ansiWidth(edge.Label)

	x := int(geometry.LabelPos.X) - width/2
	y := int(geometry.LabelPos.Y)

	// A label that does not fit is skipped rather than moved.
	if x < 0 || x+width > canvas.Width() || y < 0 || y >= canvas.Height() {
		return
	}

	// A cell of padding on each side of the text.
	background := styleOf(inherit(r.theme.EdgeLabelBackground, edge.LabelStyle))
	for i := -1; i <= width+1; i++ {
		setCell(canvas, x+i, y, ' ', background)
	}

	drawText(canvas, x, y, edge.Label, style, width+2)
}

// drawNodes draws every visible node.
func (r *Renderer) drawNodes(canvas *lipgloss.Canvas, snapshot engine.Snapshot) {
	focused := snapshot.FocusedID()

	// The threshold is compared against the viewport's zoom, not against a
	// node's size on the screen (REQ-RENDER-072).
	showText := snapshot.Viewport().Zoom >= r.opts.Rendering.TextZoomThreshold && !r.reduced

	nodes := snapshot.Nodes()
	hidden := model.HiddenNodes(nodes)

	visible := make([]model.Node, 0, len(nodes))
	for _, node := range nodes {
		if hidden[node.ID] {
			continue
		}
		visible = append(visible, node)
	}

	elevate := func(node model.Node) bool {
		return r.opts.Rendering.ElevateNodesOnSelect && node.Selected
	}

	for _, node := range model.DrawOrderFunc(visible, elevate) {
		rect := r.nodeRect(snapshot, node)
		if rect.IsEmpty() {
			continue
		}
		if !r.visible(rect) {
			continue
		}

		r.drawNode(canvas, node, rect, r.theme, node.ID == focused, showText)

		// A child is clipped to its group (REQ-SUB-011).
		r.clipToParent(canvas, snapshot, node, rect)
	}
}

// clipToParent erases the parts of a node that fall outside its group.
//
// The group is a container: what is inside it stays inside it. The cells that
// are erased are given the background pattern again, so that the canvas does
// not end up with a hole in it.
func (r *Renderer) clipToParent(canvas *lipgloss.Canvas, snapshot engine.Snapshot, node model.Node, rect model.Rect) {
	if node.ParentID == "" || node.ExpandParent {
		return
	}

	parent, ok := snapshot.Node(node.ParentID)
	if !ok {
		return
	}

	parentRect := r.nodeRect(snapshot, parent)

	left := int(math.Floor(rect.X))
	top := int(math.Floor(rect.Y))
	right := int(math.Ceil(rect.X + rect.Width))
	bottom := int(math.Ceil(rect.Y + rect.Height))

	pLeft := int(math.Floor(parentRect.X))
	pTop := int(math.Floor(parentRect.Y))
	pRight := int(math.Ceil(parentRect.X + parentRect.Width))
	pBottom := int(math.Ceil(parentRect.Y + parentRect.Height))

	for y := top; y < bottom; y++ {
		for x := left; x < right; x++ {
			if x >= pLeft && x < pRight && y >= pTop && y < pBottom {
				continue
			}
			r.eraseCell(canvas, x, y)
		}
	}
}

// drawHandles draws the handles of the nodes whose handles are relevant.
func (r *Renderer) drawAllHandles(canvas *lipgloss.Canvas, snapshot engine.Snapshot) {

	nodes := snapshot.Nodes()
	hidden := model.HiddenNodes(nodes)

	visible := make([]model.Node, 0, len(nodes))
	for _, node := range nodes {
		if hidden[node.ID] {
			continue
		}
		visible = append(visible, node)
	}

	for _, node := range model.DrawOrder(visible) {
		rect := r.nodeRect(snapshot, node)
		if rect.IsEmpty() || !r.visible(rect) {
			continue
		}
		if r.reduced {
			continue
		}
		r.drawHandlesFor(canvas, node, rect, r.theme, r.glyphs, r.handlesVisible(snapshot, node))
	}

	// The focused node's resize corners are drawn last, so that they are
	// not covered by the node's own frame.
	r.drawResizeCorners(canvas, snapshot)
}

// drawResizeCorners draws the resize corners of the focused node.
//
// The corners are the hit targets of the resize gesture, so they have to be
// visible (REQ-INPUT-100).
func (r *Renderer) drawResizeCorners(canvas *lipgloss.Canvas, snapshot engine.Snapshot) {
	focused := snapshot.FocusedID()
	if focused == "" {
		return
	}

	node, ok := snapshot.Node(focused)
	if !ok || model.EffectiveHidden(snapshot.Nodes(), node) {
		return
	}

	rect := r.nodeRect(snapshot, node)
	if rect.IsEmpty() {
		return
	}

	style := styleOf(r.theme.NodeFocused)

	corners := []model.Point{
		{X: rect.X, Y: rect.Y},
		{X: rect.X + rect.Width - 1, Y: rect.Y},
		{X: rect.X, Y: rect.Y + rect.Height - 1},
		{X: rect.X + rect.Width - 1, Y: rect.Y + rect.Height - 1},
	}

	for _, corner := range corners {
		setCell(canvas, int(corner.X), int(corner.Y), r.glyphs.resizeCorner, style)
	}
}

// nodeRect returns a node's box in screen space.
func (r *Renderer) nodeRect(snapshot engine.Snapshot, node model.Node) model.Rect {
	bounds := node.Bounds()
	topLeft := snapshot.Viewport().Project(model.Point{X: bounds.X, Y: bounds.Y})
	bottomRight := snapshot.Viewport().Project(model.Point{X: bounds.X + bounds.Width, Y: bounds.Y + bounds.Height})

	return model.Rect{
		X:      topLeft.X,
		Y:      topLeft.Y,
		Width:  bottomRight.X - topLeft.X,
		Height: bottomRight.Y - topLeft.Y,
	}
}

// handlesVisible reports whether a node's handles should be drawn.
func (r *Renderer) handlesVisible(snapshot engine.Snapshot, node model.Node) bool {
	if r.opts.Rendering.AlwaysShowHandles {
		return true
	}
	if node.Selected || node.ID == snapshot.FocusedID() {
		return true
	}
	if node.ID == snapshot.HoveredNodeID() {
		return true
	}
	if snapshot.ConnectionState().InProgress {
		return true
	}
	return false
}

// edgePath returns an edge's path, in flow space.
func (r *Renderer) edgePath(snapshot engine.Snapshot, edge model.Edge) (model.Path, bool) {
	source, ok := snapshot.Node(edge.Source)
	if !ok {
		return model.Path{}, false
	}
	target, ok := snapshot.Node(edge.Target)
	if !ok {
		return model.Path{}, false
	}

	// An edge that names a handle its endpoint does not have is dangling,
	// and is not drawn (REQ-MODEL-030).
	if !edgeHandlesExist(source, edge.SourceHandleID, model.HandleSource) {
		return model.Path{}, false
	}
	if !edgeHandlesExist(target, edge.TargetHandleID, model.HandleTarget) {
		return model.Path{}, false
	}

	sourcePoint := handlePoint(source, edge.SourceHandleID, model.HandleSource)
	targetPoint := handlePoint(target, edge.TargetHandleID, model.HandleTarget)

	params := model.PathParams{
		SourceX:        sourcePoint.X,
		SourceY:        sourcePoint.Y,
		TargetX:        targetPoint.X,
		TargetY:        targetPoint.Y,
		SourcePosition: handleSide(source, edge.SourceHandleID, model.HandleSource),
		TargetPosition: handleSide(target, edge.TargetHandleID, model.HandleTarget),
	}

	// A degenerate edge — one that starts and ends in the same place — has
	// no path to draw (REQ-RENDER-030).
	if sourcePoint == targetPoint {
		return model.Path{}, false
	}

	// The path is computed in flow space, so it is cached: a pan re-projects
	// the cached path instead of re-sampling the curve (REQ-RENDER-081).
	defaultPath, cached := r.paths.get(edge.ID, edge.Type, sourcePoint, targetPoint, params.SourcePosition, params.TargetPosition)
	if !cached {
		defaultPath = model.EdgePath(edge.Type, params)
		r.paths.put(edge.ID, edge.Type, sourcePoint, targetPoint, params.SourcePosition, params.TargetPosition, defaultPath)
	}

	if custom, ok := r.edgeRenderers[edge.Type]; ok {
		geometry := custom(EdgeRenderContext{
			Edge:  edge,
			Path:  defaultPath,
			Theme: r.theme,
		})
		return model.Path{
			Points:   geometry.Points,
			LabelPos: geometry.LabelPos,
		}, true
	}

	if edge.Type != "" && !model.IsBuiltInEdgeType(edge.Type) {
		r.warnOnce("edge", edge.Type)
	}

	return defaultPath, true
}

// pathCache holds the flow-space path of every edge the renderer has drawn.
//
// The path is computed in flow space, so it does not change when the
// viewport moves: panning re-projects the cached path instead of re-sampling
// the curve (REQ-RENDER-081).
//
// An entry is dropped when the edge's endpoints or its type change, because
// those are what the path is computed from.
type pathCache struct {
	entries map[string]cachedPath

	// hits and misses count the cache's use. They are here for the tests,
	// which assert that a pan does not re-sample the paths.
	hits   int
	misses int
}

// cachedPath is one cached path and the inputs it was computed from.
type cachedPath struct {
	typ    string
	source model.Point
	target model.Point
	// sourceSide and targetSide are the sides the handles sit on: they
	// decide the shape of the path, not only where it starts and ends.
	sourceSide model.Position
	targetSide model.Position
	path       model.Path
}

// get returns the cached path for an edge, if it is still valid.
func (c *pathCache) get(id, typ string, source, target model.Point, sourceSide, targetSide model.Position) (model.Path, bool) {
	entry, ok := c.entries[id]
	if !ok {
		c.misses++
		return model.Path{}, false
	}
	if entry.typ != typ || entry.source != source || entry.target != target ||
		entry.sourceSide != sourceSide || entry.targetSide != targetSide {
		c.misses++
		return model.Path{}, false
	}
	c.hits++
	return entry.path, true
}

// put caches the path of an edge.
func (c *pathCache) put(id, typ string, source, target model.Point, sourceSide, targetSide model.Position, path model.Path) {
	if c.entries == nil {
		c.entries = map[string]cachedPath{}
	}
	c.entries[id] = cachedPath{
		typ:        typ,
		source:     source,
		target:     target,
		sourceSide: sourceSide,
		targetSide: targetSide,
		path:       path,
	}
}

// prune drops the entries of the edges that are no longer in the graph.
//
// The cache is keyed by the edge's id, so an edge that is removed would
// otherwise stay in it for ever.
func (c *pathCache) prune(live map[string]bool) {
	for id := range c.entries {
		if !live[id] {
			delete(c.entries, id)
		}
	}
}

// warnOnce reports an unregistered type, once per type.
//
// The warning hook is opt-in: a renderer with no hook says nothing.
func (r *Renderer) warnOnce(kind, name string) {
	if r.warn == nil {
		return
	}

	key := kind + ":" + name
	if r.warned[key] {
		return
	}
	r.warned[key] = true
	r.warn("bubbleflow: no %s renderer registered for %q; falling back to the default", kind, name)
}

// edgeHandlesExist reports whether an edge's handle is one its node has.
//
// A nil handle id addresses the node's default handle of that type, which
// always exists.
func edgeHandlesExist(node model.Node, handleID *string, handleType model.HandleType) bool {
	if handleID == nil {
		return true
	}
	_, ok := node.FindHandle(*handleID, handleType)
	return ok
}

// handlePoint returns the flow-space position of a node's handle.
func handlePoint(node model.Node, handleID *string, handleType model.HandleType) model.Point {
	handle, ok := node.FindHandle(derefString(handleID), handleType)
	if !ok {
		side := node.SourcePosition
		if handleType == model.HandleTarget {
			side = node.TargetPosition
		}
		handle = model.Handle{Type: handleType, Side: side, Offset: 0.5}
	}
	return node.HandlePosition(handle)
}

// handleSide returns the side a handle sits on.
func handleSide(node model.Node, handleID *string, handleType model.HandleType) model.Position {
	handle, ok := node.FindHandle(derefString(handleID), handleType)
	if !ok {
		side := node.SourcePosition
		if handleType == model.HandleTarget {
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

// sortStrings sorts a slice of strings in place.
func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}
