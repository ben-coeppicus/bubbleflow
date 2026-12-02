package tea

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/render"
)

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
