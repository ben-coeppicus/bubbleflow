package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// keyboard_test.go — the key bindings.

// TestTheFocusSkipsUnfocusableElements checks REQ-KEYS-004.
func TestTheFocusSkipsUnfocusableElements(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	a := model.NewNode("a", model.Point{}, "A")
	b := model.NewNode("b", model.Point{}, "B")
	b.Focusable = model.Bool(false)
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatal(err)
	}

	// Tab skips the unfocusable node.
	store.HandleKey(model.KeyEvent{Key: "tab"})
	if focus := store.FocusedID(); focus != "a" {
		t.Errorf("the focus is %q, want a", focus)
	}

	// And it comes back to a.
	store.HandleKey(model.KeyEvent{Key: "tab"})
	if focus := store.FocusedID(); focus != "a" {
		t.Errorf("the focus is %q, want a", focus)
	}
}

// TestBothDeleteAndBackspaceDelete checks REQ-KEYS-007.
func TestBothDeleteAndBackspaceDelete(t *testing.T) {
	for _, key := range []string{"delete", "backspace"} {
		t.Run(key, func(t *testing.T) {
			store, err := NewStore(DefaultOptions())
			if err != nil {
				t.Fatal(err)
			}
			if err := store.SetNodes([]model.Node{model.NewNode("a", model.Point{}, "A")}); err != nil {
				t.Fatal(err)
			}
			store.SetSelection([]string{"a"}, nil)

			store.HandleKey(model.KeyEvent{Key: key})

			if nodes := store.Nodes(); len(nodes) != 0 {
				t.Errorf("the node survived %q: %v", key, nodes)
			}
		})
	}
}

// TestAnUndeletableNodeIsSkipped checks REQ-KEYS-007.
func TestAnUndeletableNodeIsSkipped(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	a := model.NewNode("a", model.Point{}, "A")
	a.Deletable = model.Bool(false)
	if err := store.SetNodes([]model.Node{a}); err != nil {
		t.Fatal(err)
	}
	store.SetSelection([]string{"a"}, nil)

	store.HandleKey(model.KeyEvent{Key: "delete"})

	if nodes := store.Nodes(); len(nodes) != 1 {
		t.Errorf("the undeletable node was deleted: %v", nodes)
	}
}

// TestABindingCanBeDisabled checks REQ-KEYS-010.
func TestABindingCanBeDisabled(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.KeyMap.SelectAll = []string{}

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{model.NewNode("a", model.Point{}, "A")}); err != nil {
		t.Fatal(err)
	}

	handled := store.HandleKey(model.KeyEvent{Key: "ctrl+a"})
	if handled {
		t.Error("the key was consumed even though the binding was cleared")
	}
	if sel := store.Selection(); !sel.Empty() {
		t.Errorf("the selection is %v, want it empty", sel)
	}
}

// TestTheFocusFollowsTheEdgeAndTheNode checks REQ-STORE-023.
func TestTheFocusFollowsTheEdgeAndTheNode(t *testing.T) {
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

	// An edge can hold the focus.
	store.SetFocused("e")
	if focus := store.FocusedID(); focus != "e" {
		t.Errorf("the focus is %q, want e", focus)
	}

	// Removing it clears the focus.
	if err := store.RemoveEdge("e"); err != nil {
		t.Fatal(err)
	}
	if focus := store.FocusedID(); focus != "" {
		t.Errorf("the focus is %q, want it cleared", focus)
	}
}

func TestArrowKeysNudgeTheSelection(t *testing.T) {
	store := testStore(t)

	store.SetSelection([]string{"a"}, nil)
	store.HandleKey(model.KeyEvent{Key: "right"})

	node, _ := store.Node("a")
	if node.Position.X != 11 {
		t.Errorf("node a is at x %v, want 11", node.Position.X)
	}
}

