package model

import "math"

// Default geometry parameters.
//
// The constants mirror xyflow's defaults, except where xyflow measures in
// SVG units and we measure in cells. A cell is roughly a twentieth of an
// xyflow node, so xyflow's pixel-scale values are scaled down to match: an
// offset of 20 cells would push the bend a whole node-width away from the
// handle, and a corner radius of 5 cells would be a long diagonal staircase
// rather than a corner.
const (
	// DefaultCurvature is the bezier curvature.
	DefaultCurvature = 0.25
	// DefaultBorderRadius is the corner radius of a smooth step edge, in
	// cells. One cell is the smallest radius that still reads as a corner.
	DefaultBorderRadius = 1
	// DefaultOffset is the gap between a handle and the edge's first bend,
	// in cells.
	DefaultOffset = 2
	// DefaultStepPosition is where the bend occurs along the path: 0 at the
	// source, 1 at the target, 0.5 at the midpoint.
	DefaultStepPosition = 0.5
)

// The built-in edge types.
//
// An edge's Type selects the geometry it is drawn with. The empty type and
// "default" both mean the built-in default renderer, which draws an
// orthogonal edge with sharp ninety-degree corners.
const (
	// EdgeTypeDefault is the built-in default: orthogonal routing with
	// sharp ninety-degree corners.
	EdgeTypeDefault = "default"

	// EdgeTypeBezier is a cubic bezier curve.
	EdgeTypeBezier = "bezier"

	// EdgeTypeStraight is a straight line.
	EdgeTypeStraight = "straight"

	// EdgeTypeStep is orthogonal routing with sharp ninety-degree corners.
	// It is the same geometry as the default.
	EdgeTypeStep = "step"

	// EdgeTypeSmoothStep is orthogonal routing with rounded corners.
	EdgeTypeSmoothStep = "smoothstep"
)

// IsBuiltInEdgeType reports whether an edge type is one of the built-in
// geometries.
//
// The built-in types are drawn by the engine itself; only a type outside this
// set needs a registered renderer.
func IsBuiltInEdgeType(edgeType string) bool {
	switch edgeType {
	case "", EdgeTypeDefault, EdgeTypeBezier, EdgeTypeStraight, EdgeTypeStep, EdgeTypeSmoothStep:
		return true
	}
	return false
}

// PathParams describes the endpoints of an edge.
//
// The zero value of SourcePosition and TargetPosition is
// [PositionTop]; the caller is expected to set them. Use
// [DefaultPathParams] for the common right-to-left arrangement.
type PathParams struct {
	// SourceX and SourceY are the source handle's position, in flow space.
	SourceX, SourceY float64

	// TargetX and TargetY are the target handle's position, in flow space.
	TargetX, TargetY float64

	// SourcePosition and TargetPosition are the sides the handles sit on.
	SourcePosition Position
	TargetPosition Position

	// Curvature is the bezier curvature. Zero or less means
	// [DefaultCurvature].
	Curvature float64

	// BorderRadius is the corner radius of a step edge. A negative value
	// means [DefaultBorderRadius]; zero means sharp corners.
	BorderRadius float64
	// Offset is the gap between a handle and the edge's first bend. Zero or
	// less means [DefaultOffset].
	Offset float64

	// StepPosition is where the bend occurs along the path. Zero or less
	// means [DefaultStepPosition].
	StepPosition float64
}

// DefaultPathParams returns params for a source on the right of its node and a
// target on the left of its.
func DefaultPathParams(source, target Point) PathParams {
	return PathParams{
		SourceX:        source.X,
		SourceY:        source.Y,
		TargetX:        target.X,
		TargetY:        target.Y,
		SourcePosition: PositionRight,
		TargetPosition: PositionLeft,
	}
}

// Path is the geometry of an edge.
type Path struct {
	// Points is the polyline of the edge, in flow space. For a bezier it is
	// a sampled approximation of the curve.
	Points []Point

	// LabelPos is where the edge's label should be drawn.
	LabelPos Point

	// Source and Target are the edge's endpoints, in flow space.
	Source Point
	Target Point

	// SourcePosition and TargetPosition are the sides the endpoints sit on.
	// A renderer that rebuilds the geometry needs them (REQ-RENDER-039).
	SourcePosition Position
	TargetPosition Position
}

// EdgeCenter returns the point at the middle of the path, which is where a
// label belongs.
func EdgeCenter(p Path) Point { return p.LabelPos }

