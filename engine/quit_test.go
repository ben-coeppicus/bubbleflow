package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// quit_test.go — the quit request.

// TestTheQuitKeyAsksTheProgramToEnd checks that the quit key records the
// request.
func TestTheQuitKeyAsksTheProgramToEnd(t *testing.T) {
	store := newTestStore(t)

	if store.QuitRequested() {
		t.Error("the store asks to quit before any key is pressed")
	}

	if !store.HandleKey(model.KeyEvent{Key: "q"}) {
		t.Error("the quit key is not consumed")
	}

	if !store.QuitRequested() {
		t.Error("the quit key did not ask the program to end")
	}
}

// TestTheQuitKeyCanBeRebound checks that the quit key is an ordinary
// binding: the host chooses the key.
func TestTheQuitKeyCanBeRebound(t *testing.T) {
	keymap := model.DefaultKeyMap()
	keymap.Quit = []string{"ctrl+q"}

	store := newTestStoreWithKeyMap(t, keymap)

	store.HandleKey(model.KeyEvent{Key: "q"})
	if store.QuitRequested() {
		t.Error("the old quit key still asks the program to end")
	}

	store.HandleKey(model.KeyEvent{Key: "ctrl+q"})
	if !store.QuitRequested() {
		t.Error("the new quit key does not ask the program to end")
	}
}

// TestTheQuitKeyCanBeDisabled checks that a host can keep the key for
// itself.
func TestTheQuitKeyCanBeDisabled(t *testing.T) {
	keymap := model.DefaultKeyMap()
	keymap.Quit = nil

	store := newTestStoreWithKeyMap(t, keymap)

	if store.HandleKey(model.KeyEvent{Key: "q"}) {
		t.Error("the quit key is consumed although the binding is empty")
	}

	if store.QuitRequested() {
		t.Error("the program asks to end although the binding is empty")
	}
}

// TestTheQuitRequestIsSticky checks that the request stays until the
// program ends.
func TestTheQuitRequestIsSticky(t *testing.T) {
	store := newTestStore(t)

	store.HandleKey(model.KeyEvent{Key: "q"})

	// Another key does not take the request back.
	store.HandleKey(model.KeyEvent{Key: "tab"})

	if !store.QuitRequested() {
		t.Error("the request was taken back")
	}
}

// TestTheQuitKeyWorksDuringAGesture checks that the user can leave the
// program while a gesture is in progress.
func TestTheQuitKeyWorksDuringAGesture(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(120, 40)

	a := model.NewNode("a", model.Point{X: 10, Y: 5}, "A")
	a.WithSize(20, 5)
	b := model.NewNode("b", model.Point{X: 60, Y: 5}, "B")
	b.WithSize(20, 5)

	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	// Start a connection, and leave the program in the middle of it.
	store.HandleKey(model.KeyEvent{Key: "c"})
	store.HandleKey(model.KeyEvent{Key: "right"})

	store.HandleKey(model.KeyEvent{Key: "q"})

	if !store.QuitRequested() {
		t.Error("the quit key does not work during a gesture")
	}
}

// newTestStoreWithKeyMap returns a store with the given key map.
func newTestStoreWithKeyMap(t *testing.T, keymap model.KeyMap) *Store {
	t.Helper()

	opts := DefaultOptions()
	opts.Interaction.KeyMap = keymap

	store, err := NewStore(opts)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	return store
}
