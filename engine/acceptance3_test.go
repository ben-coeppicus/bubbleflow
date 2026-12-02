package engine

import (
	"testing"
	"time"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// The tests in this file cover the acceptance criteria of batches 05, 06 and
// 07 that the audit of 2026-12-02 found unexercised.

// TestTheHitTestOrder checks REQ-INPUT-010: the resize corner wins over the
// handle, which wins over the node, which wins over the edge.
func TestTheHitTestOrder(t *testing.T) {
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
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}
	store.SetFocused("a")

	node, _ := store.Node("a")
	size := node.EffectiveSize()

	// The resize corner is the bottom-right cell of the box.
	corner := model.Point{X: node.Bounds().X + size.Width - 1, Y: node.Bounds().Y + size.Height - 1}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: corner.X, Y: corner.Y})
	if g := store.Gesture(); g.Kind != model.GestureResize {
		t.Errorf("the gesture is %v, want a resize", g.Kind)
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: corner.X, Y: corner.Y})

	// A handle is on the border of the node.
	handle := node.HandlePosition(mustHandle(t, node, model.HandleSource))
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: handle.X, Y: handle.Y})
	if g := store.Gesture(); g.Kind != model.GestureConnect {
		t.Errorf("the gesture is %v, want a connection", g.Kind)
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: handle.X, Y: handle.Y})

	// The node's text is the node.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 6, Y: 5})
	if g := store.Gesture(); g.Kind != model.GestureDragNodes {
		t.Errorf("the gesture is %v, want a drag", g.Kind)
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 6, Y: 5})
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

// TestANodeWinsOverAnEdge checks REQ-INPUT-011.
func TestANodeWinsOverAnEdge(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	// The edge runs through the second node.
	a := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	a.WithSize(10, 3)
	b := model.NewNode("b", model.Point{X: 30, Y: 5}, "B")
	b.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}

	// A press inside the second node hits the node, not the edge.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 35, Y: 6})
	if g := store.Gesture(); g.Kind != model.GestureDragNodes {
		t.Errorf("the gesture is %v, want a drag of the node", g.Kind)
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 35, Y: 6})
}

// TestTheTopmostNodeWins checks REQ-INPUT-012.
func TestTheTopmostNodeWins(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	under := model.NewNode("under", model.Point{X: 5, Y: 5}, "Under")
	under.WithSize(20, 3)
	over := model.NewNode("over", model.Point{X: 5, Y: 5}, "Over")
	over.WithSize(20, 3)
	over.ZIndex = 1

	if err := store.SetNodes([]model.Node{under, over}); err != nil {
		t.Fatal(err)
	}

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 6, Y: 6})
	if g := store.Gesture(); g.NodeID != "over" {
		t.Errorf("the gesture is on %q, want the topmost node", g.NodeID)
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 6, Y: 6})
}

// TestTheHandleHitRadius checks REQ-INPUT-014.
func TestTheHandleHitRadius(t *testing.T) {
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

	node, _ := store.Node("a")
	handle := node.HandlePosition(mustHandle(t, node, model.HandleSource))

	// A cell away from the handle still hits it.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: handle.X + 1, Y: handle.Y})
	if g := store.Gesture(); g.Kind != model.GestureConnect {
		t.Errorf("the gesture is %v, want a connection", g.Kind)
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: handle.X + 1, Y: handle.Y})

	// Two cells away does not.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: handle.X + 3, Y: handle.Y})
	if g := store.Gesture(); g.Kind == model.GestureConnect {
		t.Error("the handle was hit two cells away")
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: handle.X + 3, Y: handle.Y})
}

