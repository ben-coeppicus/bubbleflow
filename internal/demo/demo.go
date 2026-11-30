// Package demo builds the graph used by the demo editor and the recordings.
//
// It lives in the library's internal packages so that the CLI, the examples
// and the tapes all show the *same* graph: a recording of the demo is a
// recording of the product, not of a one-off script.
//
// The graph is a small CI/CD pipeline — a diamond, because a diamond exercises
// the parts of the engine that a straight line does not: fan-out, fan-in,
// several edges sharing a node, and a node with more than one outgoing edge.
package demo

import (
	"fmt"

	"github.com/ben-coeppicus/bubbleflow/core"
)

// Graph returns the demo pipeline.
//
// The layout is in flow-space cells:
//
//	checkout ─┬─▶ build ─┐
//	          ├─▶ test  ─┼─▶ deploy
//	          └─▶ lint  ─┘
func Graph() ([]core.Node, []core.Edge, error) {
	nodes := []core.Node{
		core.NewNode("checkout", core.Point{X: 0, Y: 6}, "Checkout"),
		core.NewNode("build", core.Point{X: 26, Y: 0}, "Build"),
		core.NewNode("test", core.Point{X: 26, Y: 6}, "Test"),
		core.NewNode("lint", core.Point{X: 26, Y: 12}, "Lint"),
		core.NewNode("deploy", core.Point{X: 52, Y: 6}, "Deploy"),
	}

	nodes[0].WithType("input").WithSize(20, 3)
	for _, n := range nodes[1:4] {
		n.WithType("service").WithSize(20, 3)
	}
	nodes[4].WithType("output").WithSize(20, 3)

	edges := []core.Edge{
		core.NewEdge("checkout-build", "checkout", "build"),
		core.NewEdge("checkout-test", "checkout", "test"),
		core.NewEdge("checkout-lint", "checkout", "lint"),
		core.NewEdge("build-deploy", "build", "deploy"),
		core.NewEdge("test-deploy", "test", "deploy"),
		core.NewEdge("lint-deploy", "lint", "deploy"),
	}
	for i := range edges {
		edges[i].WithMarkerEnd(core.Marker{Type: core.MarkerArrowClosed})
	}

	return nodes, edges, nil
}

// NewStore returns a store filled with the demo pipeline.
//
// The options are the library's defaults, plus a dotted background — the
// background is off by default (Q-57) but the demo looks better with it.
func NewStore() (*core.Store, error) {
	opts := core.DefaultOptions()
	opts.Chrome.Background.Variant = core.BackgroundDots
	opts.Chrome.Background.Gap = 4
	opts.Chrome.Panels.EnableHelp = true

	store, err := core.NewStore(opts)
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

	return store, nil
}
