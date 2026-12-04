package model

import (
	"math"
	"testing"
)

// path_test.go — the edge path geometry.
//
// The path maths is unit-tested here (REQ-QUAL-020).

func approx(t *testing.T, got, want float64, what string) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func approxPoint(t *testing.T, got Point, wantX, wantY float64, what string) {
	t.Helper()
	approx(t, got.X, wantX, what+".X")
	approx(t, got.Y, wantY, what+".Y")
}

// The example from xyflow's getBezierPath documentation.
func TestBezierMatchesSvelteFlow(t *testing.T) {
	p := PathParams{
		SourceX:        0,
		SourceY:        20,
		SourcePosition: PositionRight,
		TargetX:        150,
		TargetY:        100,
		TargetPosition: PositionLeft,
	}

	got := BezierPath(p)

	// The control points are at the midpoint of each axis, because the
	// handles face each other.
	if len(got.Points) < 2 {
		t.Fatalf("expected a polyline, got %d points", len(got.Points))
	}
	approxPoint(t, got.Points[0], 0, 20, "start")
	approxPoint(t, got.Points[len(got.Points)-1], 150, 100, "end")

	// The label sits on the curve's t=0.5 point.
	approxPoint(t, got.LabelPos, 75, 60, "label")
}

func TestBezierControlPoints(t *testing.T) {
	p := PathParams{
		SourceX:        0,
		SourceY:        20,
		SourcePosition: PositionRight,
		TargetX:        150,
		TargetY:        100,
		TargetPosition: PositionLeft,
	}

	scx, scy := controlWithCurvature(p.SourcePosition, p.SourceX, p.SourceY, p.TargetX, p.TargetY, DefaultCurvature)
	approx(t, scx, 75, "source control X")
	approx(t, scy, 20, "source control Y")

	tcx, tcy := controlWithCurvature(p.TargetPosition, p.TargetX, p.TargetY, p.SourceX, p.SourceY, DefaultCurvature)
	approx(t, tcx, 75, "target control X")
	approx(t, tcy, 100, "target control Y")
}

func TestBezierStartsAndEndsAtTheHandles(t *testing.T) {
	p := PathParams{
		SourceX:        10,
		SourceY:        5,
		SourcePosition: PositionBottom,
		TargetX:        40,
		TargetY:        30,
		TargetPosition: PositionTop,
	}

	got := BezierPath(p)
	approxPoint(t, got.Points[0], 10, 5, "start")
	approxPoint(t, got.Points[len(got.Points)-1], 40, 30, "end")
	approxPoint(t, got.Source, 10, 5, "source")
	approxPoint(t, got.Target, 40, 30, "target")
}

func TestStraight(t *testing.T) {
	p := PathParams{
		SourceX: 0,
		SourceY: 20,
		TargetX: 150,
		TargetY: 100,
	}

	got := StraightPath(p)

	if len(got.Points) != 2 {
		t.Fatalf("expected 2 points, got %d", len(got.Points))
	}
	approxPoint(t, got.Points[0], 0, 20, "start")
	approxPoint(t, got.Points[1], 150, 100, "end")
	approxPoint(t, got.LabelPos, 75, 60, "label")
}

func TestStraightReversed(t *testing.T) {
	p := PathParams{SourceX: 150, SourceY: 100, TargetX: 0, TargetY: 20}

	got := StraightPath(p)
	approxPoint(t, got.LabelPos, 75, 60, "label")
}

// A right-to-left step edge should zig-zag: out, across, down, in.
func TestStepOppositeHandles(t *testing.T) {
	p := PathParams{
		SourceX:        0,
		SourceY:        20,
		SourcePosition: PositionRight,
		TargetX:        150,
		TargetY:        100,
		TargetPosition: PositionLeft,
	}

	got := StepPath(p)

	want := []Point{
		{X: 0, Y: 20},
		{X: 75, Y: 20},
		{X: 75, Y: 100},
		{X: 150, Y: 100},
	}

	if len(got.Points) != len(want) {
		t.Fatalf("expected %d points, got %d: %v", len(want), len(got.Points), got.Points)
	}
	for i, w := range want {
		approxPoint(t, got.Points[i], w.X, w.Y, "point")
	}

	approxPoint(t, got.LabelPos, 75, 60, "label")
}

