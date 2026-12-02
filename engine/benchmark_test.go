package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// benchmark_test.go — the benchmarks.

// BenchmarkHandlePointerDrag500 measures the interaction latency with a large
// graph (REQ-QUAL-011).
func BenchmarkHandlePointerDrag500(b *testing.B) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		b.Fatalf("NewStore: %v", err)
	}
	store.SetSize(120, 40)

	nodes := make([]model.Node, 0, 500)
	for i := 0; i < 500; i++ {
		node := model.NewNode(nodeID(i), model.Point{X: float64(i%25) * 12, Y: float64(i/25) * 6}, "N")
		node.WithSize(10, 3)
		nodes = append(nodes, node)
	}
	if err := store.SetNodes(nodes); err != nil {
		b.Fatalf("SetNodes: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 15, Y: 6})
		store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 25, Y: 6})
		store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 25, Y: 6})
	}
}
