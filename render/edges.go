package render

import (
	"math"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/bencoeppicus/bubbleflow/core"
)

// edges.go — rasterising an edge's path into cells.
//
// The path arrives in flow space as a polyline. It is transformed to screen
// space, walked cell by cell, and each cell is given the set of directions the
// line passes through. The direction set selects the glyph: a horizontal run
// becomes a row of `─`, a turn becomes `┌`, and so on.

// edgeMask records, for each cell, the directions a line passes through.
type edgeMask struct {
	// cardinal holds the north, east, south and west connections.
	cardinal map[[2]int]dirMask

	// diagonal holds the corner connections. A cell with a diagonal
	// connection is drawn as a diagonal glyph, whatever else it has.
	diagonal map[[2]int]dirMask
}

func newEdgeMask() *edgeMask {
	return &edgeMask{
		cardinal: map[[2]int]dirMask{},
		diagonal: map[[2]int]dirMask{},
	}
}

// add records a step from one cell to the next.
func (m *edgeMask) add(x0, y0, x1, y1 int) {
	forward, backward := stepDirections(x0, y0, x1, y1)

	if forward&(dirNE|dirNW|dirSE|dirSW) != 0 {
		m.diagonal[[2]int{x0, y0}] |= forward & (dirNE | dirNW | dirSE | dirSW)
		m.diagonal[[2]int{x1, y1}] |= backward & (dirNE | dirNW | dirSE | dirSW)
		return
	}

	m.cardinal[[2]int{x0, y0}] |= forward
	m.cardinal[[2]int{x1, y1}] |= backward
}

// stepDirections returns the direction of a step and its opposite.
func stepDirections(x0, y0, x1, y1 int) (forward, backward dirMask) {
	dx, dy := x1-x0, y1-y0

	switch {
	case dx > 0 && dy > 0:
		return dirSE, dirNW
	case dx > 0 && dy < 0:
		return dirNE, dirSW
	case dx < 0 && dy > 0:
		return dirSW, dirNE
	case dx < 0 && dy < 0:
		return dirNW, dirSE
	case dx > 0:
		return dirE, dirW
	case dx < 0:
		return dirW, dirE
	case dy > 0:
		return dirS, dirN
	default:
		return dirN, dirS
	}
}

// glyphFor returns the glyph for a cell.
func (m *edgeMask) glyphFor(x, y int, g glyphs) (rune, bool) {
	key := [2]int{x, y}

	if diagonal, ok := m.diagonal[key]; ok && diagonal != 0 {
		if diagonal&(dirSE|dirNW) != 0 {
			return g.junction_(dirSE | dirNW), true
		}
		return g.junction_(dirNE | dirSW), true
	}

	cardinal, ok := m.cardinal[key]
	if !ok || cardinal == 0 {
		return 0, false
	}
	return g.junction_(cardinal), true
}

// walkPath records the cells a polyline passes through.
//
// The polyline is in screen space.
func (m *edgeMask) walkPath(points []core.Point) {
	if len(points) < 2 {
		return
	}

	for i := 1; i < len(points); i++ {
		m.walkSegment(points[i-1], points[i])
	}
}

// walkSegment records the cells of one segment, using Bresenham so that the
// cells are evenly spaced.
func (m *edgeMask) walkSegment(a, b core.Point) {
	x0 := int(math.Round(a.X))
	y0 := int(math.Round(a.Y))
	x1 := int(math.Round(b.X))
	y1 := int(math.Round(b.Y))

	if x0 == x1 && y0 == y1 {
		return
	}

	dx := abs(x1 - x0)
	dy := -abs(y1 - y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy

	prevX, prevY := x0, y0
	for {
		if x0 == x1 && y0 == y1 {
			break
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
		m.add(prevX, prevY, x0, y0)
		prevX, prevY = x0, y0
	}
}

// edgeGeometry is an edge's path in screen space.
type edgeGeometry struct {
	// Points is the polyline in screen space.
	Points []core.Point

	// LabelPos is where the label goes, in screen space.
	LabelPos core.Point
}

// screenPath transforms a path from flow space into screen space.
func screenPath(path core.Path, viewport core.Viewport) edgeGeometry {
	points := make([]core.Point, 0, len(path.Points))
	for _, p := range path.Points {
		points = append(points, viewport.Project(p))
	}

	return edgeGeometry{
		Points:   points,
		LabelPos: viewport.Project(path.LabelPos),
	}
}

// drawEdge draws an edge's path into the canvas.
//
// The edge is drawn as a polyline of box-drawing glyphs. Where two edges cross,
// the one drawn later wins.
func (r *Renderer) drawEdge(canvas *lipgloss.Canvas, geom edgeGeometry, style uv.Style, g glyphs) {
	mask := newEdgeMask()
	mask.walkPath(geom.Points)

	for key := range mask.cardinal {
		glyph, ok := mask.glyphFor(key[0], key[1], g)
		if !ok {
			continue
		}
		setCell(canvas, key[0], key[1], glyph, style)
	}
	for key := range mask.diagonal {
		glyph, ok := mask.glyphFor(key[0], key[1], g)
		if !ok {
			continue
		}
		setCell(canvas, key[0], key[1], glyph, style)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
