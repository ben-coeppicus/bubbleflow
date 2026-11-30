package core

import (
	"errors"
	"math"
	"testing"
)

func TestViewportProjectUnprojectAreInverses(t *testing.T) {
	v := Viewport{X: 13, Y: -7, Zoom: 2.5}

	for _, p := range []Point{{0, 0}, {10, 20}, {-3.5, 8.25}} {
		got := v.Unproject(v.Project(p))
		if math.Abs(got.X-p.X) > 1e-9 || math.Abs(got.Y-p.Y) > 1e-9 {
			t.Errorf("round trip of %v = %v", p, got)
		}
	}
}

func TestViewportProject(t *testing.T) {
	v := Viewport{X: 10, Y: 20, Zoom: 1}

	got := v.Project(Point{3, 4})
	if got != (Point{13, 24}) {
		t.Errorf("Project = %v, want {13 24}", got)
	}
}

func TestViewportUnprojectWithZeroZoom(t *testing.T) {
	v := Viewport{Zoom: 0}
	if got := v.Unproject(Point{5, 5}); got != (Point{}) {
		t.Errorf("Unproject = %v, want {0 0}", got)
	}
}

func TestRectContains(t *testing.T) {
	r := Rect{X: 10, Y: 20, Width: 30, Height: 40}

	if !r.Contains(Point{10, 20}) {
		t.Error("the origin should be inside")
	}
	if !r.Contains(Point{39.9, 59.9}) {
		t.Error("a point just inside should be inside")
	}
	if r.Contains(Point{40, 60}) {
		t.Error("the far corner should be outside")
	}
	if r.Contains(Point{9, 20}) {
		t.Error("a point to the left should be outside")
	}
}

func TestRectUnion(t *testing.T) {
	a := Rect{X: 0, Y: 0, Width: 10, Height: 10}
	b := Rect{X: 20, Y: 20, Width: 5, Height: 5}

	got := a.Union(b)
	want := Rect{X: 0, Y: 0, Width: 25, Height: 25}
	if got != want {
		t.Errorf("Union = %v, want %v", got, want)
	}
}

func TestRectUnionWithEmpty(t *testing.T) {
	a := Rect{X: 3, Y: 4, Width: 5, Height: 6}
	if got := (Rect{}).Union(a); got != a {
		t.Errorf("Union = %v, want %v", got, a)
	}
	if got := a.Union(Rect{}); got != a {
		t.Errorf("Union = %v, want %v", got, a)
	}
}

func TestRectIntersects(t *testing.T) {
	a := Rect{X: 0, Y: 0, Width: 10, Height: 10}
	if !a.Intersects(Rect{X: 5, Y: 5, Width: 10, Height: 10}) {
		t.Error("overlapping rectangles should intersect")
	}
	if a.Intersects(Rect{X: 20, Y: 20, Width: 5, Height: 5}) {
		t.Error("separate rectangles should not intersect")
	}
}

func TestExtentClamp(t *testing.T) {
	e := Extent{MinX: 0, MinY: 0, MaxX: 10, MaxY: 10}

	if got := e.Clamp(Point{-5, 5}); got != (Point{0, 5}) {
		t.Errorf("Clamp = %v, want {0 5}", got)
	}
	if got := e.Clamp(Point{50, 50}); got != (Point{10, 10}) {
		t.Errorf("Clamp = %v, want {10 10}", got)
	}
}

func TestExtentParentIgnoresBounds(t *testing.T) {
	e := Extent{Parent: true}
	if got := e.Clamp(Point{100, 100}); got != (Point{100, 100}) {
		t.Errorf("a parent extent should not clamp, got %v", got)
	}
}

func TestNodeBoundsHonoursOrigin(t *testing.T) {
	n := Node{Position: Point{100, 100}, Width: 20, Height: 10}

	got := n.Bounds()
	want := Rect{X: 100, Y: 100, Width: 20, Height: 10}
	if got != want {
		t.Errorf("Bounds = %v, want %v", got, want)
	}

	n.Origin = Origin{0.5, 0.5}
	got = n.Bounds()
	want = Rect{X: 90, Y: 95, Width: 20, Height: 10}
	if got != want {
		t.Errorf("Bounds = %v, want %v", got, want)
	}
}

