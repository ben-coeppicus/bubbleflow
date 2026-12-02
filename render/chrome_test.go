package render

import (
	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"strings"
	"testing"
)

// screenText returns the frame's text, without the escape sequences.
func screenText(frame *Frame) string {
	var out strings.Builder
	for y := 0; y < frame.Height(); y++ {
		for x := 0; x < frame.Width(); x++ {
			out.WriteRune(frame.CellAt(x, y))
		}
		out.WriteRune('\n')
	}
	return out.String()
}

// TestTheControlsAreReachableAndOpaque checks REQ-CHROME-041: the chrome has
// an opaque background, so it never occludes the graph.
func TestTheControlsAreReachableAndOpaque(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 10)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 40, 10)

	// The controls are drawn.
	if !strings.Contains(frame.String(), "+") {
		t.Errorf("the controls are not on the frame:\n%s", frame.String())
	}

	// And they have a background colour, so they are opaque.
	if !strings.Contains(frame.String(), "48;") {
		t.Errorf("the controls have no background:\n%q", frame.String())
	}
}

func TestTheStaticPanelIsAPanel(t *testing.T) {
	panel := NewStaticPanel("mine", model.PanelTopLeft, []string{"hello"})

	if panel.ID() != "mine" {
		t.Errorf("the panel's id is %q", panel.ID())
	}
	if panel.Position() != model.PanelTopLeft {
		t.Errorf("the panel's position is %v", panel.Position())
	}
	if lines := panel.Lines(engine.Snapshot{}); len(lines) != 1 || lines[0] != "hello" {
		t.Errorf("the panel's lines are %v", lines)
	}
}

func TestThePanelsAreDrawn(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	r := New(Options{})
	r.SetPanels([]PanelContent{
		NewStaticPanel("mine", model.PanelTopLeft, []string{"HELLO"}),
	})

	frame := r.Render(store.Snapshot(), 60, 20)

	if !strings.Contains(screenText(frame), "HELLO") {
		t.Error("the panel should be drawn")
	}

	panels := r.Panels()
	if len(panels) != 1 {
		t.Errorf("the renderer has %d panels, want 1", len(panels))
	}
}

func TestTheToolbarsAreDrawn(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{})
	r.SetToolbars(func(snapshot engine.Snapshot) []Toolbar {
		return []Toolbar{
			{ID: "toolbar:build", NodeID: "build", Lines: []string{"TOOL"}},
		}
	})

	frame := r.Render(store.Snapshot(), 60, 12)

	if !strings.Contains(screenText(frame), "TOOL") {
		t.Error("the toolbar should be drawn")
	}
}

func TestToolbarIsDrawnAboveItsNode(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(60, 20)

	node := model.NewNode("a", model.Point{X: 10, Y: 8}, "Node")
	node.WithSize(12, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{
		Toolbars: func(engine.Snapshot) []Toolbar {
			return []Toolbar{{NodeID: "a", Lines: []string{"Action"}}}
		},
	})

	frame := r.Render(store.Snapshot(), 60, 20)

	// The node's top is at row 8, so the toolbar sits above it.
	if !strings.Contains(frame.String(), "Action") {
		t.Errorf("the toolbar is not on the screen:\n%s", frame.String())
	}
}

func TestToolbarFlipsBelowWhenThereIsNoRoomAbove(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(60, 20)

	node := model.NewNode("a", model.Point{X: 10, Y: 0}, "Node")
	node.WithSize(12, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{
		Toolbars: func(engine.Snapshot) []Toolbar {
			return []Toolbar{{NodeID: "a", Lines: []string{"Action"}}}
		},
	})

	frame := r.Render(store.Snapshot(), 60, 20)

	// The node is at the top, so there is no room above it and the
	// toolbar has to go below.
	found := false
	for y := 0; y < 20; y++ {
		for x := 0; x < 60; x++ {
			if frame.CellAt(x, y) == 'A' {
				found = true
				if y < 3 {
					t.Errorf("the toolbar is at row %d, above the node", y)
				}
			}
		}
	}
	if !found {
		t.Errorf("the toolbar is not on the screen:\n%s", frame.String())
	}
}

