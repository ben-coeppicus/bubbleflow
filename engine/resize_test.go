package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// resize_test.go — resizing nodes.

func TestTheResizeChangesTheSize(t *testing.T) {
	store := eventStore(t)
	store.SetFocused("a")

	// The focused node's bottom-right corner, which is the last cell of
	// the box — the cell the renderer draws the handle on.
	node, _ := store.Node("a")
	size := node.EffectiveSize()
	corner := model.Point{X: node.Bounds().X + size.Width - 1, Y: node.Bounds().Y + size.Height - 1}

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: corner.X, Y: corner.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: corner.X + 4, Y: corner.Y + 2})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: corner.X + 4, Y: corner.Y + 2})

	after, _ := store.Node("a")
	if after.EffectiveSize().Width <= size.Width {
		t.Errorf("the node is %v wide, want it wider than %v", after.EffectiveSize().Width, size.Width)
	}
	if after.EffectiveSize().Height <= size.Height {
		t.Errorf("the node is %v tall, want it taller than %v", after.EffectiveSize().Height, size.Height)
	}
}

func TestTheResizeIsWholeCells(t *testing.T) {
	store := eventStore(t)
	store.SetFocused("a")

	node, _ := store.Node("a")
	size := node.EffectiveSize()
	corner := model.Point{X: node.Bounds().X + size.Width, Y: node.Bounds().Y + size.Height}

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: corner.X, Y: corner.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: corner.X + 3.5, Y: corner.Y + 1.5})

	after, _ := store.Node("a")
	width := after.EffectiveSize().Width
	if width != float64(int(width)) {
		t.Errorf("the width is %v, want a whole number of cells", width)
	}
}

func TestTheEscapeCancelsTheResize(t *testing.T) {
	store := eventStore(t)
	store.SetFocused("a")

	node, _ := store.Node("a")
	size := node.EffectiveSize()
	corner := model.Point{X: node.Bounds().X + size.Width, Y: node.Bounds().Y + size.Height}

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: corner.X, Y: corner.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: corner.X + 4, Y: corner.Y + 2})

	store.HandleKey(model.KeyEvent{Key: "esc"})

	after, _ := store.Node("a")
	if after.EffectiveSize().Width != size.Width {
		t.Errorf("the node is %v wide, want %v", after.EffectiveSize().Width, size.Width)
	}
}

// TestTheDrawnResizeCornerCanBeGrabbed checks REQ-INPUT-100.
func TestTheDrawnResizeCornerCanBeGrabbed(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	n := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	n.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{n}); err != nil {
		t.Fatal(err)
	}
	store.SetFocused("a")

	// The renderer draws the bottom-right corner on the last cell of the box.
	node, _ := store.Node("a")
	size := node.EffectiveSize()
	corner := model.Point{X: node.Bounds().X + size.Width - 1, Y: node.Bounds().Y + size.Height - 1}

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: corner.X, Y: corner.Y})

	if g := store.Gesture(); g.Kind != model.GestureResize {
		t.Errorf("the gesture is %v, want a resize", g.Kind)
	}
}

func TestKeyboardResizeChangesTheSize(t *testing.T) {
	store := keyStore(t)

	press(store, "tab")
	if store.FocusedID() != "a" {
		t.Fatalf("focused id = %q, want %q", store.FocusedID(), "a")
	}

	before := store.Nodes()[0].EffectiveSize()

	press(store, "s")
	press(store, "right")
	press(store, "down")

	after := store.Nodes()[0].EffectiveSize()
	if after.Width != before.Width+1 {
		t.Errorf("width = %v, want %v", after.Width, before.Width+1)
	}
	if after.Height != before.Height+1 {
		t.Errorf("height = %v, want %v", after.Height, before.Height+1)
	}
}

func TestKeyboardResizeTurnsOffAgain(t *testing.T) {
	store := keyStore(t)

	press(store, "tab")

	press(store, "s")
	press(store, "s")

	position := store.Nodes()[0].Position
	size := store.Nodes()[0].EffectiveSize()

	press(store, "right")

	if got := store.Nodes()[0].Position; got == position {
		t.Errorf("position = %+v, want it to change: the arrow key should move the node again", got)
	}
	if got := store.Nodes()[0].EffectiveSize(); got != size {
		t.Errorf("size = %+v, want %+v: the arrow key should not resize the node", got, size)
	}
}
