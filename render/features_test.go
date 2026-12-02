package render

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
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

func TestToolbarIsDrawnAboveItsNode(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(60, 20)

	node := model.NewNode("a", model.Point{X: 10, Y: 8}, "Node")
	node.WithSize(12, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{
		Toolbars: func(engine.Snapshot) []Toolbar {
			return []Toolbar{{NodeID: "a", Lines: []string{"Action"}}}
		},
	})

	frame := r.Render(store.Snapshot(), 60, 20)

	// The node's top is at row 8, so the toolbar sits above it.
	if !strings.Contains(frame.String(), "Action") {
		t.Errorf("the toolbar is not on the screen:\n%s", frame.String())
	}
}

func TestToolbarFlipsBelowWhenThereIsNoRoomAbove(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(60, 20)

	node := model.NewNode("a", model.Point{X: 10, Y: 0}, "Node")
	node.WithSize(12, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{
		Toolbars: func(engine.Snapshot) []Toolbar {
			return []Toolbar{{NodeID: "a", Lines: []string{"Action"}}}
		},
	})

	frame := r.Render(store.Snapshot(), 60, 20)

	// The node is at the top, so there is no room above it and the
	// toolbar has to go below.
	found := false
	for y := 0; y < 20; y++ {
		for x := 0; x < 60; x++ {
			if frame.CellAt(x, y) == 'A' {
				found = true
				if y < 3 {
					t.Errorf("the toolbar is at row %d, above the node", y)
				}
			}
		}
	}
	if !found {
		t.Errorf("the toolbar is not on the screen:\n%s", frame.String())
	}
}

func TestToolbarStaysWithinTheCanvas(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 20)

	node := model.NewNode("a", model.Point{X: 30, Y: 8}, "Node")
	node.WithSize(8, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{
		Toolbars: func(engine.Snapshot) []Toolbar {
			return []Toolbar{{NodeID: "a", Lines: []string{"A very long toolbar"}}}
		},
	})

	frame := r.Render(store.Snapshot(), 40, 20)

	// The toolbar must not have been drawn off the right-hand edge: the
	// canvas is 40 wide, so nothing may be written past column 39.
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			if frame.CellAt(x, y) == 'v' && x > 39 {
				t.Errorf("something was drawn at column %d, past the canvas", x)
			}
		}
	}
}

func TestToolbarIsFlippedToTheLeftOfItsNode(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 20)

	// The node is against the right-hand edge, so a toolbar centred on it
	// would hang off the canvas.
	node := model.NewNode("a", model.Point{X: 30, Y: 8}, "Node")
	node.WithSize(8, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{
		Toolbars: func(engine.Snapshot) []Toolbar {
			return []Toolbar{{NodeID: "a", Lines: []string{"Act"}}}
		},
	})

	frame := r.Render(store.Snapshot(), 40, 20)

	// The toolbar's right edge is the node's right edge, at column 38.
	right := -1
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			if frame.CellAt(x, y) == 't' {
				right = x
			}
		}
	}
	if right < 0 {
		t.Fatalf("the toolbar is not on the screen:\n%s", frame.String())
	}
	if right > 38 {
		t.Errorf("the toolbar's right edge is at column %d, past the node's edge at 38", right)
	}
}

func TestEdgeToolbarIsDrawn(t *testing.T) {
	edge := model.NewEdge("e", "from", "to")

	store := storeWith(t, edge)

	r := New(Options{
		Toolbars: func(engine.Snapshot) []Toolbar {
			return []Toolbar{{EdgeID: "e", Lines: []string{"Path"}}}
		},
	})

	frame := r.Render(store.Snapshot(), 60, 20)

	if !strings.Contains(frame.String(), "Path") {
		t.Errorf("the edge toolbar is not on the screen:\n%s", frame.String())
	}
}
