package render

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
)

// benchmark_test.go — the benchmarks.

// BenchmarkRender500 measures a full render of a large graph
// (REQ-QUAL-010).
func BenchmarkRender500(b *testing.B) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		b.Fatalf("NewStore: %v", err)
	}
	store.SetSize(120, 40)

	nodes := make([]model.Node, 0, 500)
	edges := make([]model.Edge, 0, 500)
	for i := 0; i < 500; i++ {
		node := model.NewNode(nodeID(i), model.Point{X: float64(i%25) * 12, Y: float64(i/25) * 6}, "N")
		node.WithSize(10, 3)
		nodes = append(nodes, node)

		edges = append(edges, model.NewEdge(edgeID(i), nodeID(i), nodeID((i+1)%500)))
	}

	if err := store.SetNodes(nodes); err != nil {
		b.Fatalf("SetNodes: %v", err)
	}
	if err := store.SetEdges(edges); err != nil {
		b.Fatalf("SetEdges: %v", err)
	}

	r := New(Options{})
	snapshot := store.Snapshot()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Render(snapshot, 120, 40)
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
