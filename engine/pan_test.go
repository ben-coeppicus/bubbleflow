package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// pan_test.go — panning and zooming the viewport.

func TestDraggingThePanePansTheViewport(t *testing.T) {
	store := testStore(t)

	before := store.Viewport()
	down(store, model.Point{X: 100, Y: 30})
	move(store, model.Point{X: 110, Y: 25})
	up(store, model.Point{X: 110, Y: 25})

	after := store.Viewport()
	if after.X != before.X+10 || after.Y != before.Y-5 {
		t.Errorf("viewport moved to %v, want {%v %v}", after, before.X+10, before.Y-5)
	}
}

func TestWheelZoomsTheViewport(t *testing.T) {
	store := testStore(t)

	before := store.GetZoom()
	store.HandlePointer(model.PointerEvent{Kind: model.PointerWheel, X: 60, Y: 20, Count: 1})

	if store.GetZoom() <= before {
		t.Errorf("zoom is %v, want more than %v", store.GetZoom(), before)
	}
}

func TestDoubleClickZoomsIn(t *testing.T) {
	store := testStore(t)

	before := store.GetZoom()
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDoubleClick, X: 110, Y: 35, Count: 2})

	if store.GetZoom() <= before {
		t.Errorf("zoom is %v, want more than %v", store.GetZoom(), before)
	}
}

// TestAMiddleButtonAlwaysPans checks REQ-INPUT-042.
func TestAMiddleButtonAlwaysPans(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.PanOnDrag = false

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	before := store.Viewport()

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 40, Y: 20, Button: model.MouseMiddle})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 50, Y: 20, Button: model.MouseMiddle})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 50, Y: 20, Button: model.MouseMiddle})

	if after := store.Viewport(); after == before {
		t.Error("a middle-button drag did not pan the viewport")
	}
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

// TestAJitterDoesNotPanThePane checks REQ-INPUT-041.
func TestAJitterDoesNotPanThePane(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	before := store.Viewport()

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 40, Y: 20})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 41, Y: 20})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 41, Y: 20})

	if after := store.Viewport(); after != before {
		t.Errorf("a one-cell jitter panned the pane: %v -> %v", before, after)
	}
}

func TestTheEscapeCancelsThePan(t *testing.T) {
	store := eventStore(t)

	before := store.Viewport()

	at := screen(store, model.Point{X: 100, Y: 30})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: at.X, Y: at.Y})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: at.X + 8, Y: at.Y})

	store.HandleKey(model.KeyEvent{Key: "esc"})

	if store.Viewport() != before {
		t.Errorf("the viewport is %v, want %v", store.Viewport(), before)
	}
}

// TestTheWheelPansAndZooms checks the wheel.
func TestTheWheelPansAndZooms(t *testing.T) {
	store := eventStore(t)

	before := store.Viewport().Zoom
	store.HandlePointer(model.PointerEvent{Kind: model.PointerWheel, X: 10, Y: 10, Count: 1})
	if store.Viewport().Zoom <= before {
		t.Error("the wheel should zoom")
	}

	opts := store.Options()
	opts.Interaction.ZoomOnScroll = false
	opts.Interaction.PanOnScroll = true
	store.opts = opts

	x := store.Viewport().X
	store.HandlePointer(model.PointerEvent{Kind: model.PointerWheel, X: 10, Y: 10, Count: 1})
	if store.Viewport().X == x {
		t.Error("the wheel should pan")
	}
}

// TestTheWheelZoomsInAndOut checks REQ-VIEW-040.
func TestTheWheelZoomsInAndOut(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	before := store.Viewport().Zoom

	// A wheel up zooms in.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerWheel, X: 10, Y: 10, Count: 1})
	zoomedIn := store.Viewport().Zoom
	if zoomedIn <= before {
		t.Errorf("a wheel up did not zoom in: %v -> %v", before, zoomedIn)
	}

	// A wheel down zooms out.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerWheel, X: 10, Y: 10, Count: -1})
	zoomedOut := store.Viewport().Zoom
	if zoomedOut >= zoomedIn {
		t.Errorf("a wheel down did not zoom out: %v -> %v", zoomedIn, zoomedOut)
	}
}

// TestTheZoomActivationKeyZoomsWhilePanning checks REQ-VIEW-043.
func TestTheZoomActivationKeyZoomsWhilePanning(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.ZoomOnScroll = false
	opts.Interaction.PanOnScroll = true

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	before := store.Viewport().Zoom

	// Holding the activation key zooms even though the wheel pans.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerWheel, X: 10, Y: 10, Count: 1, Mods: model.ModCtrl})

	if after := store.Viewport().Zoom; after == before {
		t.Errorf("the zoom activation key did not zoom: %v -> %v", before, after)
	}
}

// TestTheConflictingWheelOptionsAreReported checks REQ-VIEW-041.
func TestTheConflictingWheelOptionsAreReported(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.ZoomOnScroll = true
	opts.Interaction.PanOnScroll = true

	var warned []string
	opts.Warn = func(message string) {
		warned = append(warned, message)
	}

	if _, err := NewStore(opts); err != nil {
		t.Fatal(err)
	}
	if len(warned) == 0 {
		t.Error("the conflicting wheel options were not reported")
	}
}