func TestNodeEffectiveSizePrefersDeclared(t *testing.T) {
	n := Node{Width: 30, Height: 12}
	size := n.EffectiveSize()
	if size.Width != 30 || size.Height != 12 {
		t.Errorf("EffectiveSize = %v, want {30 12}", size)
	}
}

func TestNodeEffectiveSizeFallsBackToMeasured(t *testing.T) {
	n := Node{Measured: &Dimensions{Width: 15, Height: 6}}
	size := n.EffectiveSize()
	if size.Width != 15 || size.Height != 6 {
		t.Errorf("EffectiveSize = %v, want {15 6}", size)
	}
}

func TestNodeDefaultSizeIsDerivedFromContent(t *testing.T) {
	// "Deploy" is six characters: six plus two borders plus two of padding
	// is ten, but the twenty-cell minimum applies.
	n := Node{Label: "Deploy"}
	size := n.EffectiveSize()
	if size.Width != 20 || size.Height != 3 {
		t.Errorf("EffectiveSize = %v, want {20 3}", size)
	}

	// Twenty characters plus four is twenty-four, which clears the minimum.
	n = Node{Label: "Deploy to production"}
	size = n.EffectiveSize()
	if size.Width != 24 || size.Height != 3 {
		t.Errorf("EffectiveSize = %v, want {24 3}", size)
	}
}

func TestNodeDefaultSizeHasAMinimum(t *testing.T) {
	n := Node{Label: "x"}
	size := n.EffectiveSize()
	if size.Width != 20 || size.Height != 3 {
		t.Errorf("EffectiveSize = %v, want {20 3}", size)
	}
}

func TestNodeDefaultSizeCountsBodyLines(t *testing.T) {
	// A title and two body lines is three content lines, plus two borders.
	n := Node{Label: "Title", Lines: []string{"one", "two"}}
	size := n.EffectiveSize()
	if size.Height != 5 {
		t.Errorf("EffectiveSize height = %v, want 5", size.Height)
	}
}

func TestNodeEffectiveHandlesDerivesThem(t *testing.T) {
	n := NewNode("a", Point{}, "A")
	handles := n.EffectiveHandles()

	if len(handles) != 2 {
		t.Fatalf("expected 2 handles, got %d", len(handles))
	}
	if handles[0].Type != HandleSource || handles[0].Side != PositionRight {
		t.Errorf("source handle = %+v", handles[0])
	}
	if handles[1].Type != HandleTarget || handles[1].Side != PositionLeft {
		t.Errorf("target handle = %+v", handles[1])
	}
}

func TestNodeHandleModeSourceOnly(t *testing.T) {
	n := NewNode("a", Point{}, "A")
	n.HandleMode = HandleModeSource

	handles := n.EffectiveHandles()
	if len(handles) != 1 || handles[0].Type != HandleSource {
		t.Errorf("expected one source handle, got %+v", handles)
	}
}

func TestNodeHandleModeNone(t *testing.T) {
	n := NewNode("a", Point{}, "A")
	n.HandleMode = HandleModeNone

	if handles := n.EffectiveHandles(); len(handles) != 0 {
		t.Errorf("expected no handles, got %+v", handles)
	}
}

func TestNodeExplicitHandlesWin(t *testing.T) {
	n := NewNode("a", Point{}, "A")
	n.Handles = []Handle{NewHandle("in", HandleTarget, PositionLeft)}

	handles := n.EffectiveHandles()
	if len(handles) != 1 || handles[0].ID != "in" {
		t.Errorf("expected the explicit handle, got %+v", handles)
	}
}

func TestNodeFindHandle(t *testing.T) {
	n := NewNode("a", Point{}, "A")

	if _, ok := n.FindHandle("", HandleSource); !ok {
		t.Error("the default source handle should be found")
	}
	if _, ok := n.FindHandle("nope", HandleSource); ok {
		t.Error("an unknown handle should not be found")
	}
}

