package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// The keyboard-only gestures: connecting, reconnecting and resizing. Every
// pointer gesture has a keyboard equivalent, because the keyboard model has to
// be complete on its own (REQ-QUAL-030).

// keyStore returns a store with two nodes side by side.
func keyStore(t *testing.T) *Store {
	t.Helper()

	store := newTestStore(t)
	store.SetSize(120, 40)

	a := model.NewNode("a", model.Point{X: 10, Y: 5}, "A")
	a.WithSize(20, 5)
	b := model.NewNode("b", model.Point{X: 60, Y: 5}, "B")
	b.WithSize(20, 5)

	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}
	return store
}

// press sends a key to the store.
func press(store *Store, key string) {
	store.HandleKey(model.KeyEvent{Key: key})
}

func TestKeyboardConnectCreatesAnEdge(t *testing.T) {
	store := keyStore(t)

	// Focus the first node, start a connection, move the focus, finish it.
	press(store, "tab")
	if store.FocusedID() != "a" {
		t.Fatalf("focused id = %q, want %q", store.FocusedID(), "a")
	}

	press(store, "c")
	press(store, "tab")
	if store.FocusedID() != "b" {
		t.Fatalf("focused id = %q, want %q", store.FocusedID(), "b")
	}

	press(store, "c")

	edges := store.Edges()
	if len(edges) != 1 {
		t.Fatalf("got %d edges, want 1", len(edges))
	}
	if edges[0].Source != "a" || edges[0].Target != "b" {
		t.Errorf("edge = %s -> %s, want a -> b", edges[0].Source, edges[0].Target)
	}
}

func TestKeyboardConnectCanBeCancelled(t *testing.T) {
	store := keyStore(t)

	press(store, "tab")
	press(store, "c")
	press(store, "esc")
	press(store, "tab")
	press(store, "c")

	if edges := store.Edges(); len(edges) != 0 {
		t.Errorf("got %d edges, want 0: the connection should have been cancelled", len(edges))
	}
}

func TestKeyboardConnectRespectsTheValidator(t *testing.T) {
	store := keyStore(t)

	store.opts.Events.IsValidConnection = func(conn model.Connection) bool {
		return conn.Source != conn.Target
	}

	press(store, "tab")
	press(store, "c")
	press(store, "c") // the same node is still focused, so this is a self-connection

	if edges := store.Edges(); len(edges) != 0 {
		t.Errorf("got %d edges, want 0: the validator should have refused it", len(edges))
	}
}

func TestKeyboardReconnectMovesAnEdge(t *testing.T) {
	store := keyStore(t)

	if err := store.SetEdges([]model.Edge{model.NewEdge("a-b", "a", "b")}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	// Focus the edge, detach its target, focus a node, re-attach it.
	press(store, "tab")
	press(store, "tab")
	press(store, "tab")
	if store.FocusedID() != "a-b" {
		t.Fatalf("focused id = %q, want %q", store.FocusedID(), "a-b")
	}

	press(store, "r")
	press(store, "tab") // back to node a
	press(store, "r")

	edges := store.Edges()
	if len(edges) != 1 {
		t.Fatalf("got %d edges, want 1", len(edges))
	}
	if edges[0].Target != "a" {
		t.Errorf("edge target = %q, want %q", edges[0].Target, "a")
	}
}

func TestKeyboardResizeChangesTheSize(t *testing.T) {
	store := keyStore(t)

	press(store, "tab")
	if store.FocusedID() != "a" {
		t.Fatalf("focused id = %q, want %q", store.FocusedID(), "a")
	}

	before := store.Nodes()[0].EffectiveSize()

	press(store, "s")
	press(store, "right")
	press(store, "down")

	after := store.Nodes()[0].EffectiveSize()
	if after.Width != before.Width+1 {
		t.Errorf("width = %v, want %v", after.Width, before.Width+1)
	}
	if after.Height != before.Height+1 {
		t.Errorf("height = %v, want %v", after.Height, before.Height+1)
	}
}

func TestKeyboardResizeTurnsOffAgain(t *testing.T) {
	store := keyStore(t)

	press(store, "tab")

	press(store, "s")
	press(store, "s")

	position := store.Nodes()[0].Position
	size := store.Nodes()[0].EffectiveSize()

	press(store, "right")

	if got := store.Nodes()[0].Position; got == position {
		t.Errorf("position = %+v, want it to change: the arrow key should move the node again", got)
	}
	if got := store.Nodes()[0].EffectiveSize(); got != size {
		t.Errorf("size = %+v, want %+v: the arrow key should not resize the node", got, size)
	}
}

func TestKeyboardConnectIsNotConsumedWithoutAFocusedNode(t *testing.T) {
	store := keyStore(t)

	if store.HandleKey(model.KeyEvent{Key: "c"}) {
		t.Error("the connect key should not be consumed when nothing is focused")
	}
}
