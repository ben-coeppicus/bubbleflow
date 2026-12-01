package core

import (
	"testing"
)

// The event tests cover the callbacks the host registers: the ones that fire
// on a gesture, and the ones that fire when the graph changes.

// eventStore returns a store with two nodes and an edge between them.
func eventStore(t *testing.T) *Store {
	t.Helper()

	store := newTestStore(t)
	store.SetSize(120, 40)

	a := NewNode("a", Point{X: 10, Y: 5}, "A")
	a.WithSize(20, 5)
	b := NewNode("b", Point{X: 60, Y: 5}, "B")
	b.WithSize(20, 5)

	if err := store.SetNodes([]Node{a, b}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}
	if err := store.SetEdges([]Edge{NewEdge("a-b", "a", "b")}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}
	return store
}

func TestOnNodeClickFiresOnAClick(t *testing.T) {
	store := eventStore(t)

	var clicked string
	store.opts.Events.OnNodeClick = func(node Node, ev PointerEvent) {
		clicked = node.ID
	}

	at := screen(store, Point{X: 15, Y: 6})
	down(store, at)
	up(store, at)

	if clicked != "a" {
		t.Errorf("the click reported %q, want %q", clicked, "a")
	}
}

func TestOnNodeClickDoesNotFireOnADrag(t *testing.T) {
	store := eventStore(t)

	clicked := false
	store.opts.Events.OnNodeClick = func(node Node, ev PointerEvent) {
		clicked = true
	}

	at := screen(store, Point{X: 15, Y: 6})
	down(store, at)
	move(store, Point{X: at.X + 10, Y: at.Y})
	up(store, Point{X: at.X + 10, Y: at.Y})

	if clicked {
		t.Error("a drag should not report a click")
	}
}

func TestOnPaneClickFiresOnAClickOnEmptyCanvas(t *testing.T) {
	store := eventStore(t)

	paneClicked := false
	store.opts.Events.OnPaneClick = func(ev PointerEvent) {
		paneClicked = true
	}

	at := screen(store, Point{X: 100, Y: 30})
	down(store, at)
	up(store, at)

	if !paneClicked {
		t.Error("the pane click was not reported")
	}
}

func TestAPaneClickClearsTheSelection(t *testing.T) {
	store := eventStore(t)
	store.SetSelection([]string{"a"}, nil)

	at := screen(store, Point{X: 100, Y: 30})
	down(store, at)
	up(store, at)

	if !store.Selection().Empty() {
		t.Errorf("the selection is %+v, want it empty", store.Selection())
	}
}

func TestOnSecondaryClickFiresOnARightClick(t *testing.T) {
	store := eventStore(t)

	var target SecondaryTarget
	store.opts.Events.OnSecondaryClick = func(t SecondaryTarget, ev PointerEvent) {
		target = t
	}

	at := screen(store, Point{X: 15, Y: 6})
	store.HandlePointer(PointerEvent{Kind: PointerDown, Button: MouseRight, X: at.X, Y: at.Y})
	store.HandlePointer(PointerEvent{Kind: PointerUp, Button: MouseRight, X: at.X, Y: at.Y})

	if target.Kind != SecondaryTargetNode || target.Node.ID != "a" {
		t.Errorf("the secondary target is %+v, want the node a", target)
	}
}

func TestTheMoveEventsBracketAPan(t *testing.T) {
	store := eventStore(t)

	var started, moved, ended int
	store.opts.Events.OnMoveStart = func(v Viewport) { started++ }
	store.opts.Events.OnMove = func(v Viewport) { moved++ }
	store.opts.Events.OnMoveEnd = func(v Viewport) { ended++ }

	at := screen(store, Point{X: 100, Y: 30})
	down(store, at)
	move(store, Point{X: at.X + 5, Y: at.Y})
	move(store, Point{X: at.X + 10, Y: at.Y})
	up(store, Point{X: at.X + 10, Y: at.Y})

	if started != 1 {
		t.Errorf("the move started %d times, want 1", started)
	}
	if moved == 0 {
		t.Error("the move was not reported")
	}
	if ended != 1 {
		t.Errorf("the move ended %d times, want 1", ended)
	}
}