func TestSmoothStepRoundsTheCorners(t *testing.T) {
	p := PathParams{
		SourceX:        0,
		SourceY:        20,
		SourcePosition: PositionRight,
		TargetX:        150,
		TargetY:        100,
		TargetPosition: PositionLeft,
		BorderRadius:   5,
	}

	got := SmoothStepPath(p)

	// The corners are cut back by the border radius along each leg, so the
	// renderer can draw a diagonal between the two cut points.
	want := []Point{
		{X: 0, Y: 20},
		{X: 70, Y: 20},
		{X: 75, Y: 25},
		{X: 75, Y: 95},
		{X: 80, Y: 100},
		{X: 150, Y: 100},
	}

	if len(got.Points) != len(want) {
		t.Fatalf("expected %d points, got %d: %v", len(want), len(got.Points), got.Points)
	}
	for i, w := range want {
		approxPoint(t, got.Points[i], w.X, w.Y, "point")
	}
}

// The default corner radius is measured in cells, so it is small: one cell
// is the smallest radius that still reads as a corner.
func TestSmoothStepDefaultRadiusIsOneCell(t *testing.T) {
	p := PathParams{
		SourceX:        0,
		SourceY:        20,
		SourcePosition: PositionRight,
		TargetX:        150,
		TargetY:        100,
		TargetPosition: PositionLeft,
	}

	got := SmoothStepPath(p)

	want := []Point{
		{X: 0, Y: 20},
		{X: 74, Y: 20},
		{X: 75, Y: 21},
		{X: 75, Y: 99},
		{X: 76, Y: 100},
		{X: 150, Y: 100},
	}

	if len(got.Points) != len(want) {
		t.Fatalf("expected %d points, got %d: %v", len(want), len(got.Points), got.Points)
	}
	for i, w := range want {
		approxPoint(t, got.Points[i], w.X, w.Y, "point")
	}
}

// The default offset is the gap between a handle and the edge's first bend.
// It is measured in cells, so it is small: xyflow's 20 is in SVG units,
// where a node is far wider than it is here.
//
// The offset only shows itself when the two handles are on the same row. The
// path is then a straight line, and the gap points are dropped — unless the
// gap is wide enough to make the path double back on itself.
func TestStepDefaultOffsetIsTwoCells(t *testing.T) {
	p := PathParams{
		SourceX:        20,
		SourceY:        7,
		SourcePosition: PositionRight,
		TargetX:        56,
		TargetY:        7,
		TargetPosition: PositionLeft,
	}

	got := StepPath(p)

	want := []Point{
		{X: 20, Y: 7},
		{X: 56, Y: 7},
	}

	if len(got.Points) != len(want) {
		t.Fatalf("expected %d points, got %d: %v", len(want), len(got.Points), got.Points)
	}
	for i, w := range want {
		approxPoint(t, got.Points[i], w.X, w.Y, "point")
	}

	// A wider offset pushes the gap past the target, and the path doubles
	// back on itself. That is the reason the default is small.
	wide := p
	wide.Offset = 20
	if len(StepPath(wide).Points) <= len(got.Points) {
		t.Errorf("a wider offset did not change the path: %v", StepPath(wide).Points)
	}
}

// The default edge type is orthogonal with sharp corners, and the bezier is
// still available by name.
func TestEdgePathTypes(t *testing.T) {
	p := PathParams{
		SourceX:        0,
		SourceY:        20,
		SourcePosition: PositionRight,
		TargetX:        150,
		TargetY:        100,
		TargetPosition: PositionLeft,
	}

	step := StepPath(p)

	for _, edgeType := range []string{"", "default", "step", "an-unregistered-type"} {
		got := EdgePath(edgeType, p)
		if len(got.Points) != len(step.Points) {
			t.Errorf("type %q has %d points, want %d", edgeType, len(got.Points), len(step.Points))
			continue
		}
		for i, w := range step.Points {
			approxPoint(t, got.Points[i], w.X, w.Y, "point")
		}
	}

	bezier := EdgePath("bezier", p)
	if len(bezier.Points) == len(step.Points) {
		t.Error("the bezier path should not be the same as the step path")
	}

	straight := EdgePath("straight", p)
	if len(straight.Points) != 2 {
		t.Errorf("the straight path has %d points, want 2", len(straight.Points))
	}
}

