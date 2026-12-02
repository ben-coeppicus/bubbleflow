package demo_test

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/internal/demo"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/render"
)

func TestGraphIsWellFormed(t *testing.T) {
	nodes, edges, err := demo.Graph()
	if err != nil {
		t.Fatalf("Graph: %v", err)
	}

	ids := make(map[string]bool, len(nodes))
	for _, n := range nodes {
		if n.ID == "" {
			t.Error("a node has no id")
		}
		if ids[n.ID] {
			t.Errorf("duplicate node id %q", n.ID)
		}
		ids[n.ID] = true
	}

	edgeIDs := make(map[string]bool, len(edges))
	for _, e := range edges {
		if e.ID == "" {
			t.Error("an edge has no id")
		}
		if edgeIDs[e.ID] {
			t.Errorf("duplicate edge id %q", e.ID)
		}
		edgeIDs[e.ID] = true

		if !ids[e.Source] {
			t.Errorf("edge %q has an unknown source %q", e.ID, e.Source)
		}
		if !ids[e.Target] {
			t.Errorf("edge %q has an unknown target %q", e.ID, e.Target)
		}
	}
}

func TestGraphIsTheSameEveryTime(t *testing.T) {
	first, _, err := demo.Graph()
	if err != nil {
		t.Fatalf("Graph: %v", err)
	}
	second, _, err := demo.Graph()
	if err != nil {
		t.Fatalf("Graph: %v", err)
	}

	if len(first) != len(second) {
		t.Fatalf("got %d nodes, want %d", len(second), len(first))
	}
	for i := range first {
		if first[i].ID != second[i].ID || first[i].Position != second[i].Position {
			t.Errorf("node %d differs between runs: %+v and %+v", i, first[i], second[i])
		}
	}
}

func TestNewStore(t *testing.T) {
	store, err := demo.NewStore()
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	if len(store.Nodes()) == 0 {
		t.Error("the store has no nodes")
	}
	if len(store.Edges()) == 0 {
		t.Error("the store has no edges")
	}
}

// TestTheStoreFramesTheGraphWhenTheFlowStarts checks that the demo opens with
// the whole pipeline in view: the graph is framed to fit the canvas, so that
// it is neither clipped nor hidden under the controls.
func TestTheStoreFramesTheGraphWhenTheFlowStarts(t *testing.T) {
	store, err := demo.NewStore()
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	const width, height = 120, 40
	store.SetSize(width, height)

	store.NotifyInit()

	viewport := store.Viewport()
	bounds := store.NodeBounds()

	corners := []model.Point{
		{X: bounds.X, Y: bounds.Y},
		{X: bounds.X + bounds.Width, Y: bounds.Y + bounds.Height},
	}
	for _, corner := range corners {
		projected := viewport.Project(corner)
		if projected.X < 0 || projected.X > width {
			t.Errorf("the graph is not framed: %v is outside the canvas", projected)
		}
		if projected.Y < 0 || projected.Y > height {
			t.Errorf("the graph is not framed: %v is outside the canvas", projected)
		}
	}
}

// TestThePanelsAreTheHelpBar checks that the demo shows the help bar and
// nothing else.
//
// The inspector and the palette are not shown: the inspector has nothing to
// say about an edge, and the palette lists node types that the demo does not
// let you add. The `examples/inspector` example shows both.
func TestThePanelsAreTheHelpBar(t *testing.T) {
	store, err := demo.NewStore()
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	panels := demo.Panels(store)
	if len(panels) != 1 {
		t.Fatalf("the demo shows %d panels, want 1", len(panels))
	}

	if id := panels[0].ID(); id != "help" {
		t.Errorf("the demo shows the %q panel, want %q", id, "help")
	}
}

// TestThePanelsDoNotCoverTheGraph checks that the demo's panels are placed
// where they cannot cover a node: the graph is framed to fit the canvas, and
// the help bar sits along the bottom of it, so the fit's padding has to keep
// the graph out of the bar.
func TestThePanelsDoNotCoverTheGraph(t *testing.T) {
	for _, focused := range []string{"", "checkout", "build", "deploy"} {
		store, err := demo.NewStore()
		if err != nil {
			t.Fatalf("NewStore: %v", err)
		}

		const width, height = 120, 40
		store.SetSize(width, height)
		store.NotifyInit()

		if focused != "" {
			store.SetFocused(focused)
		}

		renderer := render.New(render.Options{})
		renderer.SetPanels(demo.Panels(store))

		frame := renderer.Render(store.Snapshot(), width, height)
		viewport := store.Viewport()

		for _, node := range store.Nodes() {
			topLeft := viewport.Project(node.Position)
			bottomRight := viewport.Project(model.Point{
				X: node.Position.X + node.Width,
				Y: node.Position.Y + node.Height,
			})

			for y := int(topLeft.Y); y <= int(bottomRight.Y); y++ {
				for x := int(topLeft.X); x <= int(bottomRight.X); x++ {
					if x < 0 || x >= frame.Width() || y < 0 || y >= frame.Height() {
						continue
					}
					if id, ok := frame.ChromeHit(x, y); ok && strings.HasPrefix(id, "panel:") {
						t.Errorf("focusing %q: the panel %q covers the node %q", focused, id, node.ID)
						break
					}
				}
			}
		}
	}
}
