package core

import "math"

// GetNodesBounds returns the smallest rectangle containing every node.
//
// Hidden nodes are included; filter them out beforehand if they should not
// count.
func GetNodesBounds(nodes []Node) Rect {
	bounds := Rect{}
	first := true

	for _, n := range nodes {
		b := n.Bounds()
		if first {
			bounds = b
			first = false
			continue
		}
		bounds = bounds.Union(b)
	}

	return bounds
}

// GetViewportForBounds returns the viewport that frames the given rectangle
// within a canvas of the given size.
//
// The zoom is clamped into [minZoom, maxZoom] and the padding is applied
// around the content.
func GetViewportForBounds(bounds Rect, width, height, minZoom, maxZoom float64, padding Padding) Viewport {
	if width <= 0 || height <= 0 {
		return Viewport{Zoom: 1}
	}

	padded := padding.Apply(bounds)
	if padded.Width <= 0 {
		padded.Width = 1
	}
	if padded.Height <= 0 {
		padded.Height = 1
	}

	zoom := math.Min(width/padded.Width, height/padded.Height)
	zoom = math.Max(minZoom, math.Min(maxZoom, zoom))

	// Centre the content in the canvas.
	x := width/2 - (bounds.X+bounds.Width/2)*zoom
	y := height/2 - (bounds.Y+bounds.Height/2)*zoom

	return Viewport{X: x, Y: y, Zoom: zoom}
}

// Padding is the margin used when fitting content into the viewport.
//
// A Padding is either absolute, in cells, or relative, as a fraction of the
// content's own size. When both are set, the absolute value wins.
type Padding struct {
	// Fraction is a fraction of the content's size, such as 0.1 for ten
	// per cent.
	Fraction float64

	// Absolute is a number of cells.
	Absolute float64
}

// Apply returns the rectangle grown by the padding. The content stays
// centred within it.
func (p Padding) Apply(bounds Rect) Rect {
	width, height := bounds.Width, bounds.Height

	switch {
	case p.Absolute > 0:
		width += 2 * p.Absolute
		height += 2 * p.Absolute
	case p.Fraction > 0:
		width *= 1 + 2*p.Fraction
		height *= 1 + 2*p.Fraction
	}

	return Rect{
		X:      bounds.X - (width-bounds.Width)/2,
		Y:      bounds.Y - (height-bounds.Height)/2,
		Width:  width,
		Height: height,
	}
}
