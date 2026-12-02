package engine

import (
	"testing"
	"time"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// helpers_test.go — the helpers the tests share.

func newTestStore(t *testing.T) *Store {
	t.Helper()
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	return store
}

func ids(nodes []model.Node) []string {
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, n.ID)
	}
	return out
}

// handleCell returns the screen position of a node's handle.
func handleCell(t *testing.T, store *Store, id string, kind model.HandleType) model.Point {
	t.Helper()

	node, ok := store.Node(id)
	if !ok {
		t.Fatalf("node %s is missing", id)
	}
	handle, ok := node.FindHandle("", kind)
	if !ok {
		t.Fatalf("node %s has no %v handle", id, kind)
	}
	flow := node.HandlePosition(handle)
	return store.Viewport().Project(flow)
}

// testStore returns a store with a canvas and two nodes side by side.
func testStore(t *testing.T) *Store {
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

// screen converts a flow-space point to the screen point that would hit it.
func screen(store *Store, flow model.Point) model.Point {
	return store.Viewport().Project(flow)
}

func down(store *Store, at model.Point) {
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: at.X, Y: at.Y, Button: model.MouseLeft})
}

func move(store *Store, at model.Point) {
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: at.X, Y: at.Y})
}

func up(store *Store, at model.Point) {
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: at.X, Y: at.Y, Button: model.MouseLeft})
}

// eventStore returns a store with two nodes and an edge between them.
func eventStore(t *testing.T) *Store {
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
	if err := store.SetEdges([]model.Edge{model.NewEdge("a-b", "a", "b")}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}
	return store
}

// groupStore returns a store with a group at (100, 100) and a child at
// (10, 4) inside it.
func groupStore(t *testing.T) *Store {
	t.Helper()

	store := newTestStore(t)
	store.SetSize(120, 40)

	group := model.NewNode("group", model.Point{X: 100, Y: 100}, "Group")
	group.WithType(model.GroupType).WithSize(40, 20)

	child := model.NewNode("child", model.Point{X: 10, Y: 4}, "Child")
	child.WithSize(20, 5)
	child.WithParent("group")

	if err := store.SetNodes([]model.Node{group, child}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}
	return store
}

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

// timeoutAfter returns a channel that fires after a short wait.
func timeoutAfter() <-chan time.Time {
	return time.After(5 * time.Second)
}

// mustEdge returns an edge from the store, failing the test if it is missing.
func mustEdge(t *testing.T, store *Store, id string) model.Edge {
	t.Helper()

	edge, ok := store.Edge(id)
	if !ok {
		t.Fatalf("the edge %q is missing", id)
	}
	return edge
}

// mustHandle returns a node's handle of the given type.
func mustHandle(t *testing.T, node model.Node, kind model.HandleType) model.Handle {
	t.Helper()

	handle, ok := node.FindHandle("", kind)
	if !ok {
		t.Fatalf("the node has no %v handle", kind)
	}
	return handle
}

// edgeID returns the id of the edge between two nodes.
func edgeID(i, j int) string {
	return "e" + itoa(i) + "-" + itoa(j)
}

// nodeID returns the id of the i-th benchmark node.
func nodeID(i int) string {
	return "n" + itoa(i)
}

// itoa returns a decimal number as a string.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var digits []byte
	for i > 0 {
		digits = append([]byte{byte('0' + i%10)}, digits...)
		i /= 10
	}
	return string(digits)
}