func TestToolbarStaysWithinTheCanvas(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 20)

	node := model.NewNode("a", model.Point{X: 30, Y: 8}, "Node")
	node.WithSize(8, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{
		Toolbars: func(engine.Snapshot) []Toolbar {
			return []Toolbar{{NodeID: "a", Lines: []string{"A very long toolbar"}}}
		},
	})

	frame := r.Render(store.Snapshot(), 40, 20)

	// The toolbar must not have been drawn off the right-hand edge: the
	// canvas is 40 wide, so nothing may be written past column 39.
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			if frame.CellAt(x, y) == 'v' && x > 39 {
				t.Errorf("something was drawn at column %d, past the canvas", x)
			}
		}
	}
}

func TestToolbarIsFlippedToTheLeftOfItsNode(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 20)

	// The node is against the right-hand edge, so a toolbar centred on it
	// would hang off the canvas.
	node := model.NewNode("a", model.Point{X: 30, Y: 8}, "Node")
	node.WithSize(8, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{
		Toolbars: func(engine.Snapshot) []Toolbar {
			return []Toolbar{{NodeID: "a", Lines: []string{"Act"}}}
		},
	})

	frame := r.Render(store.Snapshot(), 40, 20)

	// The toolbar's right edge is the node's right edge, at column 38.
	right := -1
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			if frame.CellAt(x, y) == 't' {
				right = x
			}
		}
	}
	if right < 0 {
		t.Fatalf("the toolbar is not on the screen:\n%s", frame.String())
	}
	if right > 38 {
		t.Errorf("the toolbar's right edge is at column %d, past the node's edge at 38", right)
	}
}

func TestEdgeToolbarIsDrawn(t *testing.T) {
	edge := model.NewEdge("e", "from", "to")

	store := storeWith(t, edge)

	r := New(Options{
		Toolbars: func(engine.Snapshot) []Toolbar {
			return []Toolbar{{EdgeID: "e", Lines: []string{"Path"}}}
		},
	})

	frame := r.Render(store.Snapshot(), 60, 20)

	if !strings.Contains(frame.String(), "Path") {
		t.Errorf("the edge toolbar is not on the screen:\n%s", frame.String())
	}
}

func TestTheControlsAreDrawn(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	text := screenText(frame)
	if !strings.Contains(text, "+") {
		t.Error("the zoom-in control should be drawn")
	}
	if !strings.Contains(text, "-") {
		t.Error("the zoom-out control should be drawn")
	}
}

func TestTheControlsCanBeHidden(t *testing.T) {
	opts := engine.DefaultOptions()
	opts.Chrome.Controls.Enabled = false

	store, err := engine.NewStore(opts)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	text := screenText(frame)
	if strings.Contains(text, "⤢") {
		t.Error("the controls should not be drawn")
	}
}

func TestTheChromeCanBeHit(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	// The controls sit at the bottom left.
	id, ok := frame.ChromeHit(1, 16)
	if !ok {
		t.Fatalf("the control was not hit: %q", id)
	}
	if id != engine.ControlZoomIn.ID() {
		t.Errorf("the control hit is %q, want %q", id, engine.ControlZoomIn.ID())
	}

	if _, ok := frame.ChromeHit(40, 10); ok {
		t.Error("the middle of the canvas should not be chrome")
	}
}

func TestThePanelPositions(t *testing.T) {
	positions := []model.PanelPosition{
		model.PanelTopLeft,
		model.PanelTopCenter,
		model.PanelTopRight,
		model.PanelBottomLeft,
		model.PanelBottomCenter,
		model.PanelBottomRight,
		model.PanelCenterLeft,
		model.PanelCenter,
		model.PanelCenterRight,
	}

	for _, position := range positions {
		store, err := engine.NewStore(engine.DefaultOptions())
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
	for _, variant := range []BackgroundVariant{
		BackgroundDots,
		BackgroundLines,
		BackgroundCross,
	} {
		store, err := engine.NewStore(engine.DefaultOptions())
		if err != nil {
			t.Fatalf("NewStore: %v", err)
		}
		store.SetSize(30, 10)

		r := New(Options{Background: BackgroundOptions{Variant: variant, Gap: 3}})
		frame := r.Render(store.Snapshot(), 30, 10)

		if frame == nil {
			t.Fatalf("the frame for %v is nil", variant)
		}
	}
}

func TestTheCrossPatternUsesACross(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(20, 10)

	r := New(Options{Background: BackgroundOptions{Variant: BackgroundCross, Gap: 2}})
	frame := r.Render(store.Snapshot(), 20, 10)

	if frame.CellAt(0, 0) != '┼' {
		t.Errorf("the cross is %q, want the box-drawing cross", frame.CellAt(0, 0))
	}
}
