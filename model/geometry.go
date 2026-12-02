// Package core contains the bubbleflow engine: the graph model, the store that
// owns it, the geometry that positions it, and the interaction state machine
// that manipulates it.
//
// The package has no dependency on Bubble Tea or on any terminal. It can be
// driven headlessly, which is what makes the engine testable and reusable from
// other TUI stacks.
//
// # Coordinates
//
// Every coordinate in bubbleflow is expressed in *cells* — one cell is one
// character column — never in pixels. See [Point], [Rect] and [Viewport].
package model

import "math"

// Point is a position in flow space or screen space.
type Point struct {
	X, Y float64
}

// Add returns the point translated by (dx, dy).
func (p Point) Add(dx, dy float64) Point {
	return Point{X: p.X + dx, Y: p.Y + dy}
}

// Sub returns the point translated by (-dx, -dy).
func (p Point) Sub(dx, dy float64) Point {
	return Point{X: p.X - dx, Y: p.Y - dy}
}

// Distance returns the Euclidean distance between p and q.
func (p Point) Distance(q Point) float64 {
	return math.Hypot(q.X-p.X, q.Y-p.Y)
}

// Dimensions is a width and a height, in cells.
type Dimensions struct {
	Width, Height float64
}

// Rect is an axis-aligned rectangle, in cells, with its origin at the top left.
type Rect struct {
	X, Y, Width, Height float64
}

// Contains reports whether the point p lies within the rectangle.
func (r Rect) Contains(p Point) bool {
	return p.X >= r.X && p.X < r.X+r.Width &&
		p.Y >= r.Y && p.Y < r.Y+r.Height
}

// Intersects reports whether the two rectangles overlap.
func (r Rect) Intersects(o Rect) bool {
	return r.X < o.X+o.Width && o.X < r.X+r.Width &&
		r.Y < o.Y+o.Height && o.Y < r.Y+r.Height
}

// Union returns the smallest rectangle containing both rectangles.
func (r Rect) Union(o Rect) Rect {
	if r.Width <= 0 && r.Height <= 0 {
		return o
	}
	if o.Width <= 0 && o.Height <= 0 {
		return r
	}
	x0 := math.Min(r.X, o.X)
	y0 := math.Min(r.Y, o.Y)
	x1 := math.Max(r.X+r.Width, o.X+o.Width)
	y1 := math.Max(r.Y+r.Height, o.Y+o.Height)
	return Rect{X: x0, Y: y0, Width: x1 - x0, Height: y1 - y0}
}

// Center returns the centre point of the rectangle.
func (r Rect) Center() Point {
	return Point{X: r.X + r.Width/2, Y: r.Y + r.Height/2}
}

// Grow expands the rectangle by d on every side.
func (r Rect) Grow(d float64) Rect {
	return Rect{
		X:      r.X - d,
		Y:      r.Y - d,
		Width:  r.Width + 2*d,
		Height: r.Height + 2*d,
	}
}

// Inset shrinks the rectangle by d on every side.
func (r Rect) Inset(d float64) Rect {
	return Rect{
		X:      r.X + d,
		Y:      r.Y + d,
		Width:  math.Max(0, r.Width-2*d),
		Height: math.Max(0, r.Height-2*d),
	}
}

// IsEmpty reports whether the rectangle has no area.
func (r Rect) IsEmpty() bool {
	return r.Width <= 0 || r.Height <= 0
}

// Origin is the anchor point of a node, as a fraction of its box. The zero
// value {0, 0} means "the top left corner"; {0.5, 0.5} means "the centre".
type Origin struct {
	X, Y float64
}

// Extent bounds the region of flow space a node may be moved within.
//
// The Parent field selects a different meaning: when true, the node is
// constrained to its parent node's box and the numeric bounds are ignored.
type Extent struct {
	MinX, MinY, MaxX, MaxY float64
	Parent                 bool
}

// Unbounded returns an extent that constrains nothing.
func Unbounded() Extent {
	return Extent{MinX: math.Inf(-1), MinY: math.Inf(-1), MaxX: math.Inf(1), MaxY: math.Inf(1)}
}

// Contains reports whether the point lies within the extent.
func (e Extent) Contains(p Point) bool {
	if e.Parent {
		return true
	}
	return p.X >= e.MinX && p.X <= e.MaxX && p.Y >= e.MinY && p.Y <= e.MaxY
}

// Clamp constrains a point to the extent.
func (e Extent) Clamp(p Point) Point {
	if e.Parent {
		return p
	}
	return Point{
		X: math.Max(e.MinX, math.Min(e.MaxX, p.X)),
		Y: math.Max(e.MinY, math.Min(e.MaxY, p.Y)),
	}
}

// Viewport is the affine transform that maps flow space to screen space.
//
//	screen = flow * Zoom + (X, Y)
type Viewport struct {
	X, Y, Zoom float64
}

// Project maps a flow-space point to screen space.
func (v Viewport) Project(p Point) Point {
	return Point{X: p.X*v.Zoom + v.X, Y: p.Y*v.Zoom + v.Y}
}

// Unproject maps a screen-space point to flow space. It is the exact inverse
// of [Viewport.Project].
func (v Viewport) Unproject(p Point) Point {
	if v.Zoom == 0 {
		return Point{}
	}
	return Point{X: (p.X - v.X) / v.Zoom, Y: (p.Y - v.Y) / v.Zoom}
}

// WithZoom returns the viewport with its zoom replaced.
func (v Viewport) WithZoom(zoom float64) Viewport {
	v.Zoom = zoom
	return v
}

// WithTranslation returns the viewport with its translation replaced.
func (v Viewport) WithTranslation(x, y float64) Viewport {
	v.X, v.Y = x, y
	return v
}

// Equal reports whether two viewports are identical.
func (v Viewport) Equal(o Viewport) bool {
	return v.X == o.X && v.Y == o.Y && v.Zoom == o.Zoom
}
