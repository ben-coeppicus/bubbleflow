package tea

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/render"
)

// chrome_test.go — the chrome: the clicks that land on a panel, a toolbar or a
// control.
//
// The chrome is resolved before the event reaches the engine, so a click on a
// panel is not the graph's business and a click on a control performs the
// control's action (REQ-CHROME-011).

// chromeModel returns a model with a graph, a panel and a toolbar.
func chromeModel(t *testing.T) *Model {
	t.Helper()
	return chromeModelWith(t, nil)
}

// chromeModelWith returns a model with a graph, a panel and a toolbar, and
// the store's events configured by the caller.
func chromeModelWith(t *testing.T, events *model.EventHandlers) *Model {
	t.Helper()

	opts := engine.DefaultOptions()
	if events != nil {
		opts.Events = *events
	}

	store, err := engine.NewStore(opts)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	node := model.NewNode("a", model.Point{X: 10, Y: 5}, "A")
	node.WithSize(20, 5)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	renderer := render.New(render.Options{Theme: render.DefaultDarkTheme()})
	renderer.SetToolbars(func(engine.Snapshot) []render.Toolbar {
		return []render.Toolbar{{ID: "toolbar:button", NodeID: "a", Lines: []string{"a button"}}}
	})

	flow, err := New(Options{
		Store:    store,
		Renderer: renderer,
		Panels:   []render.PanelContent{render.NewStaticPanel("top", model.PanelTopLeft, []string{"a panel"})},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	// The frame is what a pointer event is resolved against, so the model
	// has to have drawn one.
	flow.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	flow.View()

	return flow
}

// chromeAt finds the screen position of a piece of chrome.
func chromeAt(t *testing.T, m *Model, id string) (int, int) {
	t.Helper()

	for y := 0; y < 20; y++ {
		for x := 0; x < 60; x++ {
			if got, ok := m.lastFrame.ChromeHit(x, y); ok && got == id {
				return x, y
			}
		}
	}

	t.Fatalf("the chrome %q is not on the screen", id)
	return 0, 0
}

// TestAClickOnAControlPerformsItsAction checks that a click on a control
// button does what the button says.
func TestAClickOnAControlPerformsItsAction(t *testing.T) {
	m := chromeModel(t)

	before := m.Store().GetZoom()

	x, y := chromeAt(t, m, engine.ControlIDPrefix+"zoom-in")
	m.Handle(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})

	if after := m.Store().GetZoom(); after <= before {
		t.Errorf("the zoom is %v, want more than %v: the control did nothing", after, before)
	}
}

// TestAClickOnAPanelIsSwallowed checks that a click on a panel does not reach
// the graph: the selection must survive it.
func TestAClickOnAPanelIsSwallowed(t *testing.T) {
	m := chromeModel(t)

	m.Store().SetSelection([]string{"a"}, nil)

	x, y := chromeAt(t, m, "panel:top")
	m.Handle(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})

	if !m.Store().Selection().HasNode("a") {
		t.Error("the click on the panel cleared the selection")
	}
}

// TestAClickOnAToolbarIsReported checks that a toolbar click reaches the
// host, and that the graph does not see it.
func TestAClickOnAToolbarIsReported(t *testing.T) {
	var got string

	m := chromeModel(t)
	m.opts.OnToolbarClick = func(id string, _ model.PointerEvent) bool {
		got = id
		return true
	}

	m.Store().SetSelection([]string{"a"}, nil)

	x, y := chromeAt(t, m, "toolbar:button")
	m.Handle(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})

	if got != "toolbar:button" {
		t.Errorf("the toolbar click was reported as %q, want %q", got, "toolbar:button")
	}
	if !m.Store().Selection().HasNode("a") {
		t.Error("the click on the toolbar cleared the selection")
	}
}

// TestAClickOnTheChromeIsReported checks that the host is told about a click
// on any piece of chrome.
func TestAClickOnTheChromeIsReported(t *testing.T) {
	var got string

	m := chromeModel(t)
	m.opts.OnChromeClick = func(id string, _ model.PointerEvent) bool {
		got = id
		return true
	}

	x, y := chromeAt(t, m, "panel:top")
	m.Handle(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})

	if got != "panel:top" {
		t.Errorf("the chrome click was reported as %q, want %q", got, "panel:top")
	}
}

// TestTheWheelOverTheChromeIsSwallowed checks that a wheel over a panel does
// not zoom the graph behind it.
func TestTheWheelOverTheChromeIsSwallowed(t *testing.T) {
	m := chromeModel(t)

	before := m.Store().GetZoom()

	x, y := chromeAt(t, m, "panel:top")
	m.Handle(tea.MouseWheelMsg{X: x, Y: y, Button: tea.MouseWheelUp})

	if after := m.Store().GetZoom(); after != before {
		t.Errorf("the zoom is %v, want %v: the wheel reached the graph", after, before)
	}
}

// TestTheDoubleClickNeedsTwoClicks checks that the adapter recognises a
// double click, and that it is the adapter that does it: the engine is told
// the click count, never a timing (REQ-INPUT-122).
func TestTheDoubleClickNeedsTwoClicks(t *testing.T) {
	var got model.PointerEvent
	events := model.EventHandlers{
		OnNodeDoubleClick: func(_ model.Node, ev model.PointerEvent) {
			got = ev
		},
	}
	m := chromeModelWith(t, &events)

	// The first click is only the first half: nothing is reported yet.
	m.Handle(tea.MouseClickMsg{X: 15, Y: 7, Button: tea.MouseLeft})
	if got.Count != 0 {
		t.Errorf("a single click was reported as a double click: count %d", got.Count)
	}

	// The second click completes it, and the adapter forgets the first one,
	// so that a third click starts a new pair.
	m.Handle(tea.MouseClickMsg{X: 15, Y: 7, Button: tea.MouseLeft})
	if got.Count != 2 {
		t.Errorf("the click count = %d, want 2", got.Count)
	}
	if !m.lastClick.IsZero() {
		t.Error("the first click of the pair was not forgotten")
	}
}

// TestTheDoubleClickIsRecognised checks that two clicks in the same place are
// a double click, and that the engine is told so.
func TestTheDoubleClickIsRecognised(t *testing.T) {
	var got model.PointerEvent
	events := model.EventHandlers{
		OnNodeDoubleClick: func(_ model.Node, ev model.PointerEvent) {
			got = ev
		},
	}
	m := chromeModelWith(t, &events)

	m.Handle(tea.MouseClickMsg{X: 15, Y: 7, Button: tea.MouseLeft})
	m.Handle(tea.MouseClickMsg{X: 15, Y: 7, Button: tea.MouseLeft})

	if got.Count != 2 {
		t.Errorf("the click count = %d, want 2", got.Count)
	}
	if !strings.HasPrefix(got.Kind.String(), "double") {
		t.Errorf("the kind = %v, want a double click", got.Kind)
	}
}
