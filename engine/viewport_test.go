package engine

import (
	"testing"
	"time"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// viewport_test.go — the viewport: the zoom, the pan, the fit and the centre.

func TestStoreViewportIsClamped(t *testing.T) {
	store := newTestStore(t)

	store.SetViewport(model.Viewport{Zoom: 100})
	if got := store.GetZoom(); got != 5 {
		t.Errorf("zoom = %v, want the maximum 5", got)
	}

	store.SetViewport(model.Viewport{Zoom: 0.001})
	if got := store.GetZoom(); got != 0.2 {
		t.Errorf("zoom = %v, want the minimum 0.2", got)
	}
}

func TestStoreSetViewportToTheSameValueEmitsNothing(t *testing.T) {
	store := newTestStore(t)

	var sets int
	store.OnChange(func(model.ChangeSet) { sets++ })

	store.SetViewport(store.Viewport())
	if sets != 0 {
		t.Errorf("expected no change set, got %d", sets)
	}
}

func TestStoreZoomInMultipliesTheZoom(t *testing.T) {
	store := newTestStore(t)

	store.ZoomIn(ZoomOptions{})
	if got := store.GetZoom(); got < 1.19 || got > 1.21 {
		t.Errorf("zoom = %v, want about 1.2", got)
	}

	store.ZoomOut(ZoomOptions{})
	if got := store.GetZoom(); got < 0.99 || got > 1.01 {
		t.Errorf("zoom = %v, want about 1", got)
	}
}

func TestStoreZoomKeepsTheAnchorFixed(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(100, 50)

	before := store.Viewport()
	anchor := before.Project(model.Point{X: 50, Y: 25})
	flowAtAnchor := before.Unproject(anchor)

	store.ZoomIn(ZoomOptions{})

	after := store.Viewport()
	if after.Unproject(anchor) != flowAtAnchor {
		t.Errorf("the anchor moved: %v -> %v", flowAtAnchor, after.Unproject(anchor))
	}
}

func TestStorePanBy(t *testing.T) {
	store := newTestStore(t)

	store.PanBy(10, -5)
	v := store.Viewport()
	if v.X != 10 || v.Y != -5 {
		t.Errorf("viewport = %v, want {10 -5}", v)
	}
}

func TestStoreFitView(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(100, 50)

	_ = store.AddNode(model.NewNode("a", model.Point{X: 0, Y: 0}, "A"))
	_ = store.AddNode(model.NewNode("b", model.Point{X: 200, Y: 100}, "B"))

	if err := store.FitView(FitViewOptions{}); err != nil {
		t.Fatalf("FitView: %v", err)
	}

	v := store.Viewport()
	if v.Zoom <= 0 {
		t.Fatalf("unexpected zoom %v", v.Zoom)
	}

	// Both nodes should now be on the canvas.
	for _, id := range []string{"a", "b"} {
		n, _ := store.Node(id)
		projected := v.Project(n.Position)
		if projected.X < 0 || projected.X > 100 || projected.Y < 0 || projected.Y > 50 {
			t.Errorf("node %s projects to %v, outside the canvas", id, projected)
		}
	}
}

func TestStoreFitViewWithNoCanvasFails(t *testing.T) {
	store := newTestStore(t)
	if err := store.FitView(FitViewOptions{}); err == nil {
		t.Error("fitting without a canvas size should fail")
	}
}

func TestStoreFitViewWithAnEmptySubsetDoesNothing(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(100, 50)
	_ = store.AddNode(model.NewNode("a", model.Point{X: 0, Y: 0}, "A"))

	before := store.Viewport()
	if err := store.FitView(FitViewOptions{Nodes: []string{}}); err != nil {
		t.Fatalf("FitView: %v", err)
	}
	if store.Viewport() != before {
		t.Error("the viewport should not have moved")
	}
}

func TestStoreSetCenter(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(100, 50)

	if err := store.SetCenter(100, 100, SetCenterOptions{Zoom: 2}); err != nil {
		t.Fatalf("SetCenter: %v", err)
	}

	projected := store.Viewport().Project(model.Point{X: 100, Y: 100})
	if projected.X != 50 || projected.Y != 25 {
		t.Errorf("the centre projects to %v, want {50 25}", projected)
	}
}

// TestTheFitBoundsIncludeTheEdgeEndpoints checks REQ-VIEW-021.
func TestTheFitBoundsIncludeTheEdgeEndpoints(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	// A node whose handle reaches well beyond its box.
	a := model.NewNode("a", model.Point{X: 0, Y: 0}, "A")
	a.WithSize(10, 3)
	a.SourcePosition = model.PositionRight
	b := model.NewNode("b", model.Point{X: 60, Y: 0}, "B")
	b.WithSize(10, 3)
	b.TargetPosition = model.PositionLeft
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}

	if err := store.FitView(FitViewOptions{}); err != nil {
		t.Fatal(err)
	}

	// The whole graph must be inside the canvas.
	viewport := store.Viewport()
	right := viewport.Project(model.Point{X: 70, Y: 3})
	if right.X > 80 {
		t.Errorf("the graph does not fit: the right edge is at %.0f", right.X)
	}
}

// TestTheFitPaddingIsClampedAndDefaults checks REQ-VIEW-022.
func TestTheFitPaddingIsClampedAndDefaults(t *testing.T) {
	padding := model.Padding{Fraction: 2}
	bounds := model.Rect{X: 0, Y: 0, Width: 10, Height: 10}
	grown := padding.Apply(bounds)
	if grown.Width != 30 {
		t.Errorf("a fraction of 2 gave a width of %v, want 30 (the fraction clamped to 1)", grown.Width)
	}

	// The zero padding means the default.
	if DefaultFitPadding.Fraction != 0.05 {
		t.Errorf("the default padding is %v, want 5%%", DefaultFitPadding)
	}
}

// TestTheTranslateExtentIntersects checks REQ-VIEW-031.
func TestTheTranslateExtentIntersects(t *testing.T) {
	opts := DefaultOptions()
	opts.Viewport.TranslateExtent = &model.Extent{MinX: 0, MinY: 0, MaxX: 100, MaxY: 100}

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 20)

	// Pan far to the right.
	store.PanBy(10000, 0)

	viewport := store.Viewport()
	left := -viewport.X / viewport.Zoom
	if left > 100 {
		t.Errorf("the viewport's left edge is at %.0f, want at most 100", left)
	}
	// The visible rect must still intersect the extent.
	right := left + 40/viewport.Zoom
	if right < 0 {
		t.Errorf("the viewport does not intersect the extent: left %.0f right %.0f", left, right)
	}
}

// TestAViewportChangeIsPublished checks REQ-STORE-030 and REQ-VIEW-004.
func TestAViewportChangeIsPublished(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	published := make(chan model.Viewport, 4)
	store.OnChange(func(changes model.ChangeSet) {
		published <- changes.Viewport
	})

	store.SetViewport(model.Viewport{X: 10, Y: 20, Zoom: 2})

	select {
	case v := <-published:
		if v.X != 10 || v.Y != 20 || v.Zoom != 2 {
			t.Errorf("the published viewport is %v", v)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("a viewport-only change published nothing")
	}
}
