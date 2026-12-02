package engine

import (
	"github.com/ben-coeppicus/bubbleflow/model"
	"testing"
)

// keys_test.go — the keys the user is holding.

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
