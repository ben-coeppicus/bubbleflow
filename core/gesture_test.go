package core

import "testing"

// The tests in this file drive the gesture state machine with table-driven
// cases over synthetic pointer events (REQ-QUAL-020).
//
// The state machine is where the engine's behaviour is decided, so it is
// tested by cases rather than by one-off functions: each case says what the
// pointer did and what the engine should have done.

// gestureCase is one synthetic pointer gesture.
type gestureCase struct {
	// name identifies the case.
	name string

	// events are the pointer events, in order.
	events []PointerEvent

	// wantGesture is the gesture the engine should be in at the end.
	// An empty kind means "no gesture".
	wantGesture GestureKind

	// wantNodePosition is where the node should have ended up. It is
	// checked only when set.
	wantNodePosition *Point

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

	a := NewNode("a", Point{X: 5, Y: 5}, "A")
	a.WithSize(10, 3)
	b := NewNode("b", Point{X: 40, Y: 5}, "B")
	b.WithSize(10, 3)

	if err := store.SetNodes([]Node{a, b}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	return store
}

// TestTheGestureStateMachine drives the gesture machine over synthetic
// pointer events.
func TestTheGestureStateMachine(t *testing.T) {
	cases := []gestureCase{
		{
			name: "a press on a node starts a drag",
			events: []PointerEvent{
				{Kind: PointerDown, X: 6, Y: 5},
			},
			wantGesture:   GestureDragNodes,
			wantSelection: []string{"a"},
		},
		{
			name: "a press on empty canvas starts a pan",
			events: []PointerEvent{
				{Kind: PointerDown, X: 60, Y: 20},
			},
			wantGesture: GesturePan,
		},
		{
			name: "a press on a node and a release is a click",
			events: []PointerEvent{
				{Kind: PointerDown, X: 6, Y: 5},
				{Kind: PointerUp, X: 6, Y: 5},
			},
			wantGesture:   GestureNone,
			wantSelection: []string{"a"},
		},
		{
			name: "a drag past the threshold moves the node",
			events: []PointerEvent{
				{Kind: PointerDown, X: 6, Y: 5},
				{Kind: PointerMove, X: 16, Y: 5},
			},
			wantGesture:      GestureDragNodes,
			wantNodePosition: &Point{X: 15, Y: 5},
		},
		{
			name: "a drag within the threshold does not move the node",
			events: []PointerEvent{
				{Kind: PointerDown, X: 6, Y: 5},
				{Kind: PointerMove, X: 7, Y: 5},
			},
			wantGesture:      GestureDragNodes,
			wantNodePosition: &Point{X: 5, Y: 5},
		},
		{
			name: "a release ends the gesture",
			events: []PointerEvent{
				{Kind: PointerDown, X: 6, Y: 5},
				{Kind: PointerMove, X: 16, Y: 5},
				{Kind: PointerUp, X: 16, Y: 5},
			},
			wantGesture:      GestureNone,
			wantNodePosition: &Point{X: 15, Y: 5},
		},
		{
			name: "a press on a handle starts a connection",
			events: []PointerEvent{
				{Kind: PointerDown, X: 15, Y: 6},
			},
			wantGesture: GestureConnect,
		},
		{
			name: "a middle button press starts a pan",
			events: []PointerEvent{
				{Kind: PointerDown, X: 6, Y: 5, Button: MouseMiddle},
			},
			wantGesture: GesturePan,
		},
		{
			name: "a right button press starts a pan",
			events: []PointerEvent{
				{Kind: PointerDown, X: 6, Y: 5, Button: MouseRight},
			},
			wantGesture: GesturePan,
		},
		{
			name: "a wheel over the canvas does not start a gesture",
			events: []PointerEvent{
				{Kind: PointerWheel, X: 40, Y: 20, Count: 1},
			},
			wantGesture: GestureNone,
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

// TestTheKeyboardStateMachine drives the keyboard model over synthetic key
// events.
func TestTheKeyboardStateMachine(t *testing.T) {
	cases := []struct {
		name           string
		keys           []KeyEvent
		wantFocused    string
		wantSelection  []string
		wantGestureOff bool
	}{
		{
			name:        "tab moves the focus on",
			keys:        []KeyEvent{{Key: "tab"}},
			wantFocused: "a",
		},
		{
			name:        "tab twice moves the focus on again",
			keys:        []KeyEvent{{Key: "tab"}, {Key: "tab"}},
			wantFocused: "b",
		},
		{
			name:        "shift+tab moves the focus back",
			keys:        []KeyEvent{{Key: "tab"}, {Key: "tab"}, {Key: "shift+tab"}},
			wantFocused: "a",
		},
		{
			name:          "enter selects the focused element",
			keys:          []KeyEvent{{Key: "tab"}, {Key: "enter"}},
			wantFocused:   "a",
			wantSelection: []string{"a"},
		},
		{
			name:          "ctrl+a selects everything",
			keys:          []KeyEvent{{Key: "ctrl+a"}},
			wantSelection: []string{"a", "b"},
		},
		{
			name:        "an unknown key is not consumed",
			keys:        []KeyEvent{{Key: "not-a-key"}},
			wantFocused: "",
		},
		{
			name:          "escape clears the selection",
			keys:          []KeyEvent{{Key: "ctrl+a"}, {Key: "esc"}},
			wantSelection: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := gestureStore(t)

			for _, key := range tc.keys {
				store.HandleKey(key)
			}

			if got := store.FocusedID(); got != tc.wantFocused {
				t.Errorf("the focus is %q, want %q", got, tc.wantFocused)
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