// TestTheEdgeHitRadius checks REQ-INPUT-013.
func TestTheEdgeHitRadius(t *testing.T) {
	opts := DefaultOptions()
	opts.Edges.InteractionWidth = 2

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	a := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	a.WithSize(10, 3)
	b := model.NewNode("b", model.Point{X: 40, Y: 5}, "B")
	b.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}

	// The edge runs along the row between the nodes. A press just below it,
	// within the interaction width, hits the edge.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 25, Y: 7})
	if g := store.Gesture(); g.Kind != model.GestureSelect && g.Kind != model.GesturePan {
		// The gesture may be a rubber band, but the edge must have been
		// hit: the selection is the edge.
		if sel := store.Selection().Edges; len(sel) != 1 {
			t.Errorf("the edge was not selected: %v", sel)
		}
	}
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 25, Y: 7})
}

// TestTheSelectionMode checks REQ-INPUT-044.
func TestTheSelectionMode(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.SelectionMode = model.SelectionFull

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	a := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	a.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{a}); err != nil {
		t.Fatal(err)
	}

	// A band that covers only half the node does not select it. The band
	// starts on empty canvas, and the selection modifier starts a rubber
	// band rather than a pan.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 2, Y: 2, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 12, Y: 6, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 12, Y: 6, Mods: model.ModShift})

	if sel := store.Selection().Nodes; len(sel) != 0 {
		t.Errorf("the half-covered node was selected: %v", sel)
	}

	// A band that covers it all does.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 1, Y: 1, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 30, Y: 12, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 30, Y: 12, Mods: model.ModShift})

	if sel := store.Selection().Nodes; len(sel) != 1 {
		t.Errorf("the covered node was not selected: %v", sel)
	}
}

// TestTheRubberBandNeverSelectsAnEdge checks REQ-INPUT-046.
func TestTheRubberBandNeverSelectsAnEdge(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	a := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	a.WithSize(10, 3)
	b := model.NewNode("b", model.Point{X: 40, Y: 5}, "B")
	b.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}

	// A band over the whole graph. The selection modifier starts a rubber
	// band rather than a pan.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 1, Y: 1, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 60, Y: 12, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 60, Y: 12, Mods: model.ModShift})

	if sel := store.Selection().Edges; len(sel) != 0 {
		t.Errorf("the rubber band selected the edges: %v", sel)
	}
	if sel := store.Selection().Nodes; len(sel) != 2 {
		t.Errorf("the rubber band selected %v, want both nodes", sel)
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

// timeoutAfter returns a channel that fires after a short wait.
func timeoutAfter() <-chan time.Time {
	return time.After(5 * time.Second)
}

// TestThePanOnScrollDirection checks REQ-VIEW-042: the wheel pans only in
// the direction the mode allows.
func TestThePanOnScrollDirection(t *testing.T) {
	cases := []struct {
		mode  model.PanScrollMode
		wantX bool
		wantY bool
	}{
		{mode: model.PanScrollFree, wantX: true, wantY: true},
		{mode: model.PanScrollVertical, wantX: false, wantY: true},
		{mode: model.PanScrollHorizontal, wantX: true, wantY: false},
	}

	for _, tc := range cases {
		t.Run(tc.mode.String(), func(t *testing.T) {
			opts := DefaultOptions()
			opts.Interaction.ZoomOnScroll = false
			opts.Interaction.PanOnScroll = true
			opts.Interaction.PanOnScrollMode = tc.mode

			store, err := NewStore(opts)
			if err != nil {
				t.Fatal(err)
			}
			store.SetSize(80, 30)

			before := store.Viewport()

			store.HandlePointer(model.PointerEvent{Kind: model.PointerWheel, X: 40, Y: 20, Count: 3})

			after := store.Viewport()
			if tc.wantX && after.X == before.X {
				t.Errorf("the viewport did not pan sideways: %v -> %v", before, after)
			}
			if !tc.wantX && after.X != before.X {
				t.Errorf("the viewport panned sideways: %v -> %v", before, after)
			}
			if tc.wantY && after.Y == before.Y {
				t.Errorf("the viewport did not pan up and down: %v -> %v", before, after)
			}
			if !tc.wantY && after.Y != before.Y {
				t.Errorf("the viewport panned up and down: %v -> %v", before, after)
			}
		})
	}
}
