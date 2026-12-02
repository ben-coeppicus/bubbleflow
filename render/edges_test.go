package render

import (
	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"strings"
	"testing"
)

// storeWith builds a store with a single edge between two nodes.
func storeWith(t *testing.T, edge model.Edge) *engine.Store {
	t.Helper()

	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	from := model.NewNode("from", model.Point{X: 2, Y: 4}, "From")
	from.WithSize(10, 3)
	to := model.NewNode("to", model.Point{X: 40, Y: 4}, "To")
	to.WithSize(10, 3)

	if err := store.SetNodes([]model.Node{from, to}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}
	if err := store.SetEdges([]model.Edge{edge}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	return store
}

func render(t *testing.T, store *engine.Store) string {
	t.Helper()

	r := New(Options{})
	return r.Render(store.Snapshot(), 60, 20).String()
}

// TestTheEdgeLabelIsHiddenBelowTheThreshold checks REQ-MODEL-033 and
// REQ-VIEW-016.
func TestTheEdgeLabelIsHiddenBelowTheThreshold(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(60, 12)

	from := model.NewNode("from", model.Point{X: 2, Y: 4}, "From")
	from.WithSize(10, 3)
	to := model.NewNode("to", model.Point{X: 40, Y: 4}, "To")
	to.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{from, to}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{
		{ID: "e", Source: "from", Target: "to", Label: "label"},
	}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{})

	// Above the threshold, the label is drawn.
	above := r.Render(store.Snapshot(), 60, 12).String()
	if !strings.Contains(above, "label") {
		t.Errorf("the edge label was not drawn:\n%s", above)
	}

	// Below it, it is not.
	store.SetViewport(model.Viewport{Zoom: 0.5})
	below := r.Render(store.Snapshot(), 60, 12).String()
	if strings.Contains(below, "label") {
		t.Errorf("the edge label was drawn below the threshold:\n%s", below)
	}
}

func TestTheEdgeLabelIsDrawn(t *testing.T) {
	store := buildStore(t, 60, 12)

	edge := model.NewEdge("e", "build", "deploy")
	edge.Label = "yes"
	if err := store.SetEdges([]model.Edge{edge}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 12)

	if !strings.Contains(screenText(frame), "yes") {
		t.Error("the edge's label should be drawn")
	}
}

func TestMarkerEndIsDrawn(t *testing.T) {
	edge := model.NewEdge("e", "from", "to")
	edge.MarkerEnd = &model.Marker{Type: model.MarkerArrowClosed}

	text := render(t, storeWith(t, edge))

	if !strings.Contains(text, "▶") {
		t.Errorf("the marker is not on the screen:\n%s", text)
	}
}

func TestMarkerStartIsDrawn(t *testing.T) {
	edge := model.NewEdge("e", "from", "to")
	edge.MarkerStart = &model.Marker{Type: model.MarkerArrow}

	text := render(t, storeWith(t, edge))

	if !strings.Contains(text, ">") {
		t.Errorf("the marker is not on the screen:\n%s", text)
	}
}

func TestMarkerSitsOutsideTheNode(t *testing.T) {
	edge := model.NewEdge("e", "from", "to")
	edge.MarkerEnd = &model.Marker{Type: model.MarkerArrowClosed}

	store := storeWith(t, edge)
	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	// The target node's left border is at column 40. The marker has to sit
	// to the left of it, not on it.
	found := -1
	for x := 0; x < 60; x++ {
		if frame.CellAt(x, 5) == '▶' {
			found = x
			break
		}
	}
	if found < 0 {
		t.Fatal("the marker is not on the screen")
	}
	if found >= 40 {
		t.Errorf("the marker is at column %d, on or past the node's border at 40", found)
	}
}

