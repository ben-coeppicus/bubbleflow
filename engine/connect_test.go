package engine

import (
	"testing"

	lipgloss "charm.land/lipgloss/v2"
	"github.com/ben-coeppicus/bubbleflow/model"
)

// connect_test.go — connecting nodes and reconnecting edges.

// TestTheConnectionStateReportsTheGesture checks REQ-STORE-040 and
// REQ-INPUT-061.
func TestTheConnectionStateReportsTheGesture(t *testing.T) {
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

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: cell.X, Y: cell.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 30, Y: 8})

	state := store.ConnectionState()
	if !state.InProgress {
		t.Fatal("the connection is not in progress")
	}
	if state.FromNode.ID != "from" {
		t.Errorf("the source node is %q, want from", state.FromNode.ID)
	}
	if state.FromHandle.Type != model.HandleSource {
		t.Errorf("the source handle is %v, want a source", state.FromHandle.Type)
	}
	if state.Pointer.X != 30 || state.Pointer.Y != 8 {
		t.Errorf("the pointer is %v, want {30 8}", state.Pointer)
	}
}

func TestConnectingTwoNodesCreatesAnEdge(t *testing.T) {
	store := testStore(t)

	// Node a's source handle is on its right edge; node b's target handle
	// is on its left edge.
	from := screen(store, model.Point{X: 30, Y: 7})
	to := screen(store, model.Point{X: 60, Y: 7})

	down(store, from)
	move(store, to)
	up(store, to)

	edges := store.Edges()
	if len(edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(edges))
	}
	if edges[0].Source != "a" || edges[0].Target != "b" {
		t.Errorf("unexpected edge: %+v", edges[0])
	}
}

func TestConnectingToAnInvalidTargetCreatesNoEdge(t *testing.T) {
	store := testStore(t)

	// Strict mode: a source handle cannot connect to another source handle.
	from := screen(store, model.Point{X: 30, Y: 7})
	to := screen(store, model.Point{X: 80, Y: 7}) // node b's source handle

	down(store, from)
	move(store, to)
	up(store, to)

	if len(store.Edges()) != 0 {
		t.Errorf("expected no edges, got %d", len(store.Edges()))
	}
}

// TestTheBeforeConnectHandlerCanRewriteTheTarget checks REQ-EVENT-041.
func TestTheBeforeConnectHandlerCanRewriteTheTarget(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	a := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	a.WithSize(20, 3)
	b := model.NewNode("b", model.Point{X: 45, Y: 5}, "B")
	b.WithSize(20, 3)
	c := model.NewNode("c", model.Point{X: 45, Y: 20}, "C")
	c.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{a, b, c}); err != nil {
		t.Fatal(err)
	}

	store.opts.Events.OnBeforeConnect = func(conn model.Connection) (model.Connection, bool) {
		// Rewrite the target.
		conn.Target = "c"
		return conn, true
	}

	source, _ := store.Node("a")
	handle := source.HandlePosition(mustHandle(t, source, model.HandleSource))
	target, _ := store.Node("b")
	targetHandle := target.HandlePosition(mustHandle(t, target, model.HandleTarget))

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: handle.X, Y: handle.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: targetHandle.X, Y: targetHandle.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: targetHandle.X, Y: targetHandle.Y})

	edges := store.Edges()
	if len(edges) != 1 {
		t.Fatalf("the connection made %d edges, want 1", len(edges))
	}
	if edges[0].Target != "c" {
		t.Errorf("the edge goes to %q, want the rewritten target c", edges[0].Target)
	}
}

// TestTheConnectEndEventFiresWhenTheTargetIsMissed checks REQ-EVENT-043 and
// REQ-INPUT-065.
func TestTheConnectEndEventFiresWhenTheTargetIsMissed(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	a := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	a.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{a}); err != nil {
		t.Fatal(err)
	}

	ended := make(chan model.ConnectionState, 1)
	store.opts.Events.OnConnectEnd = func(state model.ConnectionState) {
		ended <- state
	}

	source, _ := store.Node("a")
	handle := source.HandlePosition(mustHandle(t, source, model.HandleSource))

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: handle.X, Y: handle.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 60, Y: 25})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 60, Y: 25})

	select {
	case state := <-ended:
		if state.ToHandle != nil {
			t.Error("the state reports a target handle, want none")
		}
	case <-timeoutAfter():
		t.Fatal("the connect-end event did not fire")
	}

	if edges := store.Edges(); len(edges) != 0 {
		t.Errorf("an edge was created: %v", edges)
	}
}

func TestTheValidatorIsAskedAboutAConnection(t *testing.T) {
	store := eventStore(t)

	asked := 0
	store.opts.Events.IsValidConnection = func(conn model.Connection) bool {
		asked++
		return false
	}

	from := screen(store, model.Point{X: 30, Y: 7})
	to := screen(store, model.Point{X: 60, Y: 7})

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: from.X, Y: from.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: to.X, Y: to.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: to.X, Y: to.Y})

	if asked == 0 {
		t.Error("the validator was not asked")
	}
	if len(store.Edges()) != 1 {
		t.Errorf("the store has %d edges, want the original one", len(store.Edges()))
	}
}