func TestShiftArrowNudgesFurther(t *testing.T) {
	store := testStore(t)

	store.SetSelection([]string{"a"}, nil)
	store.HandleKey(model.KeyEvent{Key: "right", Mods: model.ModShift})

	node, _ := store.Node("a")
	if node.Position.X != 15 {
		t.Errorf("node a is at x %v, want 15", node.Position.X)
	}
}

func TestTabCyclesTheFocus(t *testing.T) {
	store := testStore(t)

	store.HandleKey(model.KeyEvent{Key: "tab"})
	if store.FocusedID() != "a" {
		t.Errorf("focused %q, want %q", store.FocusedID(), "a")
	}

	store.HandleKey(model.KeyEvent{Key: "tab"})
	if store.FocusedID() != "b" {
		t.Errorf("focused %q, want %q", store.FocusedID(), "b")
	}
}

func TestUnboundKeysAreNotConsumed(t *testing.T) {
	store := testStore(t)

	if store.HandleKey(model.KeyEvent{Key: "ctrl+shift+p"}) {
		t.Error("an unbound key should not be consumed")
	}
}

// TestTheFocusCyclesBackwards checks the backwards focus.
func TestTheFocusCyclesBackwards(t *testing.T) {
	store := eventStore(t)

	store.HandleKey(model.KeyEvent{Key: "tab"})
	first := store.FocusedID()

	store.HandleKey(model.KeyEvent{Key: "shift+tab"})
	if store.FocusedID() == first {
		t.Error("the focus did not move backwards")
	}
}

// TestTheCommandKeyBindingsAreLive checks REQ-KEYS-003 and REQ-KEYS-011.
func TestTheCommandKeyBindingsAreLive(t *testing.T) {
	// The names the terminal actually reports.
	for _, name := range []string{"meta+a", "super+a"} {
		if !model.KeyMatches("cmd+a", model.KeyEvent{Key: name}.Normalised()) {
			t.Errorf("%q does not match %q", "cmd+a", name)
		}
	}
	if !model.KeyMatches("meta+a", model.KeyEvent{Key: "cmd+a"}.Normalised()) {
		t.Error("\"cmd+a\" does not match \"meta+a\"")
	}

	km := model.DefaultKeyMap()
	for _, binding := range km.SelectAll {
		if binding == "cmd+a" {
			t.Error("the default key map still binds the non-canonical \"cmd+a\"")
		}
	}
}

// TestAShiftedKeyStillMatchesItsBinding checks that a shift varies an
// action rather than replacing it, so that "shift+right" nudges further than
// "right" (REQ-KEYS-006).
func TestAShiftedKeyStillMatchesItsBinding(t *testing.T) {
	// The binding "right" matches a plain right and a shifted one.
	if !model.KeyMatches("right", model.KeyEvent{Key: "right"}.Normalised()) {
		t.Error("\"right\" does not match \"right\"")
	}
	if !model.KeyMatches("right", model.KeyEvent{Key: "shift+right"}.Normalised()) {
		t.Error("\"right\" does not match \"shift+right\"")
	}

	// But a command modifier is a different command.
	if model.KeyMatches("right", model.KeyEvent{Key: "ctrl+right"}.Normalised()) {
		t.Error("\"right\" matched \"ctrl+right\"")
	}

	// A binding that names a modifier needs it.
	if model.KeyMatches("ctrl+a", model.KeyEvent{Key: "a"}.Normalised()) {
		t.Error("\"ctrl+a\" matched a plain \"a\"")
	}
	if !model.KeyMatches("ctrl+a", model.KeyEvent{Key: "ctrl+a"}.Normalised()) {
		t.Error("\"ctrl+a\" does not match \"ctrl+a\"")
	}
}

