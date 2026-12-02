package tea

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/render"
)

// testModel returns a model with a small graph.
func testModel(t *testing.T) *Model {
	t.Helper()

	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(120, 40)

	node := model.NewNode("a", model.Point{X: 10, Y: 5}, "A")
	node.WithSize(20, 5)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	flow, err := New(Options{
		Store:    store,
		Renderer: render.New(render.Options{Theme: render.DefaultDarkTheme()}),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return flow
}

func TestNewRejectsAMissingStore(t *testing.T) {
	if _, err := New(Options{}); err == nil {
		t.Fatal("a model without a store should be an error")
	}
}

func TestMustNewPanicsWithoutAStore(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("MustNew should panic without a store")
		}
	}()

	MustNew(Options{})
}

func TestASmallTerminalShowsAResizeHint(t *testing.T) {
	flow := testModel(t)

	flow.Update(tea.WindowSizeMsg{Width: 20, Height: 5})
	view := flow.View()

	if !strings.Contains(view.Content, "too small") {
		t.Errorf("the view is %q, want a resize hint", view.Content)
	}
}

func TestASuspendedFlowIgnoresTheKeys(t *testing.T) {
	flow := testModel(t)

	flow.Suspend()
	if flow.Enabled() {
		t.Error("the flow should be suspended")
	}

	handled, _ := flow.Handle(tea.KeyPressMsg{Code: 'a', Text: "a"})
	if handled {
		t.Error("a suspended flow should not consume keys")
	}

	flow.Resume()
	if !flow.Enabled() {
		t.Error("the flow should be enabled again")
	}
}

func TestTheStandardPanelsAreReplacedByPosition(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(120, 40)

	renderer := render.New(render.Options{})
	if _, err := New(Options{
		Store:    store,
		Renderer: renderer,
		Panels: []render.PanelContent{
			render.NewStaticPanel("mine", engine.PanelBottomCenter, []string{"mine"}),
		},
	}); err != nil {
		t.Fatalf("New: %v", err)
	}

	panels := renderer.Panels()
	found := 0
	for _, panel := range panels {
		if panel.ID() == "mine" {
			found++
		}
		if panel.ID() == "help" {
			t.Error("the standard help bar should have been replaced")
		}
	}
	if found != 1 {
		t.Errorf("the host's panel appears %d times, want 1", found)
	}
}

func TestTheFrameIsReusedWhenNothingChanged(t *testing.T) {
	flow := testModel(t)

	flow.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	first := flow.frame_()
	second := flow.frame_()

	if first != second {
		t.Error("the frame should be reused when nothing has changed")
	}
}
