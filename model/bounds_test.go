package model

import (
	"math"
	"testing"
)

// bounds_test.go — the bounds of a set of nodes, and the viewport that frames it.

func TestGetNodesBounds(t *testing.T) {
	nodes := []Node{
		{Position: Point{X: 0, Y: 0}, Width: 10, Height: 5},
		{Position: Point{X: 100, Y: 50}, Width: 20, Height: 10},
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
