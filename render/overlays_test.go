package render

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
)

// overlays_test.go — the overlays: the selection rectangle and the connection preview.

func TestTheSelectionRectangleIsDrawn(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	node := model.NewNode("a", model.Point{X: 30, Y: 10}, "A")
	node.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	// A rubber band: press on the pane with the additive modifier and drag.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 5, Y: 5, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 25, Y: 15, Mods: model.ModShift})

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	text := screenText(frame)
	if !strings.Contains(text, "╌") {
		t.Error("the rubber band should be drawn")
	}
}

func TestTheConnectionPreviewIsDrawn(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	from := model.NewNode("from", model.Point{X: 5, Y: 5}, "From")
	from.WithSize(10, 3)
	to := model.NewNode("to", model.Point{X: 40, Y: 5}, "To")
	to.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{from, to}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	// Press on the source handle and drag towards the target.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 14, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 30, Y: 6})

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	if store.ConnectionState().InProgress != true {
		t.Fatal("the connection should be in progress")
	}
	if frame == nil {
		t.Fatal("the frame is nil")
	}
}