// TestTheMostSpecificBindingWins checks that a binding which names its
// modifiers beats a bare one, so that "shift+tab" moves the focus back
// rather than forward (REQ-KEYS-004).
func TestTheMostSpecificBindingWins(t *testing.T) {
	keymap := model.DefaultKeyMap()

	role, ok := model.MatchRole(keymap, model.KeyEvent{Key: "shift+tab"}.Normalised())
	if !ok {
		t.Fatal("shift+tab matched nothing")
	}
	if role != "FocusPrev" {
		t.Errorf("shift+tab matched %q, want FocusPrev", role)
	}

	role, ok = model.MatchRole(keymap, model.KeyEvent{Key: "tab"}.Normalised())
	if !ok {
		t.Fatal("tab matched nothing")
	}
	if role != "FocusNext" {
		t.Errorf("tab matched %q, want FocusNext", role)
	}

	// A command modifier is its own binding.
	role, ok = model.MatchRole(keymap, model.KeyEvent{Key: "ctrl+a"}.Normalised())
	if !ok {
		t.Fatal("ctrl+a matched nothing")
	}
	if role != "SelectAll" {
		t.Errorf("ctrl+a matched %q, want SelectAll", role)
	}
}

// TestShiftTabMovesTheFocusBack checks REQ-KEYS-004 end to end.
func TestShiftTabMovesTheFocusBack(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{}, "A"),
		model.NewNode("b", model.Point{}, "B"),
		model.NewNode("c", model.Point{}, "C"),
	}); err != nil {
		t.Fatal(err)
	}

	store.HandleKey(model.KeyEvent{Key: "tab"})
	store.HandleKey(model.KeyEvent{Key: "tab"})
	if focus := store.FocusedID(); focus != "b" {
		t.Fatalf("the focus is %q, want b", focus)
	}

	store.HandleKey(model.KeyEvent{Key: "shift+tab"})
	if focus := store.FocusedID(); focus != "a" {
		t.Errorf("the focus is %q, want a — shift+tab did not move it back", focus)
	}
}

func TestTheHeldKeysAreTracked(t *testing.T) {
	store := eventStore(t)

	store.SetKeyHeld("space", true)
	if !store.KeyHeld("space") {
		t.Error("the key should be held")
	}

	store.SetKeyHeld("space", false)
	if store.KeyHeld("space") {
		t.Error("the key should not be held")
	}
}

func TestTheHeldPanKeyPans(t *testing.T) {
	store := eventStore(t)

	store.SetKeyHeld("space", true)

	// A press on a node pans instead of dragging.
	node, _ := store.Node("a")
	at := screen(store, model.Point{X: node.Bounds().X + 2, Y: node.Bounds().Y + 1})
	before := store.Viewport().X

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: at.X, Y: at.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: at.X + 5, Y: at.Y})

	if store.Viewport().X == before {
		t.Error("the viewport should have panned")
	}
}

func TestTheKeyReleaseIsRecorded(t *testing.T) {
	store := eventStore(t)

	store.HandleKey(model.KeyEvent{Key: "space"})
	if !store.KeyHeld("space") {
		t.Error("the key should be held after the press")
	}

	store.HandleKey(model.KeyEvent{Key: "space", Released: true})
	if store.KeyHeld("space") {
		t.Error("the key should not be held after the release")
	}
}

func TestTheChromeFocusIsSet(t *testing.T) {
	store := eventStore(t)

	store.SetChromeFocus(ControlZoomIn.ID())
	if store.ChromeFocus() != ControlZoomIn.ID() {
		t.Errorf("the chrome focus is %q", store.ChromeFocus())
	}

	// The element focus gives way to the chrome.
	store.SetFocused("a")
	store.SetChromeFocus(ControlZoomIn.ID())
	if store.FocusedID() != "" {
		t.Error("the element focus should have been given up")
	}

	// An unknown id is ignored.
	store.SetChromeFocus("nope")
	if store.ChromeFocus() != ControlZoomIn.ID() {
		t.Errorf("the chrome focus is %q, want it unchanged", store.ChromeFocus())
	}
}

func TestDeletingRemovesTheSelection(t *testing.T) {
	store := testStore(t)

	store.SetSelection([]string{"a"}, nil)
	store.HandleKey(model.KeyEvent{Key: "delete"})

	if _, ok := store.Node("a"); ok {
		t.Error("node a should have been deleted")
	}
}
