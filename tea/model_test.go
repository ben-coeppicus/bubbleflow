package tea

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/render"
)

// model_test.go — the adapter: the messages, the frame and the panels.

// newModelWithEdge returns a model over a graph of two nodes and one edge.
func newModelWithEdge(t *testing.T, animated bool) *Model {
	t.Helper()

	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	from := model.NewNode("from", model.Point{X: 2, Y: 4}, "From")
	from.WithSize(10, 3)
	to := model.NewNode("to", model.Point{X: 40, Y: 4}, "To")
	to.WithSize(10, 3)

	if err := store.SetNodes([]model.Node{from, to}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	edge := model.NewEdge("e", "from", "to")
	edge.Animated = animated
	if err := store.SetEdges([]model.Edge{edge}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	flow, err := New(Options{
		Store:    store,
		Renderer: render.New(render.Options{}),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return flow
}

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

func TestAnimatedEdgeSchedulesATick(t *testing.T) {
	m := newModelWithEdge(t, true)

	_, cmd := m.Update(nil)
	if cmd == nil {
		t.Error("an animated edge did not schedule a tick")
	}
}

func TestStaticGraphSchedulesNoTick(t *testing.T) {
	m := newModelWithEdge(t, false)

	_, cmd := m.Update(nil)
	if cmd != nil {
		t.Error("a graph with no animated edge scheduled a tick")
	}
}

func TestHandleSchedulesATick(t *testing.T) {
	m := newModelWithEdge(t, true)

	// A host that drives the flow through Handle rather than Update has
	// to get the animation too.
	_, cmd := m.Handle(nil)
	if cmd == nil {
		t.Error("Handle did not schedule a tick")
	}
}

// TestInitSchedulesNothing checks that the adapter has nothing to do before
// the first message: the flow draws itself, and nothing else is needed.
func TestInitSchedulesNothing(t *testing.T) {
	m := testModel(t)

	if cmd := m.Init(); cmd != nil {
		t.Error("Init scheduled a command")
	}
}

func TestTheFrameCounterAdvances(t *testing.T) {
	m := newModelWithEdge(t, true)

	handled, cmd := m.Handle(frameMsg{})
	if !handled {
		t.Error("the frame message was not handled")
	}
	if cmd == nil {
		t.Error("the animation stopped after one frame")
	}
	if m.frame != 1 {
		t.Errorf("the frame counter is %d, not 1", m.frame)
	}
}

func TestTheDashPhaseFollowsTheFrameCounter(t *testing.T) {
	m := newModelWithEdge(t, true)

	first := m.renderer.RenderFrame(m.store.Snapshot(), 60, 20, m.frame).String()

	m.Handle(frameMsg{})

	second := m.renderer.RenderFrame(m.store.Snapshot(), 60, 20, m.frame).String()

	if first == second {
		t.Error("the dash pattern did not move")
	}
}

// TestTheAdapterDrivesTheViewportAnimation checks that the adapter advances
// the engine's viewport animation (REQ-VIEW-060).
func TestTheAdapterDrivesTheViewportAnimation(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(120, 40)

	node := model.NewNode("a", model.Point{X: 0, Y: 0}, "A")
	node.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	flow, err := New(Options{
		Store:    store,
		Renderer: render.New(render.Options{}),
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := store.FitView(engine.FitViewOptions{Duration: 200}); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.Animation(); !ok {
		t.Fatal("the fit did not start an animation")
	}

	// The adapter advances the animation when the tick arrives.
	if handled, _ := flow.Handle(viewportAnimationMsg{}); !handled {
		t.Error("the adapter did not handle the animation tick")
	}

	animation, ok := store.Animation()
	if !ok {
		t.Fatal("the animation finished after a single tick")
	}
	if animation.Elapsed != viewportAnimationInterval {
		t.Errorf("the animation advanced by %v, want %v", animation.Elapsed, viewportAnimationInterval)
	}
}

// TestTheAdapterSchedulesTheAnimationTick checks that the adapter asks for
// another tick while the animation runs.
func TestTheAdapterSchedulesTheAnimationTick(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(120, 40)

	node := model.NewNode("a", model.Point{X: 0, Y: 0}, "A")
	node.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	flow, err := New(Options{
		Store:    store,
		Renderer: render.New(render.Options{}),
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := store.FitView(engine.FitViewOptions{Duration: 200}); err != nil {
		t.Fatal(err)
	}

	_, cmd := flow.Handle(nil)
	if cmd == nil {
		t.Error("the adapter did not schedule an animation tick")
	}

	// The animation interval is short enough to look smooth.
	if viewportAnimationInterval > 50*time.Millisecond {
		t.Errorf("the animation interval is %v, which is too long to look smooth", viewportAnimationInterval)
	}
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
			render.NewStaticPanel("mine", model.PanelBottomCenter, []string{"mine"}),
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

// TestTheQuitKeyEndsTheProgram checks that the quit key asks Bubble Tea to
// end the program.
//
// The messages are the ones a terminal sends: "q" is a printable character,
// and "ctrl+c" is the control code with the control modifier.
func TestTheQuitKeyEndsTheProgram(t *testing.T) {
	keys := []tea.KeyPressMsg{
		{Code: 'q', Text: "q"},
		{Code: 'c', Mod: tea.ModCtrl},
	}

	for _, key := range keys {
		flow := testModel(t)

		_, cmd := flow.Update(key)
		if cmd == nil {
			t.Errorf("the program does not end on %q", key.String())
		}
	}
}

// TestTheQuitKeyIsIgnoredWhileTheFlowIsSuspended checks that a suspended
// flow does not end the program: the host owns the keys while it is.
func TestTheQuitKeyIsIgnoredWhileTheFlowIsSuspended(t *testing.T) {
	flow := testModel(t)
	flow.Suspend()

	_, cmd := flow.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd != nil {
		t.Error("a suspended flow ends the program")
	}
}