// EdgePath returns the path of an edge of the given type.
//
// The built-in types are the ones named by the [EdgeType…] constants. The
// empty type, "default" and any unregistered type all mean the built-in
// default, which is orthogonal routing with sharp ninety-degree corners
// (REQ-RENDER-031a).
//
// The renderer and the hit-tester both go through this function, so the path
// that is drawn is always the path that is hit-tested.
func EdgePath(edgeType string, p PathParams) Path {
	switch edgeType {
	case EdgeTypeBezier:
		return BezierPath(p)
	case EdgeTypeStraight:
		return StraightPath(p)
	case EdgeTypeSmoothStep:
		return SmoothStepPath(p)
	case EdgeTypeStep:
		return StepPath(p)
	default:
		// The empty type, "default" and any unregistered type all mean
		// the built-in default.
		return StepPath(p)
	}
}

// BezierPath returns the path of a cubic bezier edge.
//
// The curve leaves the source handle perpendicular to its side and enters the
// target handle perpendicular to its side, exactly as in Svelte Flow.
func BezierPath(p PathParams) Path {
	p = p.normalized()

	scx, scy := controlWithCurvature(p.SourcePosition, p.SourceX, p.SourceY, p.TargetX, p.TargetY, p.Curvature)
	tcx, tcy := controlWithCurvature(p.TargetPosition, p.TargetX, p.TargetY, p.SourceX, p.SourceY, p.Curvature)

	labelX, labelY := bezierCenter(
		p.SourceX, p.SourceY, scx, scy, tcx, tcy, p.TargetX, p.TargetY,
	)

	return Path{
		Points: sampleCubic(p.SourceX, p.SourceY, scx, scy, tcx, tcy, p.TargetX, p.TargetY),
		LabelPos: Point{
			X: labelX,
			Y: labelY,
		},
		Source:         Point{X: p.SourceX, Y: p.SourceY},
		Target:         Point{X: p.TargetX, Y: p.TargetY},
		SourcePosition: p.SourcePosition,
		TargetPosition: p.TargetPosition,
	}
}

// StraightPath returns the path of a straight edge.
func StraightPath(p PathParams) Path {
	labelX, labelY, _, _ := edgeCenter(p.SourceX, p.SourceY, p.TargetX, p.TargetY)

	return Path{
		Points: []Point{
			{X: p.SourceX, Y: p.SourceY},
			{X: p.TargetX, Y: p.TargetY},
		},
		LabelPos:       Point{X: labelX, Y: labelY},
		Source:         Point{X: p.SourceX, Y: p.SourceY},
		Target:         Point{X: p.TargetX, Y: p.TargetY},
		SourcePosition: p.SourcePosition,
		TargetPosition: p.TargetPosition,
	}
}

// StepPath returns the path of an orthogonal edge with sharp corners.
//
// The path is the same as [SmoothStep]'s, but the corners are not rounded —
// which in a cell grid means the renderer draws `┌`-style glyphs rather than
// diagonals.
func StepPath(p PathParams) Path {
	return stepPath(p, 0)
}

// SmoothStepPath returns the path of an orthogonal edge with rounded corners.
//
// The corners are cut back along each leg, so that the renderer can draw a
// diagonal glyph between the two cut points.
func SmoothStepPath(p PathParams) Path {
	radius := p.BorderRadius
	if radius <= 0 {
		radius = DefaultBorderRadius
	}
	return stepPath(p, radius)
}

func stepPath(p PathParams, radius float64) Path {
	p = p.normalized()

	points, labelX, labelY, _, _ := stepPoints(p)
	points = roundCorners(points, radius)

	return Path{
		Points:         points,
		LabelPos:       Point{X: labelX, Y: labelY},
		Source:         Point{X: p.SourceX, Y: p.SourceY},
		Target:         Point{X: p.TargetX, Y: p.TargetY},
		SourcePosition: p.SourcePosition,
		TargetPosition: p.TargetPosition,
	}
}

// normalized applies the default geometry parameters.
func (p PathParams) normalized() PathParams {
	if p.Curvature <= 0 {
		p.Curvature = DefaultCurvature
	}
	if p.Offset <= 0 {
		p.Offset = DefaultOffset
	}
	if p.StepPosition <= 0 {
		p.StepPosition = DefaultStepPosition
	}
	return p
}

