package tea

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/ben-coeppicus/bubbleflow/core"
	"github.com/ben-coeppicus/bubbleflow/render"
)

// testModel returns a model with a small graph.
func testModel(t *testing.T) *Model {
	t.Helper()

	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(120, 40)

	node := core.NewNode("a", core.Point{X: 10, Y: 5}, "A")
	node.WithSize(20, 5)
	if err := store.SetNodes([]core.Node{node}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	model, err := New(Options{
		Store:    store,
		Renderer: render.New(render.Options{Theme: render.DefaultDarkTheme()}),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return model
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
	model := testModel(t)

	model.Update(tea.WindowSizeMsg{Width: 20, Height: 5})
	view := model.View()

	if !strings.Contains(view.Content, "too small") {
		t.Errorf("the view is %q, want a resize hint", view.Content)
	}
}

func TestASuspendedFlowIgnoresTheKeys(t *testing.T) {
	model := testModel(t)

	model.Suspend()
	if model.Enabled() {
		t.Error("the flow should be suspended")
	}

	handled, _ := model.Handle(tea.KeyPressMsg{Code: 'a', Text: "a"})
	if handled {
		t.Error("a suspended flow should not consume keys")
	}

	model.Resume()
	if !model.Enabled() {
		t.Error("the flow should be enabled again")
	}
}

func TestTheStandardPanelsAreReplacedByPosition(t *testing.T) {
	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(120, 40)

	renderer := render.New(render.Options{})
	if _, err := New(Options{
		Store:    store,
		Renderer: renderer,
		Panels: []render.PanelContent{
			render.NewStaticPanel("mine", core.PanelBottomCenter, []string{"mine"}),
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
	model := testModel(t)

	model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})

	first := model.frame_()
	second := model.frame_()

	if first != second {
		t.Error("the frame should be reused when nothing has changed")
	}
}
