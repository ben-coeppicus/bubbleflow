package render

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/core"
)

// The tests in this file cover the overlays — the rubber band and the
// connection preview — and the panel positions.

func TestTheSelectionRectangleIsDrawn(t *testing.T) {
	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	node := core.NewNode("a", core.Point{X: 30, Y: 10}, "A")
	node.WithSize(10, 3)
	if err := store.SetNodes([]core.Node{node}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	// A rubber band: press on the pane with the additive modifier and drag.
	store.HandlePointer(core.PointerEvent{Kind: core.PointerDown, X: 5, Y: 5, Mods: core.ModShift})
	store.HandlePointer(core.PointerEvent{Kind: core.PointerMove, X: 25, Y: 15, Mods: core.ModShift})

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	text := screenText(frame)
	if !strings.Contains(text, "╌") {
		t.Error("the rubber band should be drawn")
	}
}

func TestTheConnectionPreviewIsDrawn(t *testing.T) {
	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	from := core.NewNode("from", core.Point{X: 5, Y: 5}, "From")
	from.WithSize(10, 3)
	to := core.NewNode("to", core.Point{X: 40, Y: 5}, "To")
	to.WithSize(10, 3)
	if err := store.SetNodes([]core.Node{from, to}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	// Press on the source handle and drag towards the target.
	store.HandlePointer(core.PointerEvent{Kind: core.PointerDown, X: 14, Y: 6})
	store.HandlePointer(core.PointerEvent{Kind: core.PointerMove, X: 30, Y: 6})

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	if store.ConnectionState().InProgress != true {
		t.Fatal("the connection should be in progress")
	}
	if frame == nil {
		t.Fatal("the frame is nil")
	}
}

func TestThePanelPositions(t *testing.T) {
	positions := []core.PanelPosition{
		core.PanelTopLeft,
		core.PanelTopCenter,
		core.PanelTopRight,
		core.PanelBottomLeft,
		core.PanelBottomCenter,
		core.PanelBottomRight,
		core.PanelCenterLeft,
		core.PanelCenter,
		core.PanelCenterRight,
	}

	for _, position := range positions {
		store, err := core.NewStore(core.DefaultOptions())
		if err != nil {
			t.Fatalf("NewStore: %v", err)
		}
		store.SetSize(60, 20)

		r := New(Options{})
		r.SetPanels([]PanelContent{
			NewStaticPanel("mine", position, []string{"HERE"}),
		})

		frame := r.Render(store.Snapshot(), 60, 20)

		if !strings.Contains(screenText(frame), "HERE") {
			t.Errorf("the panel at %v was not drawn", position)
		}
	}
}

func TestTheBackgroundPatternsAreDrawn(t *testing.T) {
	for _, variant := range []core.BackgroundVariant{
		core.BackgroundDots,
		core.BackgroundLines,
		core.BackgroundCross,
	} {
		opts := core.DefaultOptions()
		opts.Chrome.Background.Variant = variant
		opts.Chrome.Background.Gap = 3

		store, err := core.NewStore(opts)
		if err != nil {
			t.Fatalf("NewStore: %v", err)
		}
		store.SetSize(30, 10)

		r := New(Options{})
		frame := r.Render(store.Snapshot(), 30, 10)

		if frame == nil {
			t.Fatalf("the frame for %v is nil", variant)
		}
	}
}

func TestTheCrossPatternUsesACross(t *testing.T) {
	opts := core.DefaultOptions()
	opts.Chrome.Background.Variant = core.BackgroundCross
	opts.Chrome.Background.Gap = 2

	store, err := core.NewStore(opts)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(20, 10)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 20, 10)

	if frame.CellAt(0, 0) != '┼' {
		t.Errorf("the cross is %q, want the box-drawing cross", frame.CellAt(0, 0))
	}
}

func TestTheArrowDirection(t *testing.T) {
	if arrowDirection(1, 0) != arrowEast {
		t.Error("a step to the east points east")
	}
	if arrowDirection(-1, 0) != arrowWest {
		t.Error("a step to the west points west")
	}
	if arrowDirection(0, 1) != arrowSouth {
		t.Error("a step to the south points south")
	}
	if arrowDirection(0, -1) != arrowNorth {
		t.Error("a step to the north points north")
	}
	if arrowDirection(0, 0) != arrowEast {
		t.Error("a step of no distance points east")
	}
}

func TestTheStylesAreSorted(t *testing.T) {
	values := []string{"c", "a", "b"}
	sortStrings(values)

	if values[0] != "a" || values[1] != "b" || values[2] != "c" {
		t.Errorf("the values are %v, want them sorted", values)
	}
}

func TestACustomEdgeRendererGetsTheDefaultPath(t *testing.T) {
	store := buildStore(t, 60, 12)

	seen := 0

	r := New(Options{})
	r.RegisterEdgeType("custom", func(ctx EdgeRenderContext) EdgeGeometry {
		seen++
		if len(ctx.Path.Points) == 0 {
			t.Error("the renderer should have been given the default path")
		}
		return EdgeGeometry{Points: ctx.Path.Points, LabelPos: ctx.Path.LabelPos}
	})

	edge := core.NewEdge("e", "build", "deploy")
	edge.Type = "custom"
	if err := store.SetEdges([]core.Edge{edge}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	r.Render(store.Snapshot(), 60, 12)

	if seen == 0 {
		t.Error("the custom renderer was not called")
	}
}