// calculateControlOffset is xyflow's control point offset.
func calculateControlOffset(distance, curvature float64) float64 {
	if distance >= 0 {
		return 0.5 * distance
	}
	return curvature * 25 * math.Sqrt(-distance)
}

// controlWithCurvature returns the bezier control point for a handle.
func controlWithCurvature(pos Position, x1, y1, x2, y2, curvature float64) (float64, float64) {
	switch pos {
	case PositionLeft:
		return x1 - calculateControlOffset(x1-x2, curvature), y1
	case PositionRight:
		return x1 + calculateControlOffset(x2-x1, curvature), y1
	case PositionTop:
		return x1, y1 - calculateControlOffset(y1-y2, curvature)
	case PositionBottom:
		return x1, y1 + calculateControlOffset(y2-y1, curvature)
	}
	return x1, y1
}

// bezierCenter is the point on a cubic bezier at t=0.5, which is where Svelte
// Flow puts an edge label.
func bezierCenter(sourceX, sourceY, scx, scy, tcx, tcy, targetX, targetY float64) (float64, float64) {
	centerX := sourceX*0.125 + scx*0.375 + tcx*0.375 + targetX*0.125
	centerY := sourceY*0.125 + scy*0.375 + tcy*0.375 + targetY*0.125
	return centerX, centerY
}

// edgeCenter is the midpoint of a straight edge.
func edgeCenter(sourceX, sourceY, targetX, targetY float64) (float64, float64, float64, float64) {
	xOffset := math.Abs(targetX-sourceX) / 2
	centerX := targetX - xOffset
	if targetX < sourceX {
		centerX = targetX + xOffset
	}

	yOffset := math.Abs(targetY-sourceY) / 2
	centerY := targetY - yOffset
	if targetY < sourceY {
		centerY = targetY + yOffset
	}

	return centerX, centerY, xOffset, yOffset
}

// sampleCubic samples a cubic bezier into a polyline. The number of samples
// follows the length of the control polygon, so a long curve is sampled more
// finely.
func sampleCubic(x0, y0, x1, y1, x2, y2, x3, y3 float64) []Point {
	polygon := dist(x0, y0, x1, y1) + dist(x1, y1, x2, y2) + dist(x2, y2, x3, y3)

	steps := int(math.Ceil(polygon / 2))
	if steps < 16 {
		steps = 16
	}
	if steps > 256 {
		steps = 256
	}

	points := make([]Point, 0, steps+1)
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		mt := 1 - t
		points = append(points, Point{
			X: mt*mt*mt*x0 + 3*mt*mt*t*x1 + 3*mt*t*t*x2 + t*t*t*x3,
			Y: mt*mt*mt*y0 + 3*mt*mt*t*y1 + 3*mt*t*t*y2 + t*t*t*y3,
		})
	}
	return points
}

// direction is a unit step along an axis.
type direction struct{ x, y float64 }

// handleDirection returns the direction a handle points away from its node.
func handleDirection(side Position) direction {
	switch side {
	case PositionLeft:
		return direction{-1, 0}
	case PositionRight:
		return direction{1, 0}
	case PositionTop:
		return direction{0, -1}
	default:
		return direction{0, 1}
	}
}

// primaryDirection returns the direction the path travels between two
// gapped handles.
func primaryDirection(source Point, sourcePosition Position, target Point) direction {
	if sourcePosition == PositionLeft || sourcePosition == PositionRight {
		if source.X < target.X {
			return direction{1, 0}
		}
		return direction{-1, 0}
	}
	if source.Y < target.Y {
		return direction{0, 1}
	}
	return direction{0, -1}
}

// isBetween reports whether b lies on the straight segment from a to c.
func isBetween(a, b, c Point) bool {
	return (a.X == b.X && b.X == c.X && (b.Y-a.Y)*(c.Y-b.Y) >= 0) ||
		(a.Y == b.Y && b.Y == c.Y && (b.X-a.X)*(c.X-b.X) >= 0)
}

