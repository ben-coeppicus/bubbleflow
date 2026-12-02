package engine

import (
	"math"
	"math/rand"
	"testing"
	"time"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// The quality tests cover the non-functional bar: the invariants, the
// determinism, the frame budget and the interaction latency.

// TestInvariantsHoldAfterRandomOperations applies a randomised sequence of
// operations and asserts the structural invariants after each one
// (REQ-QUAL-002).
func TestInvariantsHoldAfterRandomOperations(t *testing.T) {
	rng := rand.New(rand.NewSource(20261130))

	for round := 0; round < 40; round++ {
		store := newTestStore(t)
		store.SetSize(120, 40)

		for step := 0; step < 40; step++ {
			applyRandomOperation(rng, store)
			assertInvariants(t, store)
		}
	}
}

// applyRandomOperation applies one random operation to the store.
func applyRandomOperation(rng *rand.Rand, store *Store) {
	nodes := store.Nodes()

	switch rng.Intn(8) {
	case 0:
		id := randomID(rng, "n")
		node := model.NewNode(id, model.Point{X: rng.Float64() * 100, Y: rng.Float64() * 40}, "N")
		node.WithSize(4+rng.Float64()*20, 3+rng.Float64()*8)
		_ = store.AddNode(node)

	case 1:
		if len(nodes) > 0 {
			_ = store.RemoveNode(nodes[rng.Intn(len(nodes))].ID)
		}

	case 2:
		if len(nodes) > 1 {
			a := nodes[rng.Intn(len(nodes))]
			b := nodes[rng.Intn(len(nodes))]
			_ = store.AddEdge(model.NewEdge(randomID(rng, "e"), a.ID, b.ID))
		}

	case 3:
		if len(nodes) > 0 {
			node := nodes[rng.Intn(len(nodes))]
			_ = store.UpdateNode(node.ID, func(n *model.Node) {
				n.Position = model.Point{X: rng.Float64() * 100, Y: rng.Float64() * 40}
			})
		}

	case 4:
		if len(nodes) > 0 {
			node := nodes[rng.Intn(len(nodes))]
			store.SetSelection([]string{node.ID}, nil)
		}

	case 5:
		store.PanBy(rng.Float64()*20-10, rng.Float64()*20-10)

	case 6:
		store.HandleKey(model.KeyEvent{Key: randomKey(rng)})

	case 7:
		store.HandlePointer(model.PointerEvent{
			Kind:   model.PointerKind(rng.Intn(5)),
			Button: model.MouseButton(rng.Intn(3)),
			X:      rng.Float64() * 120,
			Y:      rng.Float64() * 40,
			Mods:   model.Modifiers(rng.Intn(4)),
		})
	}
}

// randomID returns an id that is unlikely to collide.
func randomID(rng *rand.Rand, prefix string) string {
	return prefix + "-" + string(rune('a'+rng.Intn(26))) + string(rune('a'+rng.Intn(26)))
}

// randomKey returns one of the keys the flow binds.
func randomKey(rng *rand.Rand) string {
	keys := []string{"delete", "tab", "enter", "up", "down", "left", "right", "+", "-", "esc", "c", "r", "s", "f", "1", "0"}
	return keys[rng.Intn(len(keys))]
}

// assertInvariants asserts the structural invariants of REQ-MODEL-040.
func assertInvariants(t *testing.T, store *Store) {
	t.Helper()

	nodes := store.Nodes()
	seen := map[string]bool{}

	for _, node := range nodes {
		if seen[node.ID] {
			t.Fatalf("the node id %q appears twice", node.ID)
		}
		seen[node.ID] = true
	}

	edges := store.Edges()
	edgeIDs := map[string]bool{}
	for _, edge := range edges {
		if edgeIDs[edge.ID] {
			t.Fatalf("the edge id %q appears twice", edge.ID)
		}
		edgeIDs[edge.ID] = true
	}

	// Handle ids are unique within a node.
	for _, node := range nodes {
		handles := map[string]bool{}
		for _, handle := range node.Handles {
			if handle.ID == "" {
				continue
			}
			if handles[handle.ID] {
				t.Fatalf("the node %q has two handles with the id %q", node.ID, handle.ID)
			}
			handles[handle.ID] = true
		}
	}

	// An edge names its endpoints. It is dangling when they do not exist:
	// a dangling edge is kept and reported, not rejected (REQ-STORE-014).
	for _, edge := range edges {
		if edge.Source == "" || edge.Target == "" {
			t.Fatalf("the edge %q does not name both of its endpoints", edge.ID)
		}
	}

	// The parent chain is acyclic.
	for _, node := range nodes {
		visited := map[string]bool{}
		current := node
		for current.ParentID != "" {
			if visited[current.ID] {
				t.Fatalf("the parent chain of %q has a cycle", node.ID)
			}
			visited[current.ID] = true

			parent, ok := store.Node(current.ParentID)
			if !ok {
				break
			}
			current = parent
		}
	}

	// The selection contains only existing ids.
	for _, id := range store.Selection().Nodes {
		if _, ok := store.Node(id); !ok {
			t.Fatalf("the selection names the node %q, which does not exist", id)
		}
	}
	for _, id := range store.Selection().Edges {
		if _, ok := store.Edge(id); !ok {
			t.Fatalf("the selection names the edge %q, which does not exist", id)
		}
	}

	// The focus names an element that exists.
	if focus := store.FocusedID(); focus != "" {
		_, isNode := store.Node(focus)
		_, isEdge := store.Edge(focus)
		if !isNode && !isEdge {
			t.Fatalf("the focus names %q, which does not exist", focus)
		}
	}
}

// FuzzEdgePath feeds arbitrary endpoints to the path maths.
//
// The geometry code is where infinities and NaNs appear (REQ-QUAL-024).
func FuzzEdgePath(f *testing.F) {
	f.Add(0.0, 0.0, 10.0, 10.0)
	f.Add(-5.0, 3.5, 100.0, -20.0)
	f.Add(1e9, -1e9, -1e9, 1e9)

	f.Fuzz(func(t *testing.T, sx, sy, tx, ty float64) {
		for _, edgeType := range []string{
			model.EdgeTypeDefault,
			model.EdgeTypeBezier,
			model.EdgeTypeStraight,
			model.EdgeTypeStep,
			model.EdgeTypeSmoothStep,
		} {
			params := model.PathParams{
				SourceX:        sx,
				SourceY:        sy,
				TargetX:        tx,
				TargetY:        ty,
				SourcePosition: model.PositionRight,
				TargetPosition: model.PositionLeft,
			}

			path := model.EdgePath(edgeType, params)

			for _, point := range path.Points {
				if math.IsNaN(point.X) || math.IsNaN(point.Y) ||
					math.IsInf(point.X, 0) || math.IsInf(point.Y, 0) {
					t.Fatalf("the %s path has a bad point: %v", edgeType, point)
				}
			}
		}
	})
}

// FuzzStoreMutations feeds arbitrary graph mutations to the store.
//
// The engine must never panic, whatever the host does (REQ-QUAL-001).
func FuzzStoreMutations(f *testing.F) {
	f.Add("a", "b", 1.5, 2.5)
	f.Add("", "", 0.0, 0.0)

	f.Fuzz(func(t *testing.T, id, parent string, x, y float64) {
		store, err := NewStore(DefaultOptions())
		if err != nil {
			t.Fatalf("NewStore: %v", err)
		}
		store.SetSize(120, 40)

		node := model.NewNode(id, model.Point{X: x, Y: y}, "N")
		node.WithParent(parent)
		_ = store.AddNode(node)

		_ = store.UpdateNode(id, func(n *model.Node) {
			n.Position = model.Point{X: y, Y: x}
		})
		_ = store.RemoveNode(id)

		store.SetSelection([]string{id}, nil)
		store.HandleKey(model.KeyEvent{Key: "delete"})
	})
}

// FuzzPointerInput feeds arbitrary pointer events to the interaction
// machine.
//
// The pointer path is where an out-of-range coordinate or an unexpected
// gesture would panic (REQ-QUAL-001).
func FuzzPointerInput(f *testing.F) {
	f.Add(uint8(0), 10.0, 20.0, uint8(0))
	f.Add(uint8(3), -5.0, 200.0, uint8(2))

	f.Fuzz(func(t *testing.T, kind uint8, x, y float64, button uint8) {
		store, err := NewStore(DefaultOptions())
		if err != nil {
			t.Fatalf("NewStore: %v", err)
		}
		store.SetSize(120, 40)

		node := model.NewNode("a", model.Point{X: 10, Y: 10}, "A")
		node.WithSize(20, 3)
		if err := store.SetNodes([]model.Node{node}); err != nil {
			t.Fatalf("SetNodes: %v", err)
		}

		kinds := []model.PointerKind{
			model.PointerDown, model.PointerMove, model.PointerUp,
			model.PointerWheel, model.PointerDoubleClick,
		}
		buttons := []model.MouseButton{model.MouseLeft, model.MouseMiddle, model.MouseRight}

		event := model.PointerEvent{
			Kind:   kinds[int(kind)%len(kinds)],
			Button: buttons[int(button)%len(buttons)],
			X:      x,
			Y:      y,
			Count:  int(x),
		}

		store.HandlePointer(event)
		store.HandlePointer(event)

		assertInvariants(t, store)
	})
}

// FuzzKeyInput feeds arbitrary key names to the keyboard model.
//
// A key name the engine does not know must simply be ignored
// (REQ-QUAL-001).
func FuzzKeyInput(f *testing.F) {
	f.Add("delete")
	f.Add("")
	f.Add("ctrl+")

	f.Fuzz(func(t *testing.T, key string) {
		store, err := NewStore(DefaultOptions())
		if err != nil {
			t.Fatalf("NewStore: %v", err)
		}
		store.SetSize(120, 40)

		node := model.NewNode("a", model.Point{X: 10, Y: 10}, "A")
		node.WithSize(20, 3)
		if err := store.SetNodes([]model.Node{node}); err != nil {
			t.Fatalf("SetNodes: %v", err)
		}

		store.HandleKey(model.KeyEvent{Key: key})
		store.HandleKey(model.KeyEvent{Key: key, Mods: model.ModCtrl | model.ModShift | model.ModAlt})

		assertInvariants(t, store)
	})
}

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

// TestTheAutoPanMovesTheViewport checks that a gesture at the edge of the
// canvas pans the viewport (REQ-INPUT-140).
func TestTheAutoPanMovesTheViewport(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(40, 10)

	node := model.NewNode("a", model.Point{X: 30, Y: 5}, "A")
	node.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	// Press on the node, near the right edge, and drag.
	down(store, model.Point{X: 38, Y: 5})
	move(store, model.Point{X: 39, Y: 5})

	before := store.Viewport().X
	store.Tick(100 * time.Millisecond)

	if store.Viewport().X == before {
		t.Error("the viewport did not auto-pan")
	}
}
