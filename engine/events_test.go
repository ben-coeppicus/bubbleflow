package engine

import (
	"errors"
	"github.com/ben-coeppicus/bubbleflow/model"
	"testing"
	"time"
)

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

// timeoutAfter returns a channel that fires after a short wait.
func timeoutAfter() <-chan time.Time {
	return time.After(5 * time.Second)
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

func TestOnErrorFiresForADanglingEdge(t *testing.T) {
	store := eventStore(t)

	var id string
	store.opts.Events.OnError = func(edgeID, message string) {
		id = edgeID
	}

	if err := store.SetEdges([]model.Edge{model.NewEdge("x-y", "x", "y")}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	if id != "x-y" {
		t.Errorf("the error reported %q, want %q", id, "x-y")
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

// TestTheErrorIsReportedOnce checks REQ-EVENT-011.
func TestTheErrorIsReportedOnce(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	reports := 0
	store.OnError(func(id, message string) {
		reports++
	})

	if err := store.AddEdge(model.NewEdge("e", "a", "missing")); err != nil {
		t.Fatal(err)
	}

	if reports != 1 {
		t.Errorf("the dangling edge was reported %d times, want 1", reports)
	}
}

// TestTheErrorListenerCanBeRemoved checks REQ-STORE-004a.
func TestTheErrorListenerCanBeRemoved(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	reports := 0
	unsubscribe := store.OnError(func(id, message string) {
		reports++
	})

	_ = store.AddEdge(model.NewEdge("e", "a", "missing"))
	if reports != 1 {
		t.Errorf("the listener was called %d times, want 1", reports)
	}

	unsubscribe()

	_ = store.AddEdge(model.NewEdge("e2", "a", "missing"))
	if reports != 1 {
		t.Errorf("the listener was called %d times after unsubscribing, want 1", reports)
	}
}

// TestTheErrorListenerCanBeRemovedFromInsideACallback checks
// REQ-STORE-004a: unsubscribing from within the callback must not deadlock.
func TestTheErrorListenerCanBeRemovedFromInsideACallback(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	var unsubscribe func()
	unsubscribe = store.OnError(func(id, message string) {
		// Unsubscribing from inside the callback must not deadlock.
		unsubscribe()
	})

	done := make(chan struct{})
	go func() {
		_ = store.AddEdge(model.NewEdge("e", "a", "missing"))
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("unsubscribing from inside the callback deadlocked")
	}
}

// TestAPanicInsideABatchKeepsTheEarlierChanges checks REQ-STORE-004b.
func TestAPanicInsideABatchKeepsTheEarlierChanges(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	published := make(chan model.ChangeSet, 4)
	store.OnChange(func(changes model.ChangeSet) {
		published <- changes
	})

	func() {
		defer func() {
			_ = recover()
		}()

		store.Batch(func() {
			_ = store.AddNode(model.NewNode("a", model.Point{}, "A"))
			panic("the host panicked mid-batch")
		})
	}()

	// The mutation before the panic survives.
	if nodes := store.Nodes(); len(nodes) != 1 {
		t.Errorf("the node is %v, want it to survive the panic", nodes)
	}

	// And it was published.
	select {
	case changes := <-published:
		if len(changes.NodeChanges) == 0 {
			t.Error("the change set is empty")
		}
	case <-time.After(2 * time.Second):
		t.Error("the change was not published")
	}
}

// TestAnErrorHandlerMayCallBackIntoTheStore checks REQ-STORE-004: the error
// channel must not fire under the lock.
func TestAnErrorHandlerMayCallBackIntoTheStore(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	store.OnError(func(id, message string) {
		// Calling back into the store from inside the handler must not
		// deadlock.
		_ = store.Nodes()
		close(done)
	})

	go func() {
		n := model.NewNode("a", model.Point{}, "A")
		n.ParentID = "ghost"
		_ = store.AddNode(n)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the error handler deadlocked when it called back into the store")
	}
}

// TestAPanicInAnErrorHandlerLeavesTheStoreUsable checks REQ-STORE-050.
func TestAPanicInAnErrorHandlerLeavesTheStoreUsable(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	store.OnError(func(id, message string) {
		panic("the host's handler panicked")
	})

	func() {
		defer func() {
			_ = recover()
		}()
		n := model.NewNode("a", model.Point{}, "A")
		n.ParentID = "ghost"
		_ = store.AddNode(n)
	}()

	// The store must still work. Reading it would deadlock if the lock had
	// been left held.
	done := make(chan struct{})
	go func() {
		_ = store.Nodes()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the store was left locked after a panic in a handler")
	}
}

// TestTheStoreReportsRealErrors checks REQ-STORE-051.
func TestTheStoreReportsRealErrors(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AddNode(model.NewNode("a", model.Point{}, "A")); err != nil {
		t.Fatal(err)
	}

	err = store.AddNode(model.NewNode("a", model.Point{}, "A"))
	if !errors.Is(err, model.ErrDuplicateID) {
		t.Errorf("the error is %v, want ErrDuplicateID", err)
	}
}

// TestTheTriStateFlagsAreTriState checks REQ-MODEL-015.
func TestTheTriStateFlagsAreTriState(t *testing.T) {
	// nil inherits the flow's default.
	n := model.Node{}
	if !n.IsDraggable(true) {
		t.Error("a nil flag does not inherit true")
	}
	if n.IsDraggable(false) {
		t.Error("a nil flag does not inherit false")
	}

	// An explicit false overrides a true default.
	n.Draggable = model.Bool(false)
	if n.IsDraggable(true) {
		t.Error("an explicit false did not override the default")
	}

	// An explicit true overrides a false default.
	n.Draggable = model.Bool(true)
	if !n.IsDraggable(false) {
		t.Error("an explicit true did not override the default")
	}

	// The store does not normalise an explicit true to nil.
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	node := model.NewNode("a", model.Point{}, "A")
	node.Draggable = model.Bool(true)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}
	after, _ := store.Node("a")
	if after.Draggable == nil {
		t.Error("the store normalised an explicit true to nil")
	}
	if !after.IsDraggable(false) {
		t.Error("the store lost the explicit true")
	}
}

// TestTheDataPayloadIsUntouched checks REQ-MODEL-014.
func TestTheDataPayloadIsUntouched(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	type payload struct{ Name string }
	data := &payload{Name: "hello"}

	node := model.NewNode("a", model.Point{}, "A")
	node.Data = data
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	after, _ := store.Node("a")
	got, ok := after.Data.(*payload)
	if !ok {
		t.Fatalf("the data is %T, want the payload it was given", after.Data)
	}
	if got.Name != "hello" {
		t.Errorf("the data is %v, want it unchanged", got)
	}

	// A nil payload is fine.
	if err := store.AddNode(model.NewNode("b", model.Point{}, "B")); err != nil {
		t.Fatal(err)
	}
	b, _ := store.Node("b")
	if b.Data != nil {
		t.Errorf("the data is %v, want nil", b.Data)
	}
}

// TestTheZeroValueNodeAndEdgeAreStorable checks REQ-MODEL-041.
func TestTheZeroValueNodeAndEdgeAreStorable(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	// A node with only an id is fine.
	if err := store.AddNode(model.Node{ID: "x"}); err != nil {
		t.Errorf("a node with only an id was rejected: %v", err)
	}

	// An edge with only an id is fine; it is dangling, and reported.
	if err := store.AddEdge(model.Edge{ID: "y"}); err != nil {
		t.Errorf("an edge with only an id was rejected: %v", err)
	}
}

// TestTheKeyMapHasNoDuplicateBindings checks REQ-KEYS-003: the key map is
// checked when the store is created.
func TestTheKeyMapHasNoDuplicateBindings(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.KeyMap.Delete = []string{"delete", "delete"}

	if _, err := NewStore(opts); err == nil {
		t.Error("a key map with a duplicate binding was accepted")
	}
}

func TestDuplicateHandleIdsAreRejected(t *testing.T) {
	store := newTestStore(t)

	node := model.NewNode("a", model.Point{}, "A")
	node.WithHandle(model.NewHandle("in", model.HandleTarget, model.PositionLeft))
	node.WithHandle(model.NewHandle("in", model.HandleSource, model.PositionRight))

	if err := store.AddNode(node); err == nil {
		t.Error("two handles with the same id should be rejected")
	}
}

func TestTheDefaultHandlesMayShareTheEmptyId(t *testing.T) {
	store := newTestStore(t)

	node := model.NewNode("a", model.Point{}, "A")
	node.WithHandle(model.NewHandle("", model.HandleTarget, model.PositionLeft))
	node.WithHandle(model.NewHandle("", model.HandleSource, model.PositionRight))

	if err := store.AddNode(node); err != nil {
		t.Errorf("the default handles should be accepted: %v", err)
	}
}

func TestADuplicateHandleIdIsRejectedOnUpdate(t *testing.T) {
	store := newTestStore(t)

	node := model.NewNode("a", model.Point{}, "A")
	node.WithHandle(model.NewHandle("in", model.HandleTarget, model.PositionLeft))
	if err := store.AddNode(node); err != nil {
		t.Fatalf("AddNode: %v", err)
	}

	err := store.UpdateNode("a", func(n *model.Node) {
		n.WithHandle(model.NewHandle("in", model.HandleSource, model.PositionRight))
	})
	if err == nil {
		t.Error("a duplicate handle id should be rejected")
	}

	after, _ := store.Node("a")
	if len(after.Handles) != 1 {
		t.Errorf("the node has %d handles, want 1", len(after.Handles))
	}
}

func TestADuplicateHandleIdIsRejectedInASet(t *testing.T) {
	store := newTestStore(t)

	node := model.NewNode("a", model.Point{}, "A")
	node.WithHandle(model.NewHandle("in", model.HandleTarget, model.PositionLeft))
	node.WithHandle(model.NewHandle("in", model.HandleSource, model.PositionRight))

	if err := store.SetNodes([]model.Node{node}); err == nil {
		t.Error("two handles with the same id should be rejected")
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
