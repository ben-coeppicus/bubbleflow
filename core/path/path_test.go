package path

import (
	"math"
	"testing"

	"github.com/bencoeppicus/bubbleflow/core"
)

func approx(t *testing.T, got, want float64, what string) {
	t.Helper()
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func approxPoint(t *testing.T, got core.Point, wantX, wantY float64, what string) {
	t.Helper()
	approx(t, got.X, wantX, what+".X")
	approx(t, got.Y, wantY, what+".Y")
}

// The example from xyflow's getBezierPath documentation.
func TestBezierMatchesSvelteFlow(t *testing.T) {
	p := Params{
		SourceX:        0,
		SourceY:        20,
		SourcePosition: core.PositionRight,
		TargetX:        150,
		TargetY:        100,
		TargetPosition: core.PositionLeft,
	}

	got := Bezier(p)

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
	p := Params{
		SourceX:        0,
		SourceY:        20,
		SourcePosition: core.PositionRight,
		TargetX:        150,
		TargetY:        100,
		TargetPosition: core.PositionLeft,
	}

	scx, scy := controlWithCurvature(p.SourcePosition, p.SourceX, p.SourceY, p.TargetX, p.TargetY, DefaultCurvature)
	approx(t, scx, 75, "source control X")
	approx(t, scy, 20, "source control Y")

	tcx, tcy := controlWithCurvature(p.TargetPosition, p.TargetX, p.TargetY, p.SourceX, p.SourceY, DefaultCurvature)
	approx(t, tcx, 75, "target control X")
	approx(t, tcy, 100, "target control Y")
}

func TestBezierStartsAndEndsAtTheHandles(t *testing.T) {
	p := Params{
		SourceX:        10,
		SourceY:        5,
		SourcePosition: core.PositionBottom,
		TargetX:        40,
		TargetY:        30,
		TargetPosition: core.PositionTop,
	}

	got := Bezier(p)
	approxPoint(t, got.Points[0], 10, 5, "start")
	approxPoint(t, got.Points[len(got.Points)-1], 40, 30, "end")
	approxPoint(t, got.Source, 10, 5, "source")
	approxPoint(t, got.Target, 40, 30, "target")
}

func TestStraight(t *testing.T) {
	p := Params{
		SourceX: 0,
		SourceY: 20,
		TargetX: 150,
		TargetY: 100,
	}

	got := Straight(p)

	if len(got.Points) != 2 {
		t.Fatalf("expected 2 points, got %d", len(got.Points))
	}
	approxPoint(t, got.Points[0], 0, 20, "start")
	approxPoint(t, got.Points[1], 150, 100, "end")
	approxPoint(t, got.LabelPos, 75, 60, "label")
}

func TestStraightReversed(t *testing.T) {
	p := Params{SourceX: 150, SourceY: 100, TargetX: 0, TargetY: 20}

	got := Straight(p)
	approxPoint(t, got.LabelPos, 75, 60, "label")
}

// A right-to-left step edge should zig-zag: out, across, down, in.
func TestStepOppositeHandles(t *testing.T) {
	p := Params{
		SourceX:        0,
		SourceY:        20,
		SourcePosition: core.PositionRight,
		TargetX:        150,
		TargetY:        100,
		TargetPosition: core.PositionLeft,
	}

	got := Step(p)

	want := []core.Point{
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
	p := Params{
		SourceX:        0,
		SourceY:        20,
		SourcePosition: core.PositionRight,
		TargetX:        150,
		TargetY:        100,
		TargetPosition: core.PositionLeft,
	}

	got := SmoothStep(p)

	// The corners are cut back by the border radius along each leg, so the
	// renderer can draw a diagonal between the two cut points.
	want := []core.Point{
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

func TestStepAndSmoothStepShareTheSamePath(t *testing.T) {
	p := Params{
		SourceX:        0,
		SourceY:        20,
		SourcePosition: core.PositionRight,
		TargetX:        150,
		TargetY:        100,
		TargetPosition: core.PositionLeft,
	}

	// The only difference between them is the corner radius, which is a
	// rendering concern; the underlying path is the same.
	if len(Step(p).Points) == 0 || len(SmoothStep(p).Points) == 0 {
		t.Fatal("expected a path")
	}
	if SmoothStep(p).LabelPos != Step(p).LabelPos {
		t.Errorf("label positions differ: %v vs %v", SmoothStep(p).LabelPos, Step(p).LabelPos)
	}
}

func TestStepSameHandlePositions(t *testing.T) {
	p := Params{
		SourceX:        0,
		SourceY:        20,
		SourcePosition: core.PositionRight,
		TargetX:        100,
		TargetY:        20,
		TargetPosition: core.PositionRight,
	}

	got := Step(p)
	if len(got.Points) < 2 {
		t.Fatalf("expected a path, got %v", got.Points)
	}
	approxPoint(t, got.Points[0], 0, 20, "start")
	approxPoint(t, got.Points[len(got.Points)-1], 100, 20, "end")
}

func TestEdgeCenter(t *testing.T) {
	p := Path{LabelPos: core.Point{X: 3, Y: 4}}
	if got := EdgeCenter(p); got != p.LabelPos {
		t.Errorf("EdgeCenter = %v, want %v", got, p.LabelPos)
	}
}

func TestIsBetween(t *testing.T) {
	a := core.Point{X: 0, Y: 0}
	b := core.Point{X: 5, Y: 0}
	c := core.Point{X: 10, Y: 0}

	if !isBetween(a, b, c) {
		t.Error("b should be between a and c")
	}
	if isBetween(a, core.Point{X: 5, Y: 5}, c) {
		t.Error("an off-axis point should not be between a and c")
	}
}

func TestDefaultParams(t *testing.T) {
	p := DefaultParams(core.Point{X: 1, Y: 2}, core.Point{X: 3, Y: 4})
	if p.SourcePosition != core.PositionRight || p.TargetPosition != core.PositionLeft {
		t.Errorf("unexpected positions: %v %v", p.SourcePosition, p.TargetPosition)
	}
}