// stepPoints computes the orthogonal path between two handles, along with the
// label position. It is a port of xyflow's getPoints.
func stepPoints(p PathParams) ([]Point, float64, float64, float64, float64) {
	source := Point{X: p.SourceX, Y: p.SourceY}
	target := Point{X: p.TargetX, Y: p.TargetY}

	sourceDir := handleDirection(p.SourcePosition)
	targetDir := handleDirection(p.TargetPosition)

	sourceGapped := Point{
		X: source.X + sourceDir.x*p.Offset,
		Y: source.Y + sourceDir.y*p.Offset,
	}
	targetGapped := Point{
		X: target.X + targetDir.x*p.Offset,
		Y: target.Y + targetDir.y*p.Offset,
	}

	dir := primaryDirection(sourceGapped, p.SourcePosition, targetGapped)
	dirAccessor := axisY
	if dir.x != 0 {
		dirAccessor = axisX
	}
	currDir := atDir(dir, dirAccessor)

	sourceGapOffset := Point{}
	targetGapOffset := Point{}

	_, _, defaultOffsetX, defaultOffsetY := edgeCenter(p.SourceX, p.SourceY, p.TargetX, p.TargetY)

	var centerX, centerY float64
	var points []Point

	if atDir(sourceDir, dirAccessor)*atDir(targetDir, dirAccessor) == -1 {
		// Opposite handle positions, for example left to right.
		if dirAccessor == axisX {
			// The primary direction is horizontal, so the step position
			// affects the X coordinate.
			centerX = sourceGapped.X + (targetGapped.X-sourceGapped.X)*p.StepPosition
			centerY = (sourceGapped.Y + targetGapped.Y) / 2
		} else {
			// The primary direction is vertical, so the step position
			// affects the Y coordinate.
			centerX = (sourceGapped.X + targetGapped.X) / 2
			centerY = sourceGapped.Y + (targetGapped.Y-sourceGapped.Y)*p.StepPosition
		}

		/*
		    --->
		    |
		 >---
		*/
		verticalSplit := []Point{
			{X: centerX, Y: sourceGapped.Y},
			{X: centerX, Y: targetGapped.Y},
		}
		/*
		    |
		  ---
		  |
		*/
		horizontalSplit := []Point{
			{X: sourceGapped.X, Y: centerY},
			{X: targetGapped.X, Y: centerY},
		}

		if atDir(sourceDir, dirAccessor) == currDir {
			if dirAccessor == axisX {
				points = verticalSplit
			} else {
				points = horizontalSplit
			}
		} else {
			if dirAccessor == axisX {
				points = horizontalSplit
			} else {
				points = verticalSplit
			}
		}
	} else {
		// Same or mixed handle positions.
		sourceTarget := []Point{{X: sourceGapped.X, Y: targetGapped.Y}}
		targetSource := []Point{{X: targetGapped.X, Y: sourceGapped.Y}}

		if dirAccessor == axisX {
			if sourceDir.x == currDir {
				points = targetSource
			} else {
				points = sourceTarget
			}
		} else {
			if sourceDir.y == currDir {
				points = sourceTarget
			} else {
				points = targetSource
			}
		}

		if p.SourcePosition == p.TargetPosition {
			diff := math.Abs(at(source, dirAccessor) - at(target, dirAccessor))

			// If the two handles are closer together than the offset, the
			// added point and the gapped handle would overlap, which makes a
			// strange path. Nudge one of them.
			if diff <= p.Offset {
				gapOffset := math.Min(p.Offset-1, p.Offset-diff)
				if atDir(sourceDir, dirAccessor) == currDir {
					set(&sourceGapOffset, dirAccessor, sign(at(sourceGapped, dirAccessor)-at(source, dirAccessor))*gapOffset)
				} else {
					set(&targetGapOffset, dirAccessor, sign(at(targetGapped, dirAccessor)-at(target, dirAccessor))*gapOffset)
				}
			}
		}

		// Mixed handle positions, such as right to bottom.
		if p.SourcePosition != p.TargetPosition {
			// The opposite of the primary axis.
			opposite := axisX
			if dirAccessor == axisX {
				opposite = axisY
			}

			isSameDir := atDir(sourceDir, dirAccessor) == atDir(targetDir, opposite)
			sourceGtTargetOppo := at(sourceGapped, opposite) > at(targetGapped, opposite)
			sourceLtTargetOppo := at(sourceGapped, opposite) < at(targetGapped, opposite)

			var flipSourceTarget bool
			if atDir(sourceDir, dirAccessor) == 1 {
				flipSourceTarget = (!isSameDir && sourceGtTargetOppo) || (isSameDir && sourceLtTargetOppo)
			} else {
				flipSourceTarget = (!isSameDir && sourceLtTargetOppo) || (isSameDir && sourceGtTargetOppo)
			}

			if flipSourceTarget {
				if dirAccessor == axisX {
					points = sourceTarget
				} else {
					points = targetSource
				}
			}
		}

		sourceGapPoint := Point{
			X: sourceGapped.X + sourceGapOffset.X,
			Y: sourceGapped.Y + sourceGapOffset.Y,
		}
		targetGapPoint := Point{
			X: targetGapped.X + targetGapOffset.X,
			Y: targetGapped.Y + targetGapOffset.Y,
		}

		maxXDistance := math.Max(math.Abs(sourceGapPoint.X-points[0].X), math.Abs(targetGapPoint.X-points[0].X))
		maxYDistance := math.Max(math.Abs(sourceGapPoint.Y-points[0].Y), math.Abs(targetGapPoint.Y-points[0].Y))

		// Put the label on the longest segment of the edge.
		if maxXDistance >= maxYDistance {
			centerX = (sourceGapPoint.X + targetGapPoint.X) / 2
			centerY = points[0].Y
		} else {
			centerX = points[0].X
			centerY = (sourceGapPoint.Y + targetGapPoint.Y) / 2
		}
	}

	gappedSource := Point{
		X: sourceGapped.X + sourceGapOffset.X,
		Y: sourceGapped.Y + sourceGapOffset.Y,
	}
	gappedTarget := Point{
		X: targetGapped.X + targetGapOffset.X,
		Y: targetGapped.Y + targetGapOffset.Y,
	}

	candidates := make([]Point, 0, len(points)+4)
	candidates = append(candidates, source, gappedSource)
	candidates = append(candidates, points...)
	candidates = append(candidates, gappedTarget, target)

	pathPoints := make([]Point, 0, len(candidates))
	for _, point := range candidates {
		if n := len(pathPoints); n >= 2 {
			a, b := pathPoints[n-2], pathPoints[n-1]
			// Drop b if the path runs straight through it, otherwise the
			// next corner would be shrunk.
			if isBetween(a, b, point) {
				pathPoints = pathPoints[:n-1]
			}
		}
		pathPoints = append(pathPoints, point)
	}

	return pathPoints, centerX, centerY, defaultOffsetX, defaultOffsetY
}

