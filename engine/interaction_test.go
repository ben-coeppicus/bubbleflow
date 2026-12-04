package engine

import (
	"testing"
	"time"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// interaction_test.go — the interaction machine: the dispatch and the lifecycle of a gesture.
//
// The gesture state machine is unit-tested here: it is driven with synthetic
// pointer events, and no terminal is involved (REQ-QUAL-020).

func TestPointerDownOnANodeSelectsIt(t *testing.T) {
	store := testStore(t)

	down(store, screen(store, model.Point{X: 15, Y: 6}))
	up(store, screen(store, model.Point{X: 15, Y: 6}))

	if !store.Selection().HasNode("a") {
		t.Errorf("node a should be selected, got %+v", store.Selection())
	}
}

func TestEdgeClickSelectsTheEdge(t *testing.T) {
	store := testStore(t)

	_ = store.AddEdge(model.NewEdge("e", "a", "b"))

	// Click on the edge's midpoint. With the source on the right and the
	// target on the left, the bezier is a straight horizontal line.
	middle := screen(store, model.Point{X: 45, Y: 7.5})
	down(store, middle)
	up(store, middle)

	if !store.Selection().HasEdge("e") {
		t.Errorf("the edge should be selected, got %+v", store.Selection())
	}
}

// TestAPressOnANodeFocusesIt checks REQ-KEYS-013: the pointer moves the
// focus, so that a click and `Tab` then `Enter` leave the flow in the same
// state.
func TestAPressOnANodeFocusesIt(t *testing.T) {
	store := testStore(t)

	down(store, screen(store, model.Point{X: 15, Y: 6}))
	up(store, screen(store, model.Point{X: 15, Y: 6}))

	if got := store.FocusedID(); got != "a" {
		t.Errorf("the focused id is %q, want %q", got, "a")
	}
}

// TestAPressOnAnEdgeFocusesIt checks REQ-KEYS-013.
func TestAPressOnAnEdgeFocusesIt(t *testing.T) {
	store := testStore(t)

	_ = store.AddEdge(model.NewEdge("e", "a", "b"))

	middle := screen(store, model.Point{X: 45, Y: 7.5})
	down(store, middle)
	up(store, middle)

	if got := store.FocusedID(); got != "e" {
		t.Errorf("the focused id is %q, want %q", got, "e")
	}
}

// TestANodeThatCannotBeFocusedIsNotFocused checks REQ-KEYS-013: the pointer
// and the keyboard agree on which elements can hold the focus.
func TestANodeThatCannotBeFocusedIsNotFocused(t *testing.T) {
	store := testStore(t)

	no := false
	node, _ := store.Node("a")
	node.Focusable = &no
	if err := store.UpdateNode("a", func(n *model.Node) { n.Focusable = &no }); err != nil {
		t.Fatalf("UpdateNode: %v", err)
	}

	down(store, screen(store, model.Point{X: 15, Y: 6}))
	up(store, screen(store, model.Point{X: 15, Y: 6}))

	if got := store.FocusedID(); got != "" {
		t.Errorf("the focused id is %q, want none", got)
	}
}

// TestAPressOnTheGraphTakesTheFocusOffTheChrome checks REQ-KEYS-013: the
// graph and the chrome do not hold the focus at the same time.
func TestAPressOnTheGraphTakesTheFocusOffTheChrome(t *testing.T) {
	store := testStore(t)

	store.SetChromeFocus(ControlZoomIn.ID())
	if store.ChromeFocus() == "" {
		t.Fatal("the chrome focus was not set")
	}

	down(store, screen(store, model.Point{X: 15, Y: 6}))
	up(store, screen(store, model.Point{X: 15, Y: 6}))

	if got := store.ChromeFocus(); got != "" {
		t.Errorf("the chrome focus is %q, want none", got)
	}
	if got := store.FocusedID(); got != "a" {
		t.Errorf("the focused id is %q, want %q", got, "a")
	}
}

// TestASecondaryClickFiresWithoutPanningOnDrag checks REQ-INPUT-130.
func TestASecondaryClickFiresWithoutPanningOnDrag(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.PanOnDrag = false

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	fired := make(chan model.SecondaryTarget, 1)
	store.opts.Events.OnSecondaryClick = func(target model.SecondaryTarget, ev model.PointerEvent) {
		fired <- target
	}

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 40, Y: 20, Button: model.MouseRight})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 40, Y: 20, Button: model.MouseRight})

	select {
	case target := <-fired:
		if target.Kind != model.SecondaryTargetPane {
			t.Errorf("the target is %v, want the pane", target.Kind)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the secondary click did not fire")
	}
}

