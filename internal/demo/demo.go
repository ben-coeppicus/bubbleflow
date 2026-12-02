// Package demo builds the graph used by the demo editor.
//
// It lives in the library's internal packages so that the CLI and the
// examples show the *same* graph: what the demo shows is what the workflow
// example shows, and neither can drift from the other.
//
// The graph is a small CI/CD pipeline — a diamond, because a diamond exercises
// the parts of the engine that a straight line does not: fan-out, fan-in,
// several edges sharing a node, and a node with more than one outgoing edge.
//
// The recordings are made from the showcase, whose scenes are graphs of their
// own: one scene per feature, so that a recording shows one thing.
package demo

import (
	"fmt"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/panels"
	"github.com/ben-coeppicus/bubbleflow/render"
)

// Graph returns the demo pipeline.
//
// The layout is in flow-space cells:
//
//	checkout ─┬─▶ build ─┐
//	          ├─▶ test  ─┼─▶ deploy
//	          └─▶ lint  ─┘
func Graph() ([]model.Node, []model.Edge, error) {
	nodes := []model.Node{
		model.NewNode("checkout", model.Point{X: 0, Y: 6}, "Checkout"),
		model.NewNode("build", model.Point{X: 26, Y: 0}, "Build"),
		model.NewNode("test", model.Point{X: 26, Y: 6}, "Test"),
		model.NewNode("lint", model.Point{X: 26, Y: 12}, "Lint"),
		model.NewNode("deploy", model.Point{X: 52, Y: 6}, "Deploy"),
	}

	nodes[0].WithType("input").WithSize(20, 3)
	for _, n := range nodes[1:4] {
		n.WithType("service").WithSize(20, 3)
	}
	nodes[4].WithType("output").WithSize(20, 3)

	edges := []model.Edge{
		model.NewEdge("checkout-build", "checkout", "build"),
		model.NewEdge("checkout-test", "checkout", "test"),
		model.NewEdge("checkout-lint", "checkout", "lint"),
		model.NewEdge("build-deploy", "build", "deploy"),
		model.NewEdge("test-deploy", "test", "deploy"),
		model.NewEdge("lint-deploy", "lint", "deploy"),
	}
	for i := range edges {
		edges[i].WithMarkerEnd(model.Marker{Type: model.MarkerArrowClosed})
	}

	return nodes, edges, nil
}

// NewStore returns a store filled with the demo pipeline.
//
// The options are the library's defaults. The demo supplies its own chrome —
// see [Panels] — so the standard panels stay off.
//
// The graph is framed to fit the canvas when the flow is initialised, so that
// the demo opens with the whole pipeline in view rather than in the corner of
// the canvas, where the controls would cover it.
//
// The controls sit in the top-left corner rather than the bottom one: the
// help bar lists every binding, which is wider than most terminals, and a
// full-width bar at the bottom would cover the controls.
func NewStore() (*engine.Store, error) {
	opts := engine.DefaultOptions()
	opts.Chrome.Controls.Position = model.PanelTopLeft

	store, err := engine.NewStore(opts)
	if err != nil {
		return nil, fmt.Errorf("new store: %w", err)
	}

	nodes, edges, err := Graph()
	if err != nil {
		return nil, err
	}

	if err := store.SetNodes(nodes); err != nil {
		return nil, fmt.Errorf("set nodes: %w", err)
	}
	if err := store.SetEdges(edges); err != nil {
		return nil, fmt.Errorf("set edges: %w", err)
	}

	// The canvas has no size until the terminal reports one, so the graph can
	// only be framed once the flow has been drawn for the first time.
	//
	// The fit is instant. An animated fit is driven by the adapter's tick,
	// and the adapter only schedules that tick for a message — the
	// initialisation is not one, so the animation would sit on its first
	// frame until the user touched something.
	store.OnInit(func() {
		// The fit fails only when the canvas has no size, and it has one by
		// the time the flow is initialised.
		//
		// The padding leaves room for the demo's own chrome: the help bar
		// sits along the bottom of the canvas, and a graph that filled it
		// would have its bottom row under the bar.
		_ = store.FitView(engine.FitViewOptions{
			Padding: model.Padding{Fraction: fitPadding},
		})
	})

	return store, nil
}

// fitPadding is the margin the demo's fit leaves around the graph, as a
// fraction of the graph's own size.
//
// It is room for the demo's chrome: the help bar sits along the bottom of the
// canvas, and a graph that filled the canvas would have its bottom row under
// the bar.
const fitPadding = 0.1

// Panels returns the demo's chrome panels.
//
// The demo shows the help bar, so that the key bindings are on screen
// without the user having to leave the editor.
//
// It does not show the inspector or the palette. The inspector is a *node*
// inspector: it has nothing to say about an edge, and the demo's edges are
// just as clickable as its nodes. The palette lists node types that the demo
// does not let you add. The `examples/inspector` example shows both.
func Panels(store *engine.Store) []render.PanelContent {
	return []render.PanelContent{
		panels.NewHelpBar(panels.HelpOptions{
			KeyMap: store.Options().Interaction.KeyMap,
		}),
	}
}