// axis selects one of a point's coordinates.
type axis int

const (
	axisX axis = iota
	axisY
)

// at returns the coordinate of the point on the given axis.
func at(p Point, a axis) float64 {
	if a == axisX {
		return p.X
	}
	return p.Y
}

// set writes the coordinate of the point on the given axis.
func set(p *Point, a axis, v float64) {
	if a == axisX {
		p.X = v
		return
	}
	p.Y = v
}

// atDir returns the component of the direction on the given axis.
func atDir(d direction, a axis) float64 {
	if a == axisX {
		return d.x
	}
	return d.y
}

// sign returns -1 for a negative value, 1 otherwise.
func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

// roundCorners cuts back each interior corner so that the renderer can draw a
// diagonal glyph between the two cut points.
func roundCorners(points []Point, radius float64) []Point {
	if radius <= 0 || len(points) < 3 {
		return points
	}

	out := make([]Point, 0, len(points)+4)
	out = append(out, points[0])

	for i := 1; i < len(points)-1; i++ {
		a, b, c := points[i-1], points[i], points[i+1]

		// A straight run has no corner to round.
		if (a.X == b.X && b.X == c.X) || (a.Y == b.Y && b.Y == c.Y) {
			out = append(out, b)
			continue
		}

		bend := math.Min(math.Min(dist(a.X, a.Y, b.X, b.Y)/2, dist(b.X, b.Y, c.X, c.Y)/2), radius)

		incoming := unitToward(b, a)
		outgoing := unitToward(b, c)

		out = append(out, Point{X: b.X + bend*incoming.x, Y: b.Y + bend*incoming.y})
		out = append(out, Point{X: b.X + bend*outgoing.x, Y: b.Y + bend*outgoing.y})
	}

	out = append(out, points[len(points)-1])
	return out
}

// unitToward returns the unit vector from a to b.
func unitToward(from, to Point) direction {
	dx, dy := to.X-from.X, to.Y-from.Y
	length := math.Hypot(dx, dy)
	if length == 0 {
		return direction{}
	}
	return direction{x: dx / length, y: dy / length}
}

func dist(x1, y1, x2, y2 float64) float64 {
	return math.Hypot(x2-x1, y2-y1)
}