// TestTheGestureStateMachine drives the gesture machine over synthetic
// pointer events.
func TestTheGestureStateMachine(t *testing.T) {
	cases := []gestureCase{
		{
			name: "a press on a node starts a drag",
			events: []model.PointerEvent{
				{Kind: model.PointerDown, X: 6, Y: 5},
			},
			wantGesture:   model.GestureDragNodes,
			wantSelection: []string{"a"},
		},
		{
			name: "a press on empty canvas starts a pan",
			events: []model.PointerEvent{
				{Kind: model.PointerDown, X: 60, Y: 20},
			},
			wantGesture: model.GesturePan,
		},
		{
			name: "a press on a node and a release is a click",
			events: []model.PointerEvent{
				{Kind: model.PointerDown, X: 6, Y: 5},
				{Kind: model.PointerUp, X: 6, Y: 5},
			},
			wantGesture:   model.GestureNone,
			wantSelection: []string{"a"},
		},
		{
			name: "a drag past the threshold moves the node",
			events: []model.PointerEvent{
				{Kind: model.PointerDown, X: 6, Y: 5},
				{Kind: model.PointerMove, X: 16, Y: 5},
			},
			wantGesture:      model.GestureDragNodes,
			wantNodePosition: &model.Point{X: 15, Y: 5},
		},
		{
			name: "a drag within the threshold does not move the node",
			events: []model.PointerEvent{
				{Kind: model.PointerDown, X: 6, Y: 5},
				{Kind: model.PointerMove, X: 7, Y: 5},
			},
			wantGesture:      model.GestureDragNodes,
			wantNodePosition: &model.Point{X: 5, Y: 5},
		},
		{
			name: "a release ends the gesture",
			events: []model.PointerEvent{
				{Kind: model.PointerDown, X: 6, Y: 5},
				{Kind: model.PointerMove, X: 16, Y: 5},
				{Kind: model.PointerUp, X: 16, Y: 5},
			},
			wantGesture:      model.GestureNone,
			wantNodePosition: &model.Point{X: 15, Y: 5},
		},
		{
			name: "a press on a handle starts a connection",
			events: []model.PointerEvent{
				{Kind: model.PointerDown, X: 15, Y: 6},
			},
			wantGesture: model.GestureConnect,
		},
		{
			name: "a middle button press starts a pan",
			events: []model.PointerEvent{
				{Kind: model.PointerDown, X: 6, Y: 5, Button: model.MouseMiddle},
			},
			wantGesture: model.GesturePan,
		},
		{
			name: "a right button press starts a pan",
			events: []model.PointerEvent{
				{Kind: model.PointerDown, X: 6, Y: 5, Button: model.MouseRight},
			},
			wantGesture: model.GesturePan,
		},
		{
			name: "a wheel over the canvas does not start a gesture",
			events: []model.PointerEvent{
				{Kind: model.PointerWheel, X: 40, Y: 20, Count: 1},
			},
			wantGesture: model.GestureNone,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := gestureStore(t)

			for _, ev := range tc.events {
				store.HandlePointer(ev)
			}

			if got := store.Gesture().Kind; got != tc.wantGesture {
				t.Errorf("the gesture is %v, want %v", got, tc.wantGesture)
			}

			if tc.wantNodePosition != nil {
				node, ok := store.Node("a")
				if !ok {
					t.Fatal("the node is missing")
				}
				if node.Position != *tc.wantNodePosition {
					t.Errorf("the node is at %v, want %v", node.Position, *tc.wantNodePosition)
				}
			}

			if tc.wantSelection != nil {
				got := store.Selection().Nodes
				if len(got) != len(tc.wantSelection) {
					t.Errorf("the selection is %v, want %v", got, tc.wantSelection)
					return
				}
				for i, id := range got {
					if id != tc.wantSelection[i] {
						t.Errorf("the selection is %v, want %v", got, tc.wantSelection)
						return
					}
				}
			}
		})
	}
}

// gestureCase is one synthetic pointer gesture.
type gestureCase struct {
	// name identifies the case.
	name string

	// events are the pointer events, in order.
	events []model.PointerEvent

	// wantGesture is the gesture the engine should be in at the end.
	// An empty kind means "no gesture".
	wantGesture model.GestureKind

	// wantNodePosition is where the node should have ended up. It is
	// checked only when set.
	wantNodePosition *model.Point

	// wantSelection is the selection the engine should have ended up
	// with. It is checked only when set.
	wantSelection []string
}

// gestureStore builds a store with two nodes, ready for a gesture.
func gestureStore(t *testing.T) *Store {
	t.Helper()

	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(80, 30)

	a := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	a.WithSize(10, 3)
	b := model.NewNode("b", model.Point{X: 40, Y: 5}, "B")
	b.WithSize(10, 3)

	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	return store
}

func TestMouseCanBeDisabled(t *testing.T) {
	store := testStore(t)
	store.opts.Interaction.EnableMouse = false

	start := screen(store, model.Point{X: 15, Y: 6})
	down(store, start)
	move(store, model.Point{X: start.X + 10, Y: start.Y})
	up(store, model.Point{X: start.X + 10, Y: start.Y})

	node, _ := store.Node("a")
	if node.Position.X != 10 {
		t.Errorf("node a moved to x %v even though the mouse is disabled", node.Position.X)
	}
}
