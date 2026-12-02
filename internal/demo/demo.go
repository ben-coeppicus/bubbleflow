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
// The options are the library's defaults, plus a dotted background — the
// background is off by default (Q-57) but the demo looks better with it.
func NewStore() (*engine.Store, error) {
	opts := engine.DefaultOptions()
	opts.Chrome.Panels.EnableHelp = true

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

	return store, nil
}
