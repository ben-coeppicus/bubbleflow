package render

import (
	"math"

	"charm.land/lipgloss/v2"
	"github.com/ben-coeppicus/bubbleflow/model"
	uv "github.com/charmbracelet/ultraviolet"
)

// braille.go — the optional Braille edge renderer.
//
// A braille cell is a dot matrix of two columns by four rows, so it gives an
// edge four times the vertical resolution and twice the horizontal one. The
// cost is that a braille cell cannot share its space with anything else: the
// dots *are* the cell (REQ-RENDER-039).

// brailleDots is the number of dots in a braille cell, per axis.
const (
	brailleColumns = 2
	brailleRows    = 4
)

// brailleBase is the first code point of the braille block.
const brailleBase = 0x2800

// NewBrailleEdgeRenderer returns an edge renderer that draws with braille
// dots.
//
// The renderer is registered under a type name, like any other:
//
//	r.RegisterBrailleEdgeType("braille", render.NewBrailleEdgeRenderer())
func NewBrailleEdgeRenderer() EdgeRenderer {
	return NewBrailleEdgeRendererOfType("")
}

// NewBrailleEdgeRendererOfType returns a braille edge renderer that uses a
// given geometry.
//
// The default geometry is the built-in orthogonal routing.
func NewBrailleEdgeRendererOfType(edgeType string) EdgeRenderer {
	return func(ctx EdgeRenderContext) EdgeGeometry {
		if edgeType == "" {
			edgeType = ctx.Edge.Type
		}

		params := model.PathParams{
			SourceX:        ctx.Path.Source.X,
			SourceY:        ctx.Path.Source.Y,
			TargetX:        ctx.Path.Target.X,
			TargetY:        ctx.Path.Target.Y,
			SourcePosition: ctx.Path.SourcePosition,
			TargetPosition: ctx.Path.TargetPosition,
		}

		path := model.EdgePath(edgeType, params)

		return EdgeGeometry{Points: path.Points, LabelPos: path.LabelPos}
	}
}

// drawBrailleEdge draws an edge with braille dots.
//
// The dots of a cell are the cell: a braille edge cannot share its space with
// text or with another edge, so it overwrites whatever was there.
func (r *Renderer) drawBrailleEdge(canvas *lipgloss.Canvas, geometry edgeGeometry, style uv.Style) {
	mask := newBrailleMask()
	mask.walkPath(geometry.Points)

	for key, glyph := range mask.glyphs() {
		setCell(canvas, key[0], key[1], glyph, style)
	}
}

// brailleMask records the dots of every cell an edge passes through.
type brailleMask struct {
	// cells maps a screen position to the dot bits of its cell.
	cells map[[2]int]uint8
}

// newBrailleMask returns an empty mask.
func newBrailleMask() *brailleMask {
	return &brailleMask{cells: map[[2]int]uint8{}}
}

// addDot sets one dot.
func (m *brailleMask) addDot(dotX, dotY int) {
	x := floorDiv(dotX, brailleColumns)
	y := floorDiv(dotY, brailleRows)

	column := mod(dotX, brailleColumns)
	row := mod(dotY, brailleRows)

	// The braille bit layout: the dots go down the left column first, then
	// down the right one.
	bit := row*brailleColumns + column

	key := [2]int{x, y}
	m.cells[key] |= 1 << bit
}

// walkPath records the dots a polyline passes through.
//
// The polyline is in screen space; the walk is in dot space, which is twice as
// wide and four times as tall.
func (m *brailleMask) walkPath(points []model.Point) {
	if len(points) < 2 {
		return
	}

	for i := 1; i < len(points); i++ {
		m.walkSegment(points[i-1], points[i])
	}
}

// walkSegment records the dots of one segment.
func (m *brailleMask) walkSegment(a, b model.Point) {
	x0 := int(math.Round(a.X * brailleColumns))
	y0 := int(math.Round(a.Y * brailleRows))
	x1 := int(math.Round(b.X * brailleColumns))
	y1 := int(math.Round(b.Y * brailleRows))

	dx := absInt(x1 - x0)
	dy := -absInt(y1 - y0)

	sx := 1
	if x0 > x1 {
		sx = -1
	}
	sy := 1
	if y0 > y1 {
		sy = -1
	}

	err := dx + dy
	for {
		m.addDot(x0, y0)

		if x0 == x1 && y0 == y1 {
			return
		}

		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

// glyphs returns the braille glyph of every cell the edge passes through.
func (m *brailleMask) glyphs() map[[2]int]rune {
	out := make(map[[2]int]rune, len(m.cells))
	for key, bits := range m.cells {
		if bits == 0 {
			continue
		}
		out[key] = rune(int(brailleBase) + int(bits))
	}
	return out
}

// floorDiv divides, rounding towards negative infinity.
func floorDiv(a, b int) int {
	q := a / b
	if a%b != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q
}

// mod returns the remainder, always positive.
func mod(a, b int) int {
	m := a % b
	if m < 0 {
		m += b
	}
	return m
}

// absInt returns the absolute value of an int.
func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