func TestNodeHandlePosition(t *testing.T) {
	n := Node{Position: Point{100, 100}, Width: 20, Height: 10}

	// A handle sits on the node's border cell, at the centre of the side it
	// is on. A twenty-by-ten node spans columns 100 to 119 and rows 100 to
	// 109, so the centre of the left side falls between two rows.
	left := n.HandlePosition(Handle{Side: PositionLeft, Offset: 0.5})
	if left != (Point{100, 104.5}) {
		t.Errorf("left handle = %v, want {100 104.5}", left)
	}

	right := n.HandlePosition(Handle{Side: PositionRight, Offset: 0.5})
	if right != (Point{119, 104.5}) {
		t.Errorf("right handle = %v, want {119 104.5}", right)
	}

	top := n.HandlePosition(Handle{Side: PositionTop, Offset: 0.5})
	if top != (Point{109.5, 100}) {
		t.Errorf("top handle = %v, want {109.5 100}", top)
	}

	bottom := n.HandlePosition(Handle{Side: PositionBottom, Offset: 0.5})
	if bottom != (Point{109.5, 109}) {
		t.Errorf("bottom handle = %v, want {109.5 109}", bottom)
	}
}

func TestNodeHandlePositionOnAnOddHeightNode(t *testing.T) {
	// A three-row node has a middle row, and the handle must land on it
	// rather than on the border below it.
	n := Node{Position: Point{100, 100}, Width: 20, Height: 3}

	right := n.HandlePosition(Handle{Side: PositionRight, Offset: 0.5})
	if right != (Point{119, 101}) {
		t.Errorf("right handle = %v, want {119 101}", right)
	}
}

func TestNodeBuilders(t *testing.T) {
	n := NewNode("a", Point{1, 2}, "Label")
	n.WithType("service").
		WithSize(30, 8).
		WithData("payload").
		WithLabel("New").
		WithLines("a", "b").
		WithParent("group").
		WithExtent(Extent{MinX: 0, MinY: 0, MaxX: 10, MaxY: 10})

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
	e := NewEdge("e", "a", "b")
	e.WithType("smoothstep").
		WithLabel("yes").
		WithHandles("out", "in").
		WithMarkerEnd(Marker{Type: MarkerArrowClosed})

	if e.Type != "smoothstep" || e.Label != "yes" {
		t.Errorf("unexpected edge: %+v", e)
	}
	if e.SourceHandleID == nil || *e.SourceHandleID != "out" {
		t.Errorf("unexpected edge: %+v", e)
	}
	if e.MarkerEnd == nil || e.MarkerEnd.Type != MarkerArrowClosed {
		t.Errorf("unexpected edge: %+v", e)
	}
}

func TestTriStateFlags(t *testing.T) {
	n := Node{}
	if !n.IsDraggable(true) {
		t.Error("nil should inherit the default")
	}
	if n.IsDraggable(false) {
		t.Error("nil should inherit the default")
	}

	n.Draggable = Bool(false)
	if n.IsDraggable(true) {
		t.Error("an explicit false should win")
	}
}

func TestSelection(t *testing.T) {
	s := Selection{Nodes: []string{"a", "b"}, Edges: []string{"e"}}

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
	nodes := []Node{
		{Position: Point{0, 0}, Width: 10, Height: 5},
		{Position: Point{100, 50}, Width: 20, Height: 10},
	}

	got := GetNodesBounds(nodes)
	want := Rect{X: 0, Y: 0, Width: 120, Height: 60}
	if got != want {
		t.Errorf("GetNodesBounds = %v, want %v", got, want)
	}
}

func TestGetViewportForBoundsCentresTheContent(t *testing.T) {
	bounds := Rect{X: 0, Y: 0, Width: 100, Height: 50}

	v := GetViewportForBounds(bounds, 100, 50, 0.2, 5, Padding{})

	if v.Zoom != 1 {
		t.Errorf("Zoom = %v, want 1", v.Zoom)
	}
	centre := v.Project(bounds.Center())
	if math.Abs(centre.X-50) > 1e-9 || math.Abs(centre.Y-25) > 1e-9 {
		t.Errorf("content centre projects to %v, want {50 25}", centre)
	}
}

