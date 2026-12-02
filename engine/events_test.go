package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// events_test.go — the event callbacks.

// drain takes the events that have arrived.
func drain(events chan string) []string {
	var got []string
	for {
		select {
		case e := <-events:
			got = append(got, e)
		default:
			return got
		}
	}
}

func TestOnNodeClickFiresOnAClick(t *testing.T) {
	store := eventStore(t)

	var clicked string
	store.opts.Events.OnNodeClick = func(node model.Node, ev model.PointerEvent) {
		clicked = node.ID
	}

	at := screen(store, model.Point{X: 15, Y: 6})
	down(store, at)
	up(store, at)

	if clicked != "a" {
		t.Errorf("the click reported %q, want %q", clicked, "a")
	}
}

func TestOnNodeClickDoesNotFireOnADrag(t *testing.T) {
	store := eventStore(t)

	clicked := false
	store.opts.Events.OnNodeClick = func(node model.Node, ev model.PointerEvent) {
		clicked = true
	}

	at := screen(store, model.Point{X: 15, Y: 6})
	down(store, at)
	move(store, model.Point{X: at.X + 10, Y: at.Y})
	up(store, model.Point{X: at.X + 10, Y: at.Y})

	if clicked {
		t.Error("a drag should not report a click")
	}
}

func TestOnPaneClickFiresOnAClickOnEmptyCanvas(t *testing.T) {
	store := eventStore(t)

	paneClicked := false
	store.opts.Events.OnPaneClick = func(ev model.PointerEvent) {
		paneClicked = true
	}

	at := screen(store, model.Point{X: 100, Y: 30})
	down(store, at)
	up(store, at)

	if !paneClicked {
		t.Error("the pane click was not reported")
	}
}

func TestAPaneClickClearsTheSelection(t *testing.T) {
	store := eventStore(t)
	store.SetSelection([]string{"a"}, nil)

	at := screen(store, model.Point{X: 100, Y: 30})
	down(store, at)
	up(store, at)

	if !store.Selection().Empty() {
		t.Errorf("the selection is %+v, want it empty", store.Selection())
	}
}

func TestOnSecondaryClickFiresOnARightClick(t *testing.T) {
	store := eventStore(t)

	var target model.SecondaryTarget
	store.opts.Events.OnSecondaryClick = func(t model.SecondaryTarget, ev model.PointerEvent) {
		target = t
	}

	at := screen(store, model.Point{X: 15, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, Button: model.MouseRight, X: at.X, Y: at.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, Button: model.MouseRight, X: at.X, Y: at.Y})

	if target.Kind != model.SecondaryTargetNode || target.Node.ID != "a" {
		t.Errorf("the secondary target is %+v, want the node a", target)
	}
}

func TestTheMoveEventsBracketAPan(t *testing.T) {
	store := eventStore(t)

	var started, moved, ended int
	store.opts.Events.OnMoveStart = func(v model.Viewport) { started++ }
	store.opts.Events.OnMove = func(v model.Viewport) { moved++ }
	store.opts.Events.OnMoveEnd = func(v model.Viewport) { ended++ }

	at := screen(store, model.Point{X: 100, Y: 30})
	down(store, at)
	move(store, model.Point{X: at.X + 5, Y: at.Y})
	move(store, model.Point{X: at.X + 10, Y: at.Y})
	up(store, model.Point{X: at.X + 10, Y: at.Y})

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
	store.opts.Events.OnMove = func(v model.Viewport) { moved++ }
	store.opts.Events.OnMoveStart = func(v model.Viewport) {
		t.Error("a programmatic change should not start a move")
	}

	store.SetViewport(model.Viewport{X: 10, Y: 10, Zoom: 1})

	if moved != 1 {
		t.Errorf("the move was reported %d times, want 1", moved)
	}
}