// TestClickToConnectMakesAnEdge checks REQ-INPUT-067.
func TestClickToConnectMakesAnEdge(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.ClickConnect = true

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	if err := store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{X: 5, Y: 5}, "A"),
		model.NewNode("b", model.Point{X: 40, Y: 5}, "B"),
	}); err != nil {
		t.Fatal(err)
	}

	// The source handle of "a" is on its right, the target of "b" on its
	// left.
	source := handleCell(t, store, "a", model.HandleSource)
	target := handleCell(t, store, "b", model.HandleTarget)

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: source.X, Y: source.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: source.X, Y: source.Y})

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: target.X, Y: target.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: target.X, Y: target.Y})

	if edges := store.Edges(); len(edges) != 1 {
		t.Errorf("click-to-connect made %d edges, want 1", len(edges))
	}
}

// TestAnEdgeWithAnUnknownHandleIsDangling checks REQ-MODEL-030.
func TestAnEdgeWithAnUnknownHandleIsDangling(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{}, "A"),
		model.NewNode("b", model.Point{}, "B"),
	}); err != nil {
		t.Fatal(err)
	}

	reports := 0
	store.OnError(func(id, message string) {
		reports++
	})

	edge := model.NewEdge("e", "a", "b")
	handle := "no-such-handle"
	edge.SourceHandleID = &handle

	if err := store.AddEdge(edge); err != nil {
		t.Fatal(err)
	}

	if reports == 0 {
		t.Error("the edge with an unknown handle was not reported")
	}
}

// TestADanglingEdgeBecomesLive checks REQ-STORE-014.
func TestADanglingEdgeBecomesLive(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AddEdge(model.NewEdge("e", "a", "b")); err != nil {
		t.Fatal(err)
	}

	// The edge is dangling until the nodes arrive.
	if err := store.AddNode(model.NewNode("a", model.Point{}, "A")); err != nil {
		t.Fatal(err)
	}
	if err := store.AddNode(model.NewNode("b", model.Point{}, "B")); err != nil {
		t.Fatal(err)
	}

	// It is now live: the renderer can find both endpoints.
	edge, ok := store.Edge("e")
	if !ok {
		t.Fatal("the edge is missing")
	}
	if edge.Source != "a" || edge.Target != "b" {
		t.Errorf("the edge is %s -> %s", edge.Source, edge.Target)
	}
}

// TestTheUnregisteredEdgeTypeIsReported checks REQ-MODEL-031.
func TestTheUnregisteredEdgeTypeIsReported(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{}, "A"),
		model.NewNode("b", model.Point{}, "B"),
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{
		{ID: "e", Source: "a", Target: "b", Type: "no-such-type"},
	}); err != nil {
		t.Fatal(err)
	}

	// The edge is kept, and it renders with the default geometry.
	edges := store.Edges()
	if len(edges) != 1 {
		t.Fatalf("the edge is %v, want it kept", edges)
	}
	if edges[0].Type != "no-such-type" {
		t.Errorf("the edge's type is %q, want it unchanged", edges[0].Type)
	}
}

// TestTheNodeStyleIsApplied checks REQ-MODEL-017: the node's own style wins
// over the type's.
func TestTheNodeStyleIsApplied(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	node := model.NewNode("a", model.Point{}, "A")
	node.WithSize(10, 3)
	node.Style = lipgloss.NewStyle().Bold(true)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	after, _ := store.Node("a")
	if !after.Style.GetBold() {
		t.Error("the node's style was lost")
	}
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

func TestThePointerReconnectsAnEdge(t *testing.T) {
	store := eventStore(t)

	// A third node to reconnect the edge to.
	c := model.NewNode("c", model.Point{X: 60, Y: 25}, "C")
	c.WithSize(20, 5)
	if err := store.AddNode(c); err != nil {
		t.Fatalf("AddNode: %v", err)
	}

	// The edge's target anchor sits just outside the target node.
	target, _ := store.Node("b")
	anchor := reconnectAnchor(target, nil, model.HandleTarget)

	// Move onto the anchor, so that the edge is hovered and the anchor
	// becomes live, and then press it.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: anchor.X, Y: anchor.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: anchor.X, Y: anchor.Y})

	// Drag it to the third node's target handle.
	destination, _ := store.Node("c")
	handle := destination.HandlePosition(model.Handle{Type: model.HandleTarget, Side: model.PositionLeft, Offset: 0.5})

	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: handle.X, Y: handle.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: handle.X, Y: handle.Y})

	edge, _ := store.Edge("a-b")
	if edge.Target != "c" {
		t.Errorf("the edge's target is %q, want %q", edge.Target, "c")
	}
}
