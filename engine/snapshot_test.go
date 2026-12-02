package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// snapshot_test.go — the snapshot: what it carries, and what it must not share.

func TestTheSnapshotCarriesTheState(t *testing.T) {
	store := eventStore(t)
	store.SetFocused("a")
	store.SetSelection([]string{"a"}, nil)

	snapshot := store.Snapshot()

	if _, ok := snapshot.Node("a"); !ok {
		t.Error("the snapshot should have the node")
	}
	if _, ok := snapshot.Edge("a-b"); !ok {
		t.Error("the snapshot should have the edge")
	}
	if !snapshot.Selection().HasNode("a") {
		t.Error("the snapshot should have the selection")
	}
	if snapshot.FocusedID() != "a" {
		t.Error("the snapshot should have the focus")
	}
	store.SetChromeFocus(ControlZoomIn.ID())
	snapshot = store.Snapshot()
	if snapshot.ChromeFocus() != ControlZoomIn.ID() {
		t.Error("the snapshot should have the chrome focus")
	}
	if !snapshot.Interactive() {
		t.Error("the snapshot should be interactive")
	}
	if w, h := snapshot.Size(); w != 120 || h != 40 {
		t.Errorf("the snapshot's size is %dx%d", w, h)
	}
}

func TestStoreSnapshotIsACopy(t *testing.T) {
	store := newTestStore(t)
	_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))

	snapshot := store.Snapshot()
	nodes := snapshot.Nodes()
	nodes[0].Label = "Mutated"

	fresh := store.Snapshot()
	if fresh.Nodes()[0].Label != "A" {
		t.Error("mutating the snapshot must not affect the store")
	}
}

// TestTheSnapshotDoesNotShareTheStoresNodes checks that a snapshot cannot be
// changed by a later change to the store.
//
// The connection state names the node the pointer is over. That node is the
// store's own, so a snapshot that kept the pointer would show the store's
// later changes — and a host could write through it into the store
// (REQ-STORE-002).
func TestTheSnapshotDoesNotShareTheStoresNodes(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	from := model.NewNode("from", model.Point{X: 5, Y: 5}, "From")
	from.WithSize(20, 3)
	to := model.NewNode("to", model.Point{X: 45, Y: 5}, "To")
	to.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{from, to}); err != nil {
		t.Fatal(err)
	}

	source, _ := store.Node("from")
	handle, _ := source.FindHandle("", model.HandleSource)
	cell := store.Viewport().Project(source.HandlePosition(handle))

	target, _ := store.Node("to")
	targetHandle, _ := target.FindHandle("", model.HandleTarget)
	targetCell := store.Viewport().Project(target.HandlePosition(targetHandle))

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: cell.X, Y: cell.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: targetCell.X, Y: targetCell.Y})

	snapshot := store.Snapshot()
	state := snapshot.ConnectionState()
	if !state.InProgress {
		t.Fatal("the connection is not in progress")
	}
	if state.ToNode == nil {
		t.Fatal("the connection does not name the node under the pointer")
	}

	before := state.ToNode.Position

	// Move the node the snapshot points at, in place.
	if err := store.UpdateNode(state.ToNode.ID, func(n *model.Node) {
		n.Position = model.Point{X: 999, Y: 999}
	}); err != nil {
		t.Fatal(err)
	}

	after := snapshot.ConnectionState().ToNode.Position
	if after != before {
		t.Errorf("the snapshot's node moved from %v to %v", before, after)
	}
}

// TestTheSnapshotDoesNotShareTheStoresNodeContent checks that the snapshot's
// nodes own their own slices.
func TestTheSnapshotDoesNotShareTheStoresNodeContent(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	node := model.NewNode("a", model.Point{X: 1, Y: 2}, "A")
	node.WithLines("first", "second")
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	snapshot := store.Snapshot()

	stored, _ := store.Node("a")
	stored.Lines[0] = "changed"

	got, _ := snapshot.Node("a")
	if got.Lines[0] != "first" {
		t.Errorf("the snapshot's node lines are %v, want the store's own", got.Lines)
	}
}

// TestTheConnectionStateDoesNotShareTheStoresNodes checks that the store's
// own connection state cannot be written through either.
func TestTheConnectionStateDoesNotShareTheStoresNodes(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	from := model.NewNode("from", model.Point{X: 5, Y: 5}, "From")
	from.WithSize(20, 3)
	to := model.NewNode("to", model.Point{X: 45, Y: 5}, "To")
	to.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{from, to}); err != nil {
		t.Fatal(err)
	}

	source, _ := store.Node("from")
	handle, _ := source.FindHandle("", model.HandleSource)
	cell := store.Viewport().Project(source.HandlePosition(handle))

	target, _ := store.Node("to")
	targetHandle, _ := target.FindHandle("", model.HandleTarget)
	targetCell := store.Viewport().Project(target.HandlePosition(targetHandle))

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: cell.X, Y: cell.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: targetCell.X, Y: targetCell.Y})

	state := store.ConnectionState()
	if state.ToNode == nil {
		t.Fatal("the connection does not name the node under the pointer")
	}

	state.ToNode.ID = "hijacked"

	again := store.ConnectionState()
	if again.ToNode == nil || again.ToNode.ID == "hijacked" {
		t.Error("the store's node was changed through the connection state")
	}
}
