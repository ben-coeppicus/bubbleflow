package model

import (
	"math"
	"testing"
)

// geometry_test.go — the points, the rectangles, the extents and the viewport transform.
//
// The geometry is unit-tested here: the points, the rectangles and the
// transform are the library's arithmetic, and they are checked without a
// store and without a terminal (REQ-QUAL-020).

func TestViewportProjectUnprojectAreInverses(t *testing.T) {
	v := Viewport{X: 13, Y: -7, Zoom: 2.5}

	for _, p := range []Point{{X: 0, Y: 0}, {X: 10, Y: 20}, {X: -3.5, Y: 8.25}} {
		got := v.Unproject(v.Project(p))
		if math.Abs(got.X-p.X) > 1e-9 || math.Abs(got.Y-p.Y) > 1e-9 {
			t.Errorf("round trip of %v = %v", p, got)
		}
	}
}

func TestViewportProject(t *testing.T) {
	v := Viewport{X: 10, Y: 20, Zoom: 1}

	got := v.Project(Point{X: 3, Y: 4})
	if got != (Point{X: 13, Y: 24}) {
		t.Errorf("Project = %v, want {13 24}", got)
	}
}

func TestViewportUnprojectWithZeroZoom(t *testing.T) {
	v := Viewport{Zoom: 0}
	if got := v.Unproject(Point{X: 5, Y: 5}); got != (Point{}) {
		t.Errorf("Unproject = %v, want {0 0}", got)
	}
}

func TestRectContains(t *testing.T) {
	r := Rect{X: 10, Y: 20, Width: 30, Height: 40}

	if !r.Contains(Point{X: 10, Y: 20}) {
		t.Error("the origin should be inside")
	}
	if !r.Contains(Point{X: 39.9, Y: 59.9}) {
		t.Error("a point just inside should be inside")
	}
	if r.Contains(Point{X: 40, Y: 60}) {
		t.Error("the far corner should be outside")
	}
	if r.Contains(Point{X: 9, Y: 20}) {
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

	if got := e.Clamp(Point{X: -5, Y: 5}); got != (Point{X: 0, Y: 5}) {
		t.Errorf("Clamp = %v, want {0 5}", got)
	}
	if got := e.Clamp(Point{X: 50, Y: 50}); got != (Point{X: 10, Y: 10}) {
		t.Errorf("Clamp = %v, want {10 10}", got)
	}
}

func TestExtentParentIgnoresBounds(t *testing.T) {
	e := Extent{Parent: true}
	if got := e.Clamp(Point{X: 100, Y: 100}); got != (Point{X: 100, Y: 100}) {
		t.Errorf("a parent extent should not clamp, got %v", got)
	}
}

// TestTheGeometryHelpers checks the rectangle helpers.
func TestTheGeometryHelpers(t *testing.T) {
	r := Rect{X: 10, Y: 20, Width: 30, Height: 40}

	grown := r.Grow(2)
	if grown != (Rect{X: 8, Y: 18, Width: 34, Height: 44}) {
		t.Errorf("the grown rectangle is %v", grown)
	}

	inset := r.Inset(5)
	if inset != (Rect{X: 15, Y: 25, Width: 20, Height: 30}) {
		t.Errorf("the inset rectangle is %v", inset)
	}

	if r.Center() != (Point{X: 25, Y: 40}) {
		t.Errorf("the centre is %v", r.Center())
	}

	if (Rect{}).Union(Rect{X: 1, Y: 1, Width: 2, Height: 2}) != (Rect{X: 1, Y: 1, Width: 2, Height: 2}) {
		t.Error("the union of an empty rectangle and a box is the box")
	}
}

// TestTheViewportHelpers checks the viewport's own helpers.
func TestTheViewportHelpers(t *testing.T) {
	v := Viewport{X: 10, Y: 20, Zoom: 2}

	if v.WithZoom(3).Zoom != 3 {
		t.Error("the zoom was not set")
	}
	if v.WithTranslation(1, 2).X != 1 || v.WithTranslation(1, 2).Y != 2 {
		t.Error("the translation was not set")
	}
	if !v.Equal(Viewport{X: 10, Y: 20, Zoom: 2}) {
		t.Error("the viewports are equal")
	}
	if v.Equal(Viewport{X: 10, Y: 20, Zoom: 3}) {
		t.Error("the viewports are not equal")
	}
}

// TestTheExtentHelpers checks the extent.
func TestTheExtentHelpers(t *testing.T) {
	e := Extent{MinX: 0, MinY: 0, MaxX: 10, MaxY: 10}

	if !e.Contains(Point{X: 5, Y: 5}) {
		t.Error("the point is inside the extent")
	}
	if e.Contains(Point{X: 50, Y: 5}) {
		t.Error("the point is outside the extent")
	}

	unbounded := Unbounded()
	if !unbounded.Contains(Point{X: 1e9, Y: 1e9}) {
		t.Error("an unbounded extent contains everything")
	}
}
