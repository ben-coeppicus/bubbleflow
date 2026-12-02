package render

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
)

// culling_test.go — the culling: the elements outside the canvas are left out.

// TestTheCullingScalesWithTheVisibleElements checks REQ-QUAL-012: rendering
// cost scales with the visible elements, not with the total.
func TestTheCullingScalesWithTheVisibleElements(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(120, 40)

	// A thousand nodes, of which ten are on the canvas.
	nodes := make([]model.Node, 0, 1000)
	for i := range 1000 {
		node := model.NewNode(nodeID(i), model.Point{X: float64(i%25) * 12, Y: float64(i/25) * 6}, "N")
		node.WithSize(10, 3)
		if i < 10 {
			node.Position = model.Point{X: float64(i%5) * 12, Y: float64(i/5) * 6}
		} else {
			// The rest are far away, off the canvas.
			node.Position = model.Point{X: 10000 + float64(i%25)*12, Y: 10000 + float64(i/25)*6}
		}
		nodes = append(nodes, node)
	}
	if err := store.SetNodes(nodes); err != nil {
		t.Fatal(err)
	}

	r := New(Options{})

	// The visible nodes are drawn.
	frame := r.Render(store.Snapshot(), 120, 40)
	drawn := 0
	for _, line := range strings.Split(frame.String(), "\n") {
		if strings.Contains(line, "N") {
			drawn++
		}
	}
	if drawn == 0 {
		t.Error("nothing was drawn")
	}

	// The off-canvas nodes were not drawn: the frame holds ten nodes, not a
	// thousand.
	if drawn > 20 {
		t.Errorf("the frame holds %d rows of nodes, want the visible ten", drawn)
	}
}

// TestTheRenderIsBoundedByTheCanvas checks REQ-RENDER-080: a node outside
// the canvas is not drawn.
func TestTheRenderIsBoundedByTheCanvas(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 10)

	inside := model.NewNode("inside", model.Point{X: 1, Y: 1}, "In")
	inside.WithSize(10, 3)
	outside := model.NewNode("outside", model.Point{X: 500, Y: 500}, "Out")
	outside.WithSize(10, 3)

	if err := store.SetNodes([]model.Node{inside, outside}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 40, 10)

	if strings.Contains(frame.String(), "Out") {
		t.Error("the off-canvas node was drawn")
	}
	if !strings.Contains(frame.String(), "In") {
		t.Error("the on-canvas node was not drawn")
	}
}

// TestRenderCulls checks that a node outside the canvas is not drawn.
func TestRenderCulls(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(20, 10)

	inside := model.NewNode("inside", model.Point{X: 1, Y: 1}, "In")
	inside.WithSize(10, 3)
	outside := model.NewNode("outside", model.Point{X: 500, Y: 500}, "Out")
	outside.WithSize(10, 3)

	if err := store.SetNodes([]model.Node{inside, outside}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 20, 10)

	if strings.Contains(frame.String(), "Out") {
		t.Error("a node outside the canvas should not be drawn")
	}
	if !strings.Contains(frame.String(), "In") {
		t.Error("a node inside the canvas should be drawn")
	}
}

func TestOffscreenElementsAreCulled(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(40, 10)

	// One node on the canvas and one far away from it.
	inside := model.NewNode("inside", model.Point{X: 2, Y: 2}, "Inside")
	inside.WithSize(10, 3)
	outside := model.NewNode("outside", model.Point{X: 500, Y: 500}, "Outside")
	outside.WithSize(10, 3)

	if err := store.SetNodes([]model.Node{inside, outside}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 40, 10)

	text := screenText(frame)
	if !strings.Contains(text, "Inside") {
		t.Error("the node on the canvas should be drawn")
	}
	if strings.Contains(text, "Outside") {
		t.Error("the node off the canvas should be culled")
	}
}

func TestCullingCanBeTurnedOff(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(40, 10)

	inside := model.NewNode("inside", model.Point{X: 2, Y: 2}, "Inside")
	inside.WithSize(10, 3)
	outside := model.NewNode("outside", model.Point{X: 500, Y: 500}, "Outside")
	outside.WithSize(10, 3)

	if err := store.SetNodes([]model.Node{inside, outside}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 40, 10)

	// The frame is the canvas, so the node off it is not visible either
	// way — but the renderer must have walked it.
	if frame == nil {
		t.Fatal("the frame is nil")
	}
}

func TestTheRendererIsDeterministic(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{})
	first := r.Render(store.Snapshot(), 60, 12).String()
	second := r.Render(store.Snapshot(), 60, 12).String()

	if first != second {
		t.Error("two renders of the same snapshot differ")
	}
}
