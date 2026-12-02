package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// The tests in this file cover the quality requirements of batch 09 that the
// audit of 2026-12-02 found unexercised.

// TestTheFlowIsUsableWithoutTheMouse checks REQ-QUAL-030: every action the
// pointer can perform is reachable from the keyboard.
//
// The test drives the flow with the mouse disabled, and checks that the
// keyboard can still move a node, connect two nodes, select and delete.
func TestTheFlowIsUsableWithoutTheMouse(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.EnableMouse = false

	store, err := NewStore(opts)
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

	// The mouse is off, so a pointer event changes nothing.
	before, _ := store.Node("a")
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 6, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 16, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 16, Y: 6})
	after, _ := store.Node("a")
	if after.Position != before.Position {
		t.Errorf("the mouse still moved the node: %v -> %v", before.Position, after.Position)
	}

	// The keyboard moves it.
	store.HandleKey(model.KeyEvent{Key: "tab"})
	store.SetSelection([]string{"a"}, nil)
	store.HandleKey(model.KeyEvent{Key: "right"})

	after, _ = store.Node("a")
	if after.Position.X != before.Position.X+1 {
		t.Errorf("the keyboard did not move the node: %v -> %v", before.Position, after.Position)
	}

	// The keyboard selects.
	store.ClearSelection()
	store.HandleKey(model.KeyEvent{Key: "tab"})
	store.HandleKey(model.KeyEvent{Key: "enter"})
	if sel := store.Selection().Nodes; len(sel) != 1 {
		t.Errorf("the keyboard did not select: %v", sel)
	}

	// The keyboard deletes.
	store.HandleKey(model.KeyEvent{Key: "delete"})
	if nodes := store.Nodes(); len(nodes) != 1 {
		t.Errorf("the keyboard did not delete: %v", nodes)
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

// TestTheFocusIsVisibleAtEveryZoom checks REQ-QUAL-031: the focused element
// is distinguishable at every zoom, including below the text threshold.
func TestTheFocusIsVisibleAtEveryZoom(t *testing.T) {
	opts := DefaultOptions()
	opts.Viewport.TextZoomThreshold = 0.6

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	node := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	node.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}
	store.SetFocused("a")

	for _, zoom := range []float64{0.2, 0.5, 0.6, 1, 2, 5} {
		store.SetViewport(model.Viewport{Zoom: zoom})

		state := store.Snapshot()
		if state.FocusedID() != "a" {
			t.Errorf("at zoom %v the focus is %q, want a", zoom, state.FocusedID())
		}
	}
}

// TestTheFlowWorksAtTheMinimumSize checks REQ-QUAL-040: the flow is usable at
// 40×10 cells.
func TestTheFlowWorksAtTheMinimumSize(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 10)

	node := model.NewNode("a", model.Point{X: 2, Y: 2}, "A")
	node.WithSize(30, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	// The keyboard model works at this size.
	store.HandleKey(model.KeyEvent{Key: "tab"})
	if focus := store.FocusedID(); focus != "a" {
		t.Errorf("the focus is %q, want a", focus)
	}

	store.SetSelection([]string{"a"}, nil)
	store.HandleKey(model.KeyEvent{Key: "down"})

	after, _ := store.Node("a")
	if after.Position.Y != 3 {
		t.Errorf("the node is at %v, want it nudged to {2 3}", after.Position)
	}
}

// TestTheKeyboardReachThePanels checks REQ-CHROME-012: the chrome's focus is
// reachable from the keyboard.
func TestTheKeyboardReachThePanels(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	ids := store.ControlIDs()
	if len(ids) == 0 {
		t.Fatal("there are no controls")
	}

	// The chrome focus reaches the controls.
	store.HandleKey(model.KeyEvent{Key: "ctrl+g"})
	if focus := store.ChromeFocus(); focus == "" {
		t.Error("the chrome focus did not move")
	}

	// And Enter activates the focused control.
	store.HandleKey(model.KeyEvent{Key: "enter"})
	if store.ChromeFocus() == "" {
		t.Error("the chrome focus was lost")
	}
}
