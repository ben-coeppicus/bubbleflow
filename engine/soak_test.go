package engine

import (
	"runtime"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// soak_test.go — the bounds: the heap and the path cache.

// The soak test runs many frames and checks that the heap does not grow
// without bound (REQ-QUAL-013).
func TestTheHeapDoesNotGrowWithoutBound(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(120, 40)

	nodes := make([]model.Node, 0, 100)
	for i := 0; i < 100; i++ {
		node := model.NewNode(nodeID(i), model.Point{X: float64(i%10) * 12, Y: float64(i/10) * 6}, "N")
		node.WithSize(10, 3)
		nodes = append(nodes, node)
	}
	if err := store.SetNodes(nodes); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	// Warm the heap up, so that the first measurement is not the one that
	// pays for the allocations.
	for i := 0; i < 100; i++ {
		store.Snapshot()
	}

	var before runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)

	for i := 0; i < 10000; i++ {
		store.Snapshot()
	}

	var after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&after)

	// The heap may grow by the size of the snapshots the loop kept alive,
	// but not by orders of magnitude.
	growth := int64(after.HeapAlloc) - int64(before.HeapAlloc)
	if growth > 8*1024*1024 {
		t.Errorf("the heap grew by %d bytes over 10 000 frames", growth)
	}
}

// TestTheEdgePathCacheIsBounded checks REQ-QUAL-013: the cache of edge paths
// is bounded by the number of edges.
func TestTheEdgePathCacheIsBounded(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(120, 40)

	nodes := make([]model.Node, 0, 20)
	for i := 0; i < 20; i++ {
		node := model.NewNode(nodeID(i), model.Point{X: float64(i%5) * 12, Y: float64(i/5) * 6}, "N")
		node.WithSize(10, 3)
		nodes = append(nodes, node)
	}
	if err := store.SetNodes(nodes); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	edges := make([]model.Edge, 0, 40)
	for i := 0; i < 20; i++ {
		for j := i + 1; j < 20; j++ {
			edges = append(edges, model.NewEdge(edgeID(i, j), nodeID(i), nodeID(j)))
		}
	}
	if err := store.SetEdges(edges); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	// Every edge's path is computed, and the cache holds one path per
	// edge — no more.
	for _, edge := range edges {
		if _, ok := store.edgePathLocked(edge); !ok {
			t.Fatalf("the edge %q has no path", edge.ID)
		}
	}

	if len(store.edgePaths) > len(edges) {
		t.Errorf("the cache holds %d paths for %d edges", len(store.edgePaths), len(edges))
	}

	// A change throws the cache away, so it does not grow without bound.
	if err := store.UpdateNode(nodeID(0), func(n *model.Node) {
		n.Position = model.Point{X: 1, Y: 1}
	}); err != nil {
		t.Fatal(err)
	}

	for _, edge := range edges {
		store.edgePathLocked(edge)
	}
	if len(store.edgePaths) > len(edges) {
		t.Errorf("the cache holds %d paths for %d edges after a change",
			len(store.edgePaths), len(edges))
	}
}

// TestThePathCacheIsInvalidated checks REQ-QUAL-014: a stale path is never
// served.
func TestThePathCacheIsInvalidated(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	a := model.NewNode("a", model.Point{X: 0, Y: 0}, "A")
	a.WithSize(10, 3)
	b := model.NewNode("b", model.Point{X: 40, Y: 0}, "B")
	b.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}

	before, ok := store.edgePathLocked(mustEdge(t, store, "e"))
	if !ok {
		t.Fatal("the edge has no path")
	}

	// Moving the target changes the path.
	if err := store.UpdateNode("b", func(n *model.Node) {
		n.Position = model.Point{X: 60, Y: 0}
	}); err != nil {
		t.Fatal(err)
	}

	after, ok := store.edgePathLocked(mustEdge(t, store, "e"))
	if !ok {
		t.Fatal("the edge has no path")
	}
	if before.Points[len(before.Points)-1] == after.Points[len(after.Points)-1] {
		t.Error("the cached path was not invalidated")
	}
}