func TestGetViewportForBoundsClampsZoom(t *testing.T) {
	bounds := Rect{X: 0, Y: 0, Width: 10000, Height: 10000}

	v := GetViewportForBounds(bounds, 100, 50, 0.2, 5, Padding{})
	if v.Zoom != 0.2 {
		t.Errorf("Zoom = %v, want the minimum 0.2", v.Zoom)
	}
}

func TestPaddingAbsolute(t *testing.T) {
	bounds := Rect{X: 0, Y: 0, Width: 100, Height: 50}

	got := Padding{Absolute: 5}.Apply(bounds)
	want := Rect{X: -5, Y: -5, Width: 110, Height: 60}
	if got != want {
		t.Errorf("Apply = %v, want %v", got, want)
	}
}

func TestPaddingRelative(t *testing.T) {
	bounds := Rect{X: 0, Y: 0, Width: 100, Height: 50}

	got := Padding{Fraction: 0.1}.Apply(bounds)
	want := Rect{X: -10, Y: -5, Width: 120, Height: 60}
	if got != want {
		t.Errorf("Apply = %v, want %v", got, want)
	}
}

func TestAddEdgeGeneratesAnID(t *testing.T) {
	edges, ok := AddEdge(Edge{Source: "a", Target: "b"}, nil)
	if !ok {
		t.Fatal("the edge should have been added")
	}
	if edges[0].ID == "" {
		t.Error("the edge should have an id")
	}
}

func TestAddEdgeRejectsDuplicates(t *testing.T) {
	edges, _ := AddEdge(Edge{ID: "e1", Source: "a", Target: "b"}, nil)

	edges, ok := AddEdge(Edge{ID: "e2", Source: "a", Target: "b"}, edges)
	if ok {
		t.Error("a duplicate edge should not be added")
	}
	if len(edges) != 1 {
		t.Errorf("expected 1 edge, got %d", len(edges))
	}
}

func TestAddEdgeRejectsEmptyEndpoints(t *testing.T) {
	edges, ok := AddEdge(Edge{Source: "a"}, nil)
	if ok {
		t.Error("an edge with no target should not be added")
	}
	if len(edges) != 0 {
		t.Errorf("expected no edges, got %d", len(edges))
	}
}

func TestGraphQueries(t *testing.T) {
	edges := []Edge{
		{ID: "1", Source: "a", Target: "b"},
		{ID: "2", Source: "b", Target: "c"},
		{ID: "3", Source: "c", Target: "a"},
	}

	if got := len(GetIncomers("b", edges)); got != 1 {
		t.Errorf("incomers = %d, want 1", got)
	}
	if got := len(GetOutgoers("b", edges)); got != 1 {
		t.Errorf("outgoers = %d, want 1", got)
	}
	if got := len(GetConnectedEdges("b", edges)); got != 2 {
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
	k := DefaultKeyMap()

	if len(k.Delete) != 2 {
		t.Errorf("delete bindings = %v", k.Delete)
	}
	if k.MoveStep != 1 || k.MoveStepLarge != 5 {
		t.Errorf("move steps = %v %v", k.MoveStep, k.MoveStepLarge)
	}
}

func TestErrorSentinels(t *testing.T) {
	if !errors.Is(ErrNotFound, ErrNotFound) {
		t.Error("sentinels should match themselves")
	}
	if errors.Is(ErrNotFound, ErrDuplicateID) {
		t.Error("different sentinels should not match")
	}
}

func TestEnumStrings(t *testing.T) {
	cases := map[string]string{
		PositionTop.String():    "top",
		PositionRight.String():  "right",
		PositionBottom.String(): "bottom",
		PositionLeft.String():   "left",
		HandleSource.String():   "source",
		HandleTarget.String():   "target",
		MarkerArrow.String():    "arrow",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