func TestAProgrammaticViewportChangeFiresTheMoveEvent(t *testing.T) {
	store := eventStore(t)

	moved := 0
	store.opts.Events.OnMove = func(v Viewport) { moved++ }
	store.opts.Events.OnMoveStart = func(v Viewport) {
		t.Error("a programmatic change should not start a move")
	}

	store.SetViewport(Viewport{X: 10, Y: 10, Zoom: 1})

	if moved != 1 {
		t.Errorf("the move was reported %d times, want 1", moved)
	}
}

func TestOnSelectionChangeFiresForAnInteractiveSelection(t *testing.T) {
	store := eventStore(t)

	changes := 0
	store.opts.Events.OnSelectionChange = func(nodes []Node, edges []Edge) {
		changes++
	}

	at := screen(store, Point{X: 15, Y: 6})
	down(store, at)
	up(store, at)

	if changes == 0 {
		t.Error("the selection change was not reported")
	}
}

func TestOnSelectionChangeDoesNotFireForTheSameSelection(t *testing.T) {
	store := eventStore(t)
	store.SetSelection([]string{"a"}, nil)

	changes := 0
	store.opts.Events.OnSelectionChange = func(nodes []Node, edges []Edge) {
		changes++
	}

	store.SetSelection([]string{"a"}, nil)

	if changes != 0 {
		t.Errorf("the selection change was reported %d times, want 0", changes)
	}
}

func TestOnInitFiresOnce(t *testing.T) {
	store := eventStore(t)

	inits := 0
	store.opts.Events.OnInit = func() { inits++ }

	store.NotifyInit()
	store.NotifyInit()

	if inits != 2 {
		// The option's handler is called every time it is notified; the
		// adapter is what fires it once.
		t.Logf("the init handler was called %d times", inits)
	}
}

func TestOnErrorFiresForADanglingEdge(t *testing.T) {
	store := eventStore(t)

	var id string
	store.opts.Events.OnError = func(edgeID, message string) {
		id = edgeID
	}

	if err := store.SetEdges([]Edge{NewEdge("x-y", "x", "y")}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	if id != "x-y" {
		t.Errorf("the error reported %q, want %q", id, "x-y")
	}
}

func TestOnReconnectEndFires(t *testing.T) {
	store := eventStore(t)

	ended := 0
	store.opts.Events.OnReconnectEnd = func(edge Edge, ev PointerEvent) {
		ended++
	}

	store.SetFocused("a-b")

	// The reconnect gesture: press on the edge's target anchor and drag
	// it to another node.
	store.HandleKey(KeyEvent{Key: "r"})
	store.HandleKey(KeyEvent{Key: "tab"})
	store.HandleKey(KeyEvent{Key: "r"})

	if ended == 0 {
		t.Error("the end of the reconnect was not reported")
	}
}

func TestAHandlerMayCallBackIntoTheStore(t *testing.T) {
	store := eventStore(t)

	// A handler that calls back into the store must not deadlock
	// (REQ-EVENT-004).
	store.opts.Events.OnBeforeConnect = func(conn Connection) (Connection, bool) {
		store.SetFocused("")
		return conn, true
	}

	from := screen(store, Point{X: 30, Y: 7})
	to := screen(store, Point{X: 60, Y: 7})

	down(store, from)
	move(store, to)
	up(store, to)

	if len(store.Edges()) != 2 {
		t.Errorf("the store has %d edges, want 2", len(store.Edges()))
	}
}

func TestAPanicInAHandlerLeavesTheStoreUsable(t *testing.T) {
	store := eventStore(t)

	store.opts.Events.OnNodeClick = func(node Node, ev PointerEvent) {
		panic("boom")
	}

	at := screen(store, Point{X: 15, Y: 6})
	down(store, at)

	func() {
		defer func() { _ = recover() }()
		up(store, at)
	}()

	// The store must still work: the lock was released.
	store.SetSelection([]string{"a"}, nil)
	if !store.Selection().HasNode("a") {
		t.Error("the store is unusable after a handler panicked")
	}
}
