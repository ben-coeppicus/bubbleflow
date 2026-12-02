package model

import (
	"testing"
)

// node_test.go — the nodes, the edges, the handles and their sizes.

func TestNodeBoundsHonoursOrigin(t *testing.T) {
	n := Node{Position: Point{X: 100, Y: 100}, Width: 20, Height: 10}

	got := n.Bounds()
	want := Rect{X: 100, Y: 100, Width: 20, Height: 10}
	if got != want {
		t.Errorf("Bounds = %v, want %v", got, want)
	}

	n.Origin = Origin{X: 0.5, Y: 0.5}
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
	n := Node{Position: Point{X: 100, Y: 100}, Width: 20, Height: 10}

	// A handle sits on the node's border cell, at the centre of the side it
	// is on. A twenty-by-ten node spans columns 100 to 119 and rows 100 to
	// 109, so the centre of the left side falls between two rows.
	left := n.HandlePosition(Handle{Side: PositionLeft, Offset: 0.5})
	if left != (Point{X: 100, Y: 104.5}) {
		t.Errorf("left handle = %v, want {100 104.5}", left)
	}

	right := n.HandlePosition(Handle{Side: PositionRight, Offset: 0.5})
	if right != (Point{X: 119, Y: 104.5}) {
		t.Errorf("right handle = %v, want {119 104.5}", right)
	}

	top := n.HandlePosition(Handle{Side: PositionTop, Offset: 0.5})
	if top != (Point{X: 109.5, Y: 100}) {
		t.Errorf("top handle = %v, want {109.5 100}", top)
	}

	bottom := n.HandlePosition(Handle{Side: PositionBottom, Offset: 0.5})
	if bottom != (Point{X: 109.5, Y: 109}) {
		t.Errorf("bottom handle = %v, want {109.5 109}", bottom)
	}
}

func TestNodeHandlePositionOnAnOddHeightNode(t *testing.T) {
	// A three-row node has a middle row, and the handle must land on it
	// rather than on the border below it.
	n := Node{Position: Point{X: 100, Y: 100}, Width: 20, Height: 3}

	right := n.HandlePosition(Handle{Side: PositionRight, Offset: 0.5})
	if right != (Point{X: 119, Y: 101}) {
		t.Errorf("right handle = %v, want {119 101}", right)
	}
}

func TestNodeBuilders(t *testing.T) {
	n := NewNode("a", Point{X: 1, Y: 2}, "Label")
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

// TestTheNodeSizeIsDerivedFromItsContent checks REQ-MODEL-013.
func TestTheNodeSizeIsDerivedFromItsContent(t *testing.T) {
	cases := []struct {
		label string
		node  Node
		wantW float64
		wantH float64
	}{
		{
			label: "a twenty character label",
			node:  Node{Label: "Deploy to production"},
			wantW: 24,
			wantH: 3,
		},
		{
			label: "a short label takes the minimum",
			node:  Node{Label: "Deploy"},
			wantW: 20,
			wantH: 3,
		},
		{
			label: "a one character label takes the minimum",
			node:  Node{Label: "x"},
			wantW: 20,
			wantH: 3,
		},
		{
			label: "a title and two body lines",
			node:  Node{Label: "Title", Lines: []string{"one", "two"}},
			wantW: 20,
			wantH: 5,
		},
		{
			label: "a declared width overrides the content",
			node:  Node{Label: "Deploy", Width: 30},
			wantW: 30,
			wantH: 3,
		},
	}

	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			size := tc.node.EffectiveSize()
			if size.Width != tc.wantW || size.Height != tc.wantH {
				t.Errorf("the size is %v, want %v by %v", size, tc.wantW, tc.wantH)
			}
		})
	}
}

// TestTheOriginIsClamped checks REQ-MODEL-011.
func TestTheOriginIsClamped(t *testing.T) {
	n := Node{Width: 10, Height: 5, Origin: Origin{X: 2, Y: -1}}

	bounds := n.Bounds()
	// The origin clamps to 1, so the box starts one width to the left of the
	// anchor.
	if bounds.X != -10 {
		t.Errorf("the origin was not clamped: the box starts at %v", bounds.X)
	}
	// The origin clamps to 0, so the box starts at the anchor.
	if bounds.Y != 0 {
		t.Errorf("the origin was not clamped: the box starts at %v", bounds.Y)
	}
}

func TestTheBuiltInTypesAreRecognised(t *testing.T) {
	for _, nodeType := range []string{"", NodeTypeDefault, NodeTypeInput, NodeTypeOutput, GroupType} {
		if !IsBuiltInNodeType(nodeType) {
			t.Errorf("%q should be a built-in node type", nodeType)
		}
	}
	if IsBuiltInNodeType("service") {
		t.Error("service is not a built-in node type")
	}

	for _, edgeType := range []string{"", EdgeTypeDefault, EdgeTypeBezier, EdgeTypeStraight, EdgeTypeStep, EdgeTypeSmoothStep} {
		if !IsBuiltInEdgeType(edgeType) {
			t.Errorf("%q should be a built-in edge type", edgeType)
		}
	}
	if IsBuiltInEdgeType("custom") {
		t.Error("custom is not a built-in edge type")
	}
}

func TestTheBuildersSetTheFields(t *testing.T) {
	node := NewNode("a", Point{}, "A")
	node.WithHandle(NewHandle("in", HandleTarget, PositionLeft))
	if len(node.Handles) != 1 {
		t.Error("the handle was not added")
	}

	edge := NewEdge("e", "a", "b")
	edge.WithMarkerStart(Marker{Type: MarkerArrow})
	if edge.MarkerStart == nil {
		t.Error("the marker was not added")
	}
	edge.WithAnimated(true)
	if !edge.Animated {
		t.Error("the edge should be animated")
	}
	if edge.IsEdgeDeletable(true) != true {
		t.Error("the edge should be deletable")
	}
}

func TestTheNodeAnchorIsItsPosition(t *testing.T) {
	node := NewNode("a", Point{X: 10, Y: 20}, "A")
	if node.Anchor() != (Point{X: 10, Y: 20}) {
		t.Errorf("the anchor is %v", node.Anchor())
	}
}
