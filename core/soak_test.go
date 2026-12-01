package core

import (
	"runtime"
	"testing"
	"time"
)

// The soak test runs many frames and checks that the heap does not grow
// without bound (REQ-QUAL-013).
func TestTheHeapDoesNotGrowWithoutBound(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(120, 40)

	nodes := make([]Node, 0, 100)
	for i := 0; i < 100; i++ {
		node := NewNode(nodeID(i), Point{X: float64(i%10) * 12, Y: float64(i/10) * 6}, "N")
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

// TestTheAutoPanDoesNotRunWithoutAGesture checks that the tick is cheap
// when nothing is in progress.
func TestTheAutoPanDoesNotRunWithoutAGesture(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(120, 40)

	if store.Tick(16 * time.Millisecond) {
		t.Error("the tick should do nothing without a gesture")
	}
}

// TestTwoActionsCannotShareAKey checks the key map's consistency.
func TestTwoActionsCannotShareAKey(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.KeyMap.Connect = []string{"x"}
	opts.Interaction.KeyMap.Reconnect = []string{"x"}

	if _, err := NewStore(opts); err == nil {
		t.Error("two actions bound to the same key should be rejected")
	}
}

// TestTheDefaultKeyMapHasNoConflicts checks the shipped key map.
func TestTheDefaultKeyMapHasNoConflicts(t *testing.T) {
	if _, err := NewStore(DefaultOptions()); err != nil {
		t.Errorf("the default key map has a conflict: %v", err)
	}
}
