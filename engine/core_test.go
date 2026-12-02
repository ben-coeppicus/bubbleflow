package engine

import (
	"errors"
	"math"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

func TestViewportProjectUnprojectAreInverses(t *testing.T) {
	v := model.Viewport{X: 13, Y: -7, Zoom: 2.5}

	for _, p := range []model.Point{{X: 0, Y: 0}, {X: 10, Y: 20}, {X: -3.5, Y: 8.25}} {
		got := v.Unproject(v.Project(p))
		if math.Abs(got.X-p.X) > 1e-9 || math.Abs(got.Y-p.Y) > 1e-9 {
			t.Errorf("round trip of %v = %v", p, got)
		}
	}
}

func TestViewportProject(t *testing.T) {
	v := model.Viewport{X: 10, Y: 20, Zoom: 1}

	got := v.Project(model.Point{X: 3, Y: 4})
	if got != (model.Point{X: 13, Y: 24}) {
		t.Errorf("Project = %v, want {13 24}", got)
	}
}

func TestViewportUnprojectWithZeroZoom(t *testing.T) {
	v := model.Viewport{Zoom: 0}
	if got := v.Unproject(model.Point{X: 5, Y: 5}); got != (model.Point{}) {
		t.Errorf("Unproject = %v, want {0 0}", got)
	}
}

func TestRectContains(t *testing.T) {
	r := model.Rect{X: 10, Y: 20, Width: 30, Height: 40}

	if !r.Contains(model.Point{X: 10, Y: 20}) {
		t.Error("the origin should be inside")
	}
	if !r.Contains(model.Point{X: 39.9, Y: 59.9}) {
		t.Error("a point just inside should be inside")
	}
	if r.Contains(model.Point{X: 40, Y: 60}) {
		t.Error("the far corner should be outside")
	}
	if r.Contains(model.Point{X: 9, Y: 20}) {
		t.Error("a point to the left should be outside")
	}
}

func TestRectUnion(t *testing.T) {
	a := model.Rect{X: 0, Y: 0, Width: 10, Height: 10}
	b := model.Rect{X: 20, Y: 20, Width: 5, Height: 5}

	got := a.Union(b)
	want := model.Rect{X: 0, Y: 0, Width: 25, Height: 25}
	if got != want {
		t.Errorf("Union = %v, want %v", got, want)
	}
}

func TestRectUnionWithEmpty(t *testing.T) {
	a := model.Rect{X: 3, Y: 4, Width: 5, Height: 6}
	if got := (model.Rect{}).Union(a); got != a {
		t.Errorf("Union = %v, want %v", got, a)
	}
	if got := a.Union(model.Rect{}); got != a {
		t.Errorf("Union = %v, want %v", got, a)
	}
}

func TestRectIntersects(t *testing.T) {
	a := model.Rect{X: 0, Y: 0, Width: 10, Height: 10}
	if !a.Intersects(model.Rect{X: 5, Y: 5, Width: 10, Height: 10}) {
		t.Error("overlapping rectangles should intersect")
	}
	if a.Intersects(model.Rect{X: 20, Y: 20, Width: 5, Height: 5}) {
		t.Error("separate rectangles should not intersect")
	}
}

func TestExtentClamp(t *testing.T) {
	e := model.Extent{MinX: 0, MinY: 0, MaxX: 10, MaxY: 10}

	if got := e.Clamp(model.Point{X: -5, Y: 5}); got != (model.Point{X: 0, Y: 5}) {
		t.Errorf("Clamp = %v, want {0 5}", got)
	}
	if got := e.Clamp(model.Point{X: 50, Y: 50}); got != (model.Point{X: 10, Y: 10}) {
		t.Errorf("Clamp = %v, want {10 10}", got)
	}
}

func TestExtentParentIgnoresBounds(t *testing.T) {
	e := model.Extent{Parent: true}
	if got := e.Clamp(model.Point{X: 100, Y: 100}); got != (model.Point{X: 100, Y: 100}) {
		t.Errorf("a parent extent should not clamp, got %v", got)
	}
}

func TestNodeBoundsHonoursOrigin(t *testing.T) {
	n := model.Node{Position: model.Point{X: 100, Y: 100}, Width: 20, Height: 10}

	got := n.Bounds()
	want := model.Rect{X: 100, Y: 100, Width: 20, Height: 10}
	if got != want {
		t.Errorf("Bounds = %v, want %v", got, want)
	}

	n.Origin = model.Origin{X: 0.5, Y: 0.5}
	got = n.Bounds()
	want = model.Rect{X: 90, Y: 95, Width: 20, Height: 10}
	if got != want {
		t.Errorf("Bounds = %v, want %v", got, want)
	}
}

func TestNodeEffectiveSizePrefersDeclared(t *testing.T) {
	n := model.Node{Width: 30, Height: 12}
	size := n.EffectiveSize()
	if size.Width != 30 || size.Height != 12 {
		t.Errorf("EffectiveSize = %v, want {30 12}", size)
	}
}

func TestNodeEffectiveSizeFallsBackToMeasured(t *testing.T) {
	n := model.Node{Measured: &model.Dimensions{Width: 15, Height: 6}}
	size := n.EffectiveSize()
	if size.Width != 15 || size.Height != 6 {
		t.Errorf("EffectiveSize = %v, want {15 6}", size)
	}
}

func TestNodeDefaultSizeIsDerivedFromContent(t *testing.T) {
	// "Deploy" is six characters: six plus two borders plus two of padding
	// is ten, but the twenty-cell minimum applies.
	n := model.Node{Label: "Deploy"}
	size := n.EffectiveSize()
	if size.Width != 20 || size.Height != 3 {
		t.Errorf("EffectiveSize = %v, want {20 3}", size)
	}

	// Twenty characters plus four is twenty-four, which clears the minimum.
	n = model.Node{Label: "Deploy to production"}
	size = n.EffectiveSize()
	if size.Width != 24 || size.Height != 3 {
		t.Errorf("EffectiveSize = %v, want {24 3}", size)
	}
}

func TestNodeDefaultSizeHasAMinimum(t *testing.T) {
	n := model.Node{Label: "x"}
	size := n.EffectiveSize()
	if size.Width != 20 || size.Height != 3 {
		t.Errorf("EffectiveSize = %v, want {20 3}", size)
	}
}

func TestNodeDefaultSizeCountsBodyLines(t *testing.T) {
	// A title and two body lines is three content lines, plus two borders.
	n := model.Node{Label: "Title", Lines: []string{"one", "two"}}
	size := n.EffectiveSize()
	if size.Height != 5 {
		t.Errorf("EffectiveSize height = %v, want 5", size.Height)
	}
}

func TestNodeEffectiveHandlesDerivesThem(t *testing.T) {
	n := model.NewNode("a", model.Point{}, "A")
	handles := n.EffectiveHandles()

	if len(handles) != 2 {
		t.Fatalf("expected 2 handles, got %d", len(handles))
	}
	if handles[0].Type != model.HandleSource || handles[0].Side != model.PositionRight {
		t.Errorf("source handle = %+v", handles[0])
	}
	if handles[1].Type != model.HandleTarget || handles[1].Side != model.PositionLeft {
		t.Errorf("target handle = %+v", handles[1])
	}
}

func TestNodeHandleModeSourceOnly(t *testing.T) {
	n := model.NewNode("a", model.Point{}, "A")
	n.HandleMode = model.HandleModeSource

	handles := n.EffectiveHandles()
	if len(handles) != 1 || handles[0].Type != model.HandleSource {
		t.Errorf("expected one source handle, got %+v", handles)
	}
}

func TestNodeHandleModeNone(t *testing.T) {
	n := model.NewNode("a", model.Point{}, "A")
	n.HandleMode = model.HandleModeNone

	if handles := n.EffectiveHandles(); len(handles) != 0 {
		t.Errorf("expected no handles, got %+v", handles)
	}
}

func TestNodeExplicitHandlesWin(t *testing.T) {
	n := model.NewNode("a", model.Point{}, "A")
	n.Handles = []model.Handle{model.NewHandle("in", model.HandleTarget, model.PositionLeft)}

	handles := n.EffectiveHandles()
	if len(handles) != 1 || handles[0].ID != "in" {
		t.Errorf("expected the explicit handle, got %+v", handles)
	}
}

func TestNodeFindHandle(t *testing.T) {
	n := model.NewNode("a", model.Point{}, "A")

	if _, ok := n.FindHandle("", model.HandleSource); !ok {
		t.Error("the default source handle should be found")
	}
	if _, ok := n.FindHandle("nope", model.HandleSource); ok {
		t.Error("an unknown handle should not be found")
	}
}

func TestNodeHandlePosition(t *testing.T) {
	n := model.Node{Position: model.Point{X: 100, Y: 100}, Width: 20, Height: 10}

	// A handle sits on the node's border cell, at the centre of the side it
	// is on. A twenty-by-ten node spans columns 100 to 119 and rows 100 to
	// 109, so the centre of the left side falls between two rows.
	left := n.HandlePosition(model.Handle{Side: model.PositionLeft, Offset: 0.5})
	if left != (model.Point{X: 100, Y: 104.5}) {
		t.Errorf("left handle = %v, want {100 104.5}", left)
	}

	right := n.HandlePosition(model.Handle{Side: model.PositionRight, Offset: 0.5})
	if right != (model.Point{X: 119, Y: 104.5}) {
		t.Errorf("right handle = %v, want {119 104.5}", right)
	}

	top := n.HandlePosition(model.Handle{Side: model.PositionTop, Offset: 0.5})
	if top != (model.Point{X: 109.5, Y: 100}) {
		t.Errorf("top handle = %v, want {109.5 100}", top)
	}

	bottom := n.HandlePosition(model.Handle{Side: model.PositionBottom, Offset: 0.5})
	if bottom != (model.Point{X: 109.5, Y: 109}) {
		t.Errorf("bottom handle = %v, want {109.5 109}", bottom)
	}
}

func TestNodeHandlePositionOnAnOddHeightNode(t *testing.T) {
	// A three-row node has a middle row, and the handle must land on it
	// rather than on the border below it.
	n := model.Node{Position: model.Point{X: 100, Y: 100}, Width: 20, Height: 3}

	right := n.HandlePosition(model.Handle{Side: model.PositionRight, Offset: 0.5})
	if right != (model.Point{X: 119, Y: 101}) {
		t.Errorf("right handle = %v, want {119 101}", right)
	}
}

func TestNodeBuilders(t *testing.T) {
	n := model.NewNode("a", model.Point{X: 1, Y: 2}, "Label")
	n.WithType("service").
		WithSize(30, 8).
		WithData("payload").
		WithLabel("New").
		WithLines("a", "b").
		WithParent("group").
		WithExtent(model.Extent{MinX: 0, MinY: 0, MaxX: 10, MaxY: 10})

	if n.Type != "service" || n.Width != 30 || n.Height != 8 {
		t.Errorf("unexpected node: %+v", n)
	}
	if n.Data != "payload" || n.Label != "New" || len(n.Lines) != 2 {
		t.Errorf("unexpected node: %+v", n)
	}
	if n.ParentID != "group" || n.Extent == nil {
		t.Errorf("unexpected node: %+v", n)
	}
}

func TestEdgeBuilders(t *testing.T) {
	e := model.NewEdge("e", "a", "b")
	e.WithType("smoothstep").
		WithLabel("yes").
		WithHandles("out", "in").
		WithMarkerEnd(model.Marker{Type: model.MarkerArrowClosed})

	if e.Type != "smoothstep" || e.Label != "yes" {
		t.Errorf("unexpected edge: %+v", e)
	}
	if e.SourceHandleID == nil || *e.SourceHandleID != "out" {
		t.Errorf("unexpected edge: %+v", e)
	}
	if e.MarkerEnd == nil || e.MarkerEnd.Type != model.MarkerArrowClosed {
		t.Errorf("unexpected edge: %+v", e)
	}
}

func TestTriStateFlags(t *testing.T) {
	n := model.Node{}
	if !n.IsDraggable(true) {
		t.Error("nil should inherit the default")
	}
	if n.IsDraggable(false) {
		t.Error("nil should inherit the default")
	}

	n.Draggable = model.Bool(false)
	if n.IsDraggable(true) {
		t.Error("an explicit false should win")
	}
}

func TestSelection(t *testing.T) {
	s := model.Selection{Nodes: []string{"a", "b"}, Edges: []string{"e"}}

	if !s.HasNode("a") || s.HasNode("z") {
		t.Error("unexpected node membership")
	}
	if !s.HasEdge("e") || s.HasEdge("z") {
		t.Error("unexpected edge membership")
	}
	if s.Empty() {
		t.Error("a selection with elements is not empty")
	}
	if s.Len() != 3 {
		t.Errorf("Len = %d, want 3", s.Len())
	}
}

func TestGetNodesBounds(t *testing.T) {
	nodes := []model.Node{
		{Position: model.Point{X: 0, Y: 0}, Width: 10, Height: 5},
		{Position: model.Point{X: 100, Y: 50}, Width: 20, Height: 10},
	}

	got := model.GetNodesBounds(nodes)
	want := model.Rect{X: 0, Y: 0, Width: 120, Height: 60}
	if got != want {
		t.Errorf("GetNodesBounds = %v, want %v", got, want)
	}
}

func TestGetViewportForBoundsCentresTheContent(t *testing.T) {
	bounds := model.Rect{X: 0, Y: 0, Width: 100, Height: 50}

	v := model.GetViewportForBounds(bounds, 100, 50, 0.2, 5, model.Padding{})

	if v.Zoom != 1 {
		t.Errorf("Zoom = %v, want 1", v.Zoom)
	}
	centre := v.Project(bounds.Center())
	if math.Abs(centre.X-50) > 1e-9 || math.Abs(centre.Y-25) > 1e-9 {
		t.Errorf("content centre projects to %v, want {50 25}", centre)
	}
}

func TestGetViewportForBoundsClampsZoom(t *testing.T) {
	bounds := model.Rect{X: 0, Y: 0, Width: 10000, Height: 10000}

	v := model.GetViewportForBounds(bounds, 100, 50, 0.2, 5, model.Padding{})
	if v.Zoom != 0.2 {
		t.Errorf("Zoom = %v, want the minimum 0.2", v.Zoom)
	}
}

func TestPaddingAbsolute(t *testing.T) {
	bounds := model.Rect{X: 0, Y: 0, Width: 100, Height: 50}

	got := model.Padding{Absolute: 5}.Apply(bounds)
	want := model.Rect{X: -5, Y: -5, Width: 110, Height: 60}
	if got != want {
		t.Errorf("Apply = %v, want %v", got, want)
	}
}

func TestPaddingRelative(t *testing.T) {
	bounds := model.Rect{X: 0, Y: 0, Width: 100, Height: 50}

	got := model.Padding{Fraction: 0.1}.Apply(bounds)
	want := model.Rect{X: -10, Y: -5, Width: 120, Height: 60}
	if got != want {
		t.Errorf("Apply = %v, want %v", got, want)
	}
}

func TestAddEdgeGeneratesAnID(t *testing.T) {
	edges, ok := model.AddEdge(model.Edge{Source: "a", Target: "b"}, nil)
	if !ok {
		t.Fatal("the edge should have been added")
	}
	if edges[0].ID == "" {
		t.Error("the edge should have an id")
	}
}

func TestAddEdgeRejectsDuplicates(t *testing.T) {
	edges, _ := model.AddEdge(model.Edge{ID: "e1", Source: "a", Target: "b"}, nil)

	edges, ok := model.AddEdge(model.Edge{ID: "e2", Source: "a", Target: "b"}, edges)
	if ok {
		t.Error("a duplicate edge should not be added")
	}
	if len(edges) != 1 {
		t.Errorf("expected 1 edge, got %d", len(edges))
	}
}

func TestAddEdgeRejectsEmptyEndpoints(t *testing.T) {
	edges, ok := model.AddEdge(model.Edge{Source: "a"}, nil)
	if ok {
		t.Error("an edge with no target should not be added")
	}
	if len(edges) != 0 {
		t.Errorf("expected no edges, got %d", len(edges))
	}
}

func TestGraphQueries(t *testing.T) {
	edges := []model.Edge{
		{ID: "1", Source: "a", Target: "b"},
		{ID: "2", Source: "b", Target: "c"},
		{ID: "3", Source: "c", Target: "a"},
	}

	if got := len(model.GetIncomers("b", edges)); got != 1 {
		t.Errorf("incomers = %d, want 1", got)
	}
	if got := len(model.GetOutgoers("b", edges)); got != 1 {
		t.Errorf("outgoers = %d, want 1", got)
	}
	if got := len(model.GetConnectedEdges("b", edges)); got != 2 {
		t.Errorf("connected = %d, want 2", got)
	}
}

func TestDefaultOptions(t *testing.T) {
	o := DefaultOptions()

	if o.Viewport.MinZoom != 0.2 || o.Viewport.MaxZoom != 5 {
		t.Errorf("zoom limits = %v..%v", o.Viewport.MinZoom, o.Viewport.MaxZoom)
	}
	if o.Viewport.ZoomStep != 1.2 || o.Viewport.WheelZoomStep != 1.1 {
		t.Errorf("zoom steps = %v %v", o.Viewport.ZoomStep, o.Viewport.WheelZoomStep)
	}
	if o.Viewport.TextZoomThreshold != 0.6 {
		t.Errorf("text threshold = %v", o.Viewport.TextZoomThreshold)
	}
	if o.Interaction.ConnectionRadius != 1 {
		t.Errorf("connection radius = %v", o.Interaction.ConnectionRadius)
	}
	if o.Interaction.AutoPanMargin != 2 || o.Interaction.AutoPanSpeed != 20 {
		t.Errorf("auto-pan = %v %v", o.Interaction.AutoPanMargin, o.Interaction.AutoPanSpeed)
	}
	if o.Nodes.DefaultWidth != 20 || o.Nodes.DefaultHeight != 3 {
		t.Errorf("default node = %vx%v", o.Nodes.DefaultWidth, o.Nodes.DefaultHeight)
	}
	if !o.Rendering.OnlyRenderVisibleElements {
		t.Error("culling should be on by default")
	}
	if o.Rendering.GlyphSet != GlyphSetUnicode {
		t.Errorf("glyph set = %v", o.Rendering.GlyphSet)
	}
}

func TestDefaultKeyMap(t *testing.T) {
	k := model.DefaultKeyMap()

	if len(k.Delete) != 2 {
		t.Errorf("delete bindings = %v", k.Delete)
	}
	if k.MoveStep != 1 || k.MoveStepLarge != 5 {
		t.Errorf("move steps = %v %v", k.MoveStep, k.MoveStepLarge)
	}
}

func TestErrorSentinels(t *testing.T) {
	if !errors.Is(model.ErrNotFound, model.ErrNotFound) {
		t.Error("sentinels should match themselves")
	}
	if errors.Is(model.ErrNotFound, model.ErrDuplicateID) {
		t.Error("different sentinels should not match")
	}
}

func TestEnumStrings(t *testing.T) {
	cases := map[string]string{
		model.PositionTop.String():    "top",
		model.PositionRight.String():  "right",
		model.PositionBottom.String(): "bottom",
		model.PositionLeft.String():   "left",
		model.HandleSource.String():   "source",
		model.HandleTarget.String():   "target",
		model.MarkerArrow.String():    "arrow",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
