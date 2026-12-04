package render

import (
	"math"

	"charm.land/lipgloss/v2"
	"github.com/ben-coeppicus/bubbleflow/model"
	uv "github.com/charmbracelet/ultraviolet"
)

// edges.go — rasterising an edge's path into cells.
//
// The path arrives in flow space as a polyline. It is transformed to screen
// space, walked cell by cell, and each cell is given the set of directions the
// line passes through. The direction set selects the glyph: a horizontal run
// becomes a row of `─`, a turn becomes `┌`, and so on.

// edgeMask records, for each cell, the directions a line passes through.
//
// The renderer tracks the directions per cell and selects the glyph from a
// lookup table keyed by that set (REQ-RENDER-033).
type edgeMask struct {
	// cardinal holds the north, east, south and west connections.
	cardinal map[[2]int]dirMask

	// diagonal holds the corner connections. A cell with a diagonal
	// connection is drawn as a diagonal glyph, whatever else it has.
	diagonal map[[2]int]dirMask

	// order is the cells the line passes through, in order. The index of a
	// cell in this list is its position along the path, which is what the
	// dash pattern is measured against.
	order []pathCell
}

// cell is a position on the canvas.
type pathCell struct {
	x, y int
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
//
// The glyph is the box-drawing character that matches the cell's directions,
// and a joint combines the incoming and the outgoing direction
// (REQ-RENDER-031, REQ-RENDER-032).
func (m *edgeMask) glyphFor(x, y int, g glyphs) (rune, bool) {
	key := [2]int{x, y}

	if diagonal, ok := m.diagonal[key]; ok && diagonal != 0 {
		if diagonal&(dirSE|dirNW) != 0 {
			return g.junctionFor(dirSE | dirNW), true
		}
		return g.junctionFor(dirNE | dirSW), true
	}

	cardinal, ok := m.cardinal[key]
	if !ok || cardinal == 0 {
		return 0, false
	}
	return g.junctionFor(cardinal), true
}

// walkPath records the cells a polyline passes through.
//
// The polyline is in screen space.
func (m *edgeMask) walkPath(points []model.Point) {
	if len(points) < 2 {
		return
	}

	for i := 1; i < len(points); i++ {
		m.walkSegment(points[i-1], points[i])
	}
}

// walkSegment records the cells of one segment, using Bresenham so that the
// cells are evenly spaced.
func (m *edgeMask) walkSegment(a, b model.Point) {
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
		m.order = append(m.order, pathCell{x: prevX, y: prevY})
		prevX, prevY = x0, y0
	}
}

// edgeGeometry is an edge's path in screen space.
type edgeGeometry struct {
	// Points is the polyline in screen space.
	Points []model.Point

	// LabelPos is where the label goes, in screen space.
	LabelPos model.Point
}

// bounds returns the rectangle that contains the geometry, in screen cells.
func (e edgeGeometry) bounds() model.Rect {
	if len(e.Points) == 0 {
		return model.Rect{}
	}

	minX, minY := e.Points[0].X, e.Points[0].Y
	maxX, maxY := minX, minY

	for _, p := range e.Points[1:] {
		minX = math.Min(minX, p.X)
		minY = math.Min(minY, p.Y)
		maxX = math.Max(maxX, p.X)
		maxY = math.Max(maxY, p.Y)
	}

	return model.Rect{
		X:      minX,
		Y:      minY,
		Width:  maxX - minX + 1,
		Height: maxY - minY + 1,
	}
}

// visible reports whether the geometry touches a canvas of the given size.
func (e edgeGeometry) visible(width, height int) bool {
	canvas := model.Rect{X: 0, Y: 0, Width: float64(width), Height: float64(height)}
	return e.bounds().Intersects(canvas)
}

// screenPath transforms a path from flow space into screen space.
func screenPath(path model.Path, viewport model.Viewport) edgeGeometry {
	points := make([]model.Point, 0, len(path.Points))
	for _, p := range path.Points {
		points = append(points, viewport.Project(p))
	}

	return edgeGeometry{
		Points:   points,
		LabelPos: viewport.Project(path.LabelPos),
	}
}

// The dash pattern of an animated edge: one cell drawn, one omitted.
const (
	dashPeriod = 2
	dashOn     = 1
)