func TestStepAndSmoothStepShareTheSamePath(t *testing.T) {
	p := PathParams{
		SourceX:        0,
		SourceY:        20,
		SourcePosition: PositionRight,
		TargetX:        150,
		TargetY:        100,
		TargetPosition: PositionLeft,
	}

	// The only difference between them is the corner radius, which is a
	// rendering concern; the underlying path is the same.
	if len(StepPath(p).Points) == 0 || len(SmoothStepPath(p).Points) == 0 {
		t.Fatal("expected a path")
	}
	if SmoothStepPath(p).LabelPos != StepPath(p).LabelPos {
		t.Errorf("label positions differ: %v vs %v", SmoothStepPath(p).LabelPos, StepPath(p).LabelPos)
	}
}

func TestStepSameHandlePositions(t *testing.T) {
	p := PathParams{
		SourceX:        0,
		SourceY:        20,
		SourcePosition: PositionRight,
		TargetX:        100,
		TargetY:        20,
		TargetPosition: PositionRight,
	}

	got := StepPath(p)
	if len(got.Points) < 2 {
		t.Fatalf("expected a path, got %v", got.Points)
	}
	approxPoint(t, got.Points[0], 0, 20, "start")
	approxPoint(t, got.Points[len(got.Points)-1], 100, 20, "end")
}

func TestEdgeCenter(t *testing.T) {
	p := Path{LabelPos: Point{X: 3, Y: 4}}
	if got := EdgeCenter(p); got != p.LabelPos {
		t.Errorf("EdgeCenter = %v, want %v", got, p.LabelPos)
	}
}

func TestIsBetween(t *testing.T) {
	a := Point{X: 0, Y: 0}
	b := Point{X: 5, Y: 0}
	c := Point{X: 10, Y: 0}

	if !isBetween(a, b, c) {
		t.Error("b should be between a and c")
	}
	if isBetween(a, Point{X: 5, Y: 5}, c) {
		t.Error("an off-axis point should not be between a and c")
	}
}

func TestDefaultPathParams(t *testing.T) {
	p := DefaultPathParams(Point{X: 1, Y: 2}, Point{X: 3, Y: 4})
	if p.SourcePosition != PositionRight || p.TargetPosition != PositionLeft {
		t.Errorf("unexpected positions: %v %v", p.SourcePosition, p.TargetPosition)
	}
}

// FuzzEdgePath feeds arbitrary endpoints to the path maths.
//
// The geometry code is where infinities and NaNs appear (REQ-QUAL-024).
func FuzzEdgePath(f *testing.F) {
	f.Add(0.0, 0.0, 10.0, 10.0)
	f.Add(-5.0, 3.5, 100.0, -20.0)
	f.Add(1e9, -1e9, -1e9, 1e9)

	f.Fuzz(func(t *testing.T, sx, sy, tx, ty float64) {
		for _, edgeType := range []string{
			EdgeTypeDefault,
			EdgeTypeBezier,
			EdgeTypeStraight,
			EdgeTypeStep,
			EdgeTypeSmoothStep,
		} {
			params := PathParams{
				SourceX:        sx,
				SourceY:        sy,
				TargetX:        tx,
				TargetY:        ty,
				SourcePosition: PositionRight,
				TargetPosition: PositionLeft,
			}

			path := EdgePath(edgeType, params)

			for _, point := range path.Points {
				if math.IsNaN(point.X) || math.IsNaN(point.Y) ||
					math.IsInf(point.X, 0) || math.IsInf(point.Y, 0) {
					t.Fatalf("the %s path has a bad point: %v", edgeType, point)
				}
			}
		}
	})
}