func TestMarkerPointsAlongTheEdge(t *testing.T) {
	// An edge that goes downwards should have a marker that points down.
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(60, 20)

	// The edge leaves the source at its bottom and arrives at the target at
	// its top, so it runs straight down the screen.
	from := model.NewNode("from", model.Point{X: 2, Y: 2}, "From")
	from.WithSize(10, 3)
	from.SourcePosition = model.PositionBottom

	to := model.NewNode("to", model.Point{X: 2, Y: 12}, "To")
	to.WithSize(10, 3)
	to.TargetPosition = model.PositionTop

	if err := store.SetNodes([]model.Node{from, to}); err != nil {
		t.Fatal(err)
	}

	edge := model.NewEdge("e", "from", "to")
	edge.MarkerEnd = &model.Marker{Type: model.MarkerArrowClosed}
	if err := store.SetEdges([]model.Edge{edge}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	found := false
	for y := 0; y < 20; y++ {
		for x := 0; x < 60; x++ {
			if frame.CellAt(x, y) == '▼' {
				found = true
			}
		}
	}
	if !found {
		t.Errorf("the marker does not point down:\n%s", frame.String())
	}
}

func TestNoMarkerIsDrawnByDefault(t *testing.T) {
	text := render(t, storeWith(t, model.NewEdge("e", "from", "to")))

	if strings.Contains(text, "▶") || strings.Contains(text, "◆") {
		t.Errorf("a marker was drawn without one being asked for:\n%s", text)
	}
}

func TestAnimatedEdgeIsDashed(t *testing.T) {
	edge := model.NewEdge("e", "from", "to")
	edge.Animated = true

	store := storeWith(t, edge)
	r := New(Options{})

	// The dash pattern alternates, so the path is not continuous.
	frame := r.RenderFrame(store.Snapshot(), 60, 20, 0)

	blanks := 0
	for x := 12; x < 40; x++ {
		if frame.CellAt(x, 5) == ' ' {
			blanks++
		}
	}
	if blanks == 0 {
		t.Errorf("the animated edge is not dashed:\n%s", frame.String())
	}
}

func TestDashPhaseShiftsThePattern(t *testing.T) {
	edge := model.NewEdge("e", "from", "to")
	edge.Animated = true

	store := storeWith(t, edge)
	r := New(Options{})

	first := r.RenderFrame(store.Snapshot(), 60, 20, 0).String()
	second := r.RenderFrame(store.Snapshot(), 60, 20, 1).String()

	if first == second {
		t.Error("the dash phase does not change the drawing")
	}
}

func TestStaticEdgeIsNotDashed(t *testing.T) {
	store := storeWith(t, model.NewEdge("e", "from", "to"))
	r := New(Options{})

	frame := r.RenderFrame(store.Snapshot(), 60, 20, 0)

	blanks := 0
	for x := 12; x < 40; x++ {
		if frame.CellAt(x, 5) == ' ' {
			blanks++
		}
	}
	if blanks != 0 {
		t.Errorf("a static edge is dashed:\n%s", frame.String())
	}
}

func TestTheArrowDirection(t *testing.T) {
	if arrowDirection(1, 0) != arrowEast {
		t.Error("a step to the east points east")
	}
	if arrowDirection(-1, 0) != arrowWest {
		t.Error("a step to the west points west")
	}
	if arrowDirection(0, 1) != arrowSouth {
		t.Error("a step to the south points south")
	}
	if arrowDirection(0, -1) != arrowNorth {
		t.Error("a step to the north points north")
	}
	if arrowDirection(0, 0) != arrowEast {
		t.Error("a step of no distance points east")
	}
}

func TestTheStylesAreSorted(t *testing.T) {
	values := []string{"c", "a", "b"}
	sortStrings(values)

	if values[0] != "a" || values[1] != "b" || values[2] != "c" {
		t.Errorf("the values are %v, want them sorted", values)
	}
}

func TestACustomEdgeRendererGetsTheDefaultPath(t *testing.T) {
	store := buildStore(t, 60, 12)

	seen := 0

	r := New(Options{})
	r.RegisterEdgeType("custom", func(ctx EdgeRenderContext) EdgeGeometry {
		seen++
		if len(ctx.Path.Points) == 0 {
			t.Error("the renderer should have been given the default path")
		}
		return EdgeGeometry{Points: ctx.Path.Points, LabelPos: ctx.Path.LabelPos}
	})

	edge := model.NewEdge("e", "build", "deploy")
	edge.Type = "custom"
	if err := store.SetEdges([]model.Edge{edge}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	r.Render(store.Snapshot(), 60, 12)

	if seen == 0 {
		t.Error("the custom renderer was not called")
	}
}