// drawEdge draws an edge's path into the canvas.
//
// The edge is drawn as a polyline of box-drawing glyphs. Where two edges cross,
// the one drawn later wins.
//
// An animated edge is drawn with a dash pattern; the phase shifts the pattern
// along the path, which is what makes an animation look like it is moving
// (REQ-RENDER-038).
func (r *Renderer) drawEdge(canvas *lipgloss.Canvas, geom edgeGeometry, style uv.Style, g glyphs, animated bool, phase int) {
	mask := newEdgeMask()
	mask.walkPath(geom.Points)

	// The index of each cell along the path, for the dash pattern.
	index := make(map[pathCell]int, len(mask.order))
	for i, c := range mask.order {
		index[c] = i
	}

	drawn := func(c pathCell) bool {
		if !animated {
			return true
		}
		return (index[c]+phase)%dashPeriod < dashOn
	}

	for key := range mask.cardinal {
		if !drawn(pathCell{x: key[0], y: key[1]}) {
			continue
		}
		glyph, ok := mask.glyphFor(key[0], key[1], g)
		if !ok {
			continue
		}
		setCell(canvas, key[0], key[1], glyph, style)
	}
	for key := range mask.diagonal {
		if !drawn(pathCell{x: key[0], y: key[1]}) {
			continue
		}
		glyph, ok := mask.glyphFor(key[0], key[1], g)
		if !ok {
			continue
		}
		setCell(canvas, key[0], key[1], glyph, style)
	}
}

// drawMarker draws a marker at one end of an edge.
//
// The marker is drawn at the corresponding end of the path, with a glyph per
// marker type (REQ-RENDER-036).
//
// The marker sits one cell *outside* the node it points at, so that the node's
// border does not cover it.
func (r *Renderer) drawMarker(canvas *lipgloss.Canvas, geom edgeGeometry, marker *model.Marker, atEnd bool, style uv.Style, g glyphs) {
	if marker == nil || marker.Type == model.MarkerNone {
		return
	}

	position, direction, ok := markerPlacement(geom.Points, atEnd)
	if !ok {
		return
	}

	var glyph rune
	switch marker.Type {
	case model.MarkerArrow:
		glyph = g.markerArrow[direction]
	case model.MarkerArrowClosed:
		glyph = g.markerArrowClosed[direction]
	case model.MarkerCircle:
		glyph = g.markerCircle
	case model.MarkerSquare:
		glyph = g.markerSquare
	case model.MarkerDiamond:
		glyph = g.markerDiamond
	default:
		return
	}

	if marker.Color != nil {
		style.Fg = marker.Color
	}

	// The path is rounded to the nearest cell, as the line itself is, so
	// that the marker sits on the path rather than beside it.
	setCell(canvas, int(math.Round(position.X)), int(math.Round(position.Y)), glyph, style)
}

// markerPlacement returns the cell a marker occupies and the direction it
// points in.
//
// A marker points the way the edge travels. It is placed one cell back from the
// end of the path, or one cell forward from the start, so that it sits outside
// the node rather than on its border.
//
// The start marker is measured from the path's *first* point, not its
// second: a straight edge has only two points, and its second point is the
// far end of the edge.
func markerPlacement(points []model.Point, atEnd bool) (model.Point, int, bool) {
	if len(points) < 2 {
		return model.Point{}, 0, false
	}

	var from, to model.Point
	if atEnd {
		from, to = points[len(points)-2], points[len(points)-1]
	} else {
		from, to = points[0], points[1]
	}

	// The step is measured on the path itself, which is a curve, so the
	// differences are small; the sign of the difference is what matters,
	// not its size.
	dx := to.X - from.X
	dy := to.Y - from.Y
	if dx == 0 && dy == 0 {
		return model.Point{}, 0, false
	}

	sx := signFloat(dx)
	sy := signFloat(dy)

	var position model.Point
	if atEnd {
		position = model.Point{X: to.X - sx, Y: to.Y - sy}
	} else {
		position = model.Point{X: from.X + sx, Y: from.Y + sy}
	}

	return position, arrowDirection(dx, dy), true
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// signFloat returns the sign of a value: -1, 0 or 1.
func signFloat(v float64) float64 {
	switch {
	case v < 0:
		return -1
	case v > 0:
		return 1
	}
	return 0
}