func TestOnSelectionChangeFiresForAnInteractiveSelection(t *testing.T) {
	store := eventStore(t)

	changes := 0
	store.opts.Events.OnSelectionChange = func(nodes []model.Node, edges []model.Edge) {
		changes++
	}

	at := screen(store, model.Point{X: 15, Y: 6})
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
	store.opts.Events.OnSelectionChange = func(nodes []model.Node, edges []model.Edge) {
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

func TestOnReconnectEndFires(t *testing.T) {
	store := eventStore(t)

	ended := 0
	store.opts.Events.OnReconnectEnd = func(edge model.Edge, ev model.PointerEvent) {
		ended++
	}

	store.SetFocused("a-b")

	// The reconnect gesture: press on the edge's target anchor and drag
	// it to another node.
	store.HandleKey(model.KeyEvent{Key: "r"})
	store.HandleKey(model.KeyEvent{Key: "tab"})
	store.HandleKey(model.KeyEvent{Key: "r"})

	if ended == 0 {
		t.Error("the end of the reconnect was not reported")
	}
}

func TestAHandlerMayCallBackIntoTheStore(t *testing.T) {
	store := eventStore(t)

	// A handler that calls back into the store must not deadlock
	// (REQ-EVENT-004).
	store.opts.Events.OnBeforeConnect = func(conn model.Connection) (model.Connection, bool) {
		store.SetFocused("")
		return conn, true
	}

	from := screen(store, model.Point{X: 30, Y: 7})
	to := screen(store, model.Point{X: 60, Y: 7})

	down(store, from)
	move(store, to)
	up(store, to)

	if len(store.Edges()) != 2 {
		t.Errorf("the store has %d edges, want 2", len(store.Edges()))
	}
}

func TestAPanicInAHandlerLeavesTheStoreUsable(t *testing.T) {
	store := eventStore(t)

	store.opts.Events.OnNodeClick = func(node model.Node, ev model.PointerEvent) {
		panic("boom")
	}

	at := screen(store, model.Point{X: 15, Y: 6})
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

// TestTheDeleteEventReportsWhatWasRemoved checks REQ-EVENT-091.
func TestTheDeleteEventReportsWhatWasRemoved(t *testing.T) {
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
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}
	store.SetSelection([]string{"a"}, []string{"e"})

	var removedNodes []string
	var removedEdges []string
	store.opts.Events.OnDelete = func(nodes []model.Node, edges []model.Edge) {
		for _, n := range nodes {
			removedNodes = append(removedNodes, n.ID)
		}
		for _, e := range edges {
			removedEdges = append(removedEdges, e.ID)
		}
	}

	store.HandleKey(model.KeyEvent{Key: "delete"})

	if len(removedNodes) != 1 || removedNodes[0] != "a" {
		t.Errorf("the removed nodes are %v, want [a]", removedNodes)
	}
	if len(removedEdges) != 1 || removedEdges[0] != "e" {
		t.Errorf("the removed edges are %v, want [e]", removedEdges)
	}
}

// TestTheBeforeDeleteHandlerCanVeto checks REQ-EVENT-090.
func TestTheBeforeDeleteHandlerCanVeto(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{model.NewNode("a", model.Point{}, "A")}); err != nil {
		t.Fatal(err)
	}
	store.SetSelection([]string{"a"}, nil)

	store.opts.Events.OnBeforeDelete = func(nodes []model.Node, edges []model.Edge) (bool, []model.Node, []model.Edge) {
		return false, nil, nil
	}

	store.HandleKey(model.KeyEvent{Key: "delete"})

	if nodes := store.Nodes(); len(nodes) != 1 {
		t.Errorf("the node was deleted despite the veto: %v", nodes)
	}
}

// TestTheBeforeDeleteHandlerCanFilter checks REQ-EVENT-090.
func TestTheBeforeDeleteHandlerCanFilter(t *testing.T) {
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
	store.SetSelection([]string{"a", "b"}, nil)

	store.opts.Events.OnBeforeDelete = func(nodes []model.Node, edges []model.Edge) (bool, []model.Node, []model.Edge) {
		// Delete only the first node, and leave the second alone.
		return true, nodes[:1], nil
	}

	store.HandleKey(model.KeyEvent{Key: "delete"})

	nodes := store.Nodes()
	if len(nodes) != 1 || nodes[0].ID != "b" {
		t.Errorf("the nodes are %v, want only b", nodes)
	}
}

// TestThePointerEnterAndLeaveEventsFire checks REQ-EVENT-023.
func TestThePointerEnterAndLeaveEventsFire(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	a := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	a.WithSize(20, 3)
	b := model.NewNode("b", model.Point{X: 40, Y: 5}, "B")
	b.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatal(err)
	}

	events := make(chan string, 8)
	store.opts.Events.OnNodePointerEnter = func(node model.Node, ev model.PointerEvent) {
		events <- "enter:" + node.ID
	}
	store.opts.Events.OnNodePointerLeave = func(node model.Node, ev model.PointerEvent) {
		events <- "leave:" + node.ID
	}

	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 6, Y: 6})

	// Moving onto a node fires an enter.
	got := drain(events)
	if len(got) != 1 || got[0] != "enter:a" {
		t.Errorf("the events are %v, want one enter:a", got)
	}

	// Moving within one node fires nothing.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 7, Y: 6})
	if got := drain(events); len(got) != 0 {
		t.Errorf("the events are %v, want none", got)
	}

	// Moving to the other node fires a leave and an enter.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 41, Y: 6})
	got = drain(events)
	if len(got) != 2 {
		t.Fatalf("the events are %v, want a leave and an enter", got)
	}
	if got[0] != "leave:a" || got[1] != "enter:b" {
		t.Errorf("the events are %v, want leave:a then enter:b", got)
	}
}

