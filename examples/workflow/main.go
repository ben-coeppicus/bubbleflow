//go:build bubbleflow_pending

// Command workflow is the full editor demo: a CI/CD pipeline you can drag,
// connect, select and delete.
//
// It is the example most of the recordings are made from, and the one to
// look at when you want to see how a host wires itself to the engine.
//
// Run it with:
//
//	go run ./examples/workflow
//
// The build tag is temporary. It is removed once the `render` and `tea`
// packages land — see examples/README.md.
package main

import (
	"fmt"
	"log"

	tea "charm.land/bubbletea/v2"

	"github.com/bencoeppicus/bubbleflow/core"
	"github.com/bencoeppicus/bubbleflow/render"
	flowtea "github.com/bencoeppicus/bubbleflow/tea"
)

func main() {
	store, err := core.NewStore(options())
	if err != nil {
		log.Fatal(err)
	}

	if err := seed(store); err != nil {
		log.Fatal(err)
	}

	m := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: render.New(render.Options{Theme: render.DefaultDarkTheme()}),
	})

	if _, err := tea.NewProgram(m).Run(); err != nil {
		log.Fatal(err)
	}
}

// options builds the engine's configuration.
//
// Everything here is a documented default; it is spelled out so that the
// example doubles as a reference for the options a host is likely to change.
func options() core.Options {
	opts := core.DefaultOptions()

	// A dotted background makes the canvas read as a canvas.
	opts.Chrome.Background.Variant = core.BackgroundDots
	opts.Chrome.Background.Gap = 4

	// The standard panels: a help bar, an inspector for the focused node and
	// a palette of the registered node types.
	opts.Chrome.Panels.EnableHelp = true
	opts.Chrome.Panels.EnableInspector = true
	opts.Chrome.Panels.EnablePalette = true

	// Snap dragged nodes to a 2-cell grid.
	snap := core.Point{X: 2, Y: 2}
	opts.Viewport.SnapGrid = &snap

	opts.Events = core.EventHandlers{
		// A connection is only valid between two different nodes.
		IsValidConnection: func(conn core.Connection) bool {
			return conn.Source != conn.Target
		},

		// Refuse to delete the entry point: it would orphan the graph.
		OnBeforeDelete: func(nodes []core.Node, edges []core.Edge) (bool, []core.Node, []core.Edge) {
			for _, n := range nodes {
				if n.ID == "checkout" {
					fmt.Println("the entry point cannot be deleted")
					return false, nil, nil
				}
			}
			return true, nodes, edges
		},

		OnSelectionChange: func(nodes []core.Node, edges []core.Edge) {
			if len(nodes) == 0 && len(edges) == 0 {
				return
			}
			for _, n := range nodes {
				fmt.Printf("selected %s\n", n.Label)
			}
		},

		OnError: func(id, message string) {
			fmt.Printf("error on %s: %s\n", id, message)
		},
	}

	return opts
}

// seed fills the store with a small CI/CD pipeline.
func seed(store *core.Store) error {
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

	if err := store.SetNodes(nodes); err != nil {
		return fmt.Errorf("set nodes: %w", err)
	}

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

	if err := store.SetEdges(edges); err != nil {
		return fmt.Errorf("set edges: %w", err)
	}

	return nil
}
