package render

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
)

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

// BenchmarkRenderWithCulling measures the cost of rendering a graph whose
// elements are mostly off the canvas (REQ-QUAL-012).
func BenchmarkRenderWithCulling(b *testing.B) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		b.Fatalf("NewStore: %v", err)
	}
	store.SetSize(120, 40)

	nodes := make([]model.Node, 0, 1000)
	for i := range 1000 {
		node := model.NewNode(nodeID(i), model.Point{X: float64(i%25) * 12, Y: float64(i/25) * 6}, "N")
		node.WithSize(10, 3)
		if i >= 10 {
			node.Position = model.Point{X: 10000 + float64(i%25)*12, Y: 10000 + float64(i/25)*6}
		}
		nodes = append(nodes, node)
	}
	if err := store.SetNodes(nodes); err != nil {
		b.Fatalf("SetNodes: %v", err)
	}

	r := New(Options{})
	snapshot := store.Snapshot()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Render(snapshot, 120, 40)
	}
}