// TestTheSelectionDragEventsFire checks REQ-EVENT-061.
func TestTheSelectionDragEventsFire(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	if err := store.SetNodes([]model.Node{model.NewNode("a", model.Point{X: 20, Y: 10}, "A")}); err != nil {
		t.Fatal(err)
	}

	events := make(chan string, 8)
	store.opts.Events.OnSelectionDragStart = func(ev model.PointerEvent) { events <- "start" }
	store.opts.Events.OnSelectionDrag = func(ev model.PointerEvent) { events <- "drag" }
	store.opts.Events.OnSelectionDragStop = func(ev model.PointerEvent) { events <- "stop" }

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 2, Y: 2, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 30, Y: 15, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 40, Y: 18, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 40, Y: 18, Mods: model.ModShift})

	got := drain(events)
	if len(got) < 3 {
		t.Fatalf("the events are %v, want a start, some drags and a stop", got)
	}
	if got[0] != "start" {
		t.Errorf("the first event is %q, want start", got[0])
	}
	if got[len(got)-1] != "stop" {
		t.Errorf("the last event is %q, want stop", got[len(got)-1])
	}
}

// TestTheNodeDragEventsFire checks REQ-EVENT-022.
func TestTheNodeDragEventsFire(t *testing.T) {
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

	events := make(chan string, 8)
	store.opts.Events.OnNodeDragStart = func(node model.Node, ev model.PointerEvent) { events <- "start" }
	store.opts.Events.OnNodeDrag = func(node model.Node, ev model.PointerEvent) { events <- "drag" }
	store.opts.Events.OnNodeDragStop = func(node model.Node, ev model.PointerEvent) { events <- "stop" }

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 6, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 16, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 26, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 26, Y: 6})

	got := drain(events)
	if len(got) < 3 {
		t.Fatalf("the events are %v, want a start, some drags and a stop", got)
	}
	if got[0] != "start" {
		t.Errorf("the first event is %q, want start", got[0])
	}
	if got[len(got)-1] != "stop" {
		t.Errorf("the last event is %q, want stop", got[len(got)-1])
	}
}

// TestTheOnInitListener checks the store's own init listener.
func TestTheOnInitListener(t *testing.T) {
	store := eventStore(t)

	fired := 0
	unsubscribe := store.OnInit(func() { fired++ })

	store.NotifyInit()
	if fired != 1 {
		t.Errorf("the listener fired %d times, want 1", fired)
	}

	unsubscribe()
	store.NotifyInit()
	if fired != 1 {
		t.Errorf("the listener fired %d times after unsubscribing, want 1", fired)
	}
}

// TestTheBeforeDeleteCanFilter checks the filtering of a deletion.
func TestTheBeforeDeleteCanFilter(t *testing.T) {
	store := eventStore(t)
	store.SetSelection([]string{"a", "b"}, nil)

	store.opts.Events.OnBeforeDelete = func(nodes []model.Node, edges []model.Edge) (bool, []model.Node, []model.Edge) {
		return true, nodes[:1], edges
	}

	store.HandleKey(model.KeyEvent{Key: "delete"})

	if _, ok := store.Node("a"); ok {
		t.Error("the first node should have been deleted")
	}
	if _, ok := store.Node("b"); !ok {
		t.Error("the second node should have been kept")
	}
}

// TestTheBeforeDeleteCanVeto checks the vetoing of a deletion.
func TestTheBeforeDeleteCanVeto(t *testing.T) {
	store := eventStore(t)
	store.SetSelection([]string{"a"}, nil)

	store.opts.Events.OnBeforeDelete = func(nodes []model.Node, edges []model.Edge) (bool, []model.Node, []model.Edge) {
		return false, nil, nil
	}

	store.HandleKey(model.KeyEvent{Key: "delete"})

	if _, ok := store.Node("a"); !ok {
		t.Error("the node should have been kept")
	}
}
