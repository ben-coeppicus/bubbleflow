// Command workflow is the full editor demo: a CI/CD pipeline you can drag,
// connect, select and delete.
//
// It is the example most of the recordings are made from, and the one to
// look at when you want to see how a host wires itself to the engine.
//
// Run it with:
//
//	go run ./examples/workflow
package main

import (
	"fmt"
	"log"

	tea "charm.land/bubbletea/v2"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/render"
	flowtea "github.com/ben-coeppicus/bubbleflow/tea"
)

func main() {
	store, err := engine.NewStore(options())
	if err != nil {
		log.Fatal(err)
	}

	if err := seed(store); err != nil {
		log.Fatal(err)
	}

	m, err := flowtea.New(flowtea.Options{
		Store: store,
		Renderer: render.New(render.Options{
			Theme: render.DefaultDarkTheme(),
			// A dotted background makes the canvas read as a canvas.
			Background: render.BackgroundOptions{
				Variant: render.BackgroundDots,
				Gap:     4,
			},
		}),
	})
	if err != nil {
		log.Fatal(err)
	}

	if _, err := tea.NewProgram(m).Run(); err != nil {
		log.Fatal(err)
	}
}

// options builds the engine's configuration.
//
// Everything here is a documented default; it is spelled out so that the
// example doubles as a reference for the options a host is likely to change.
func options() engine.Options {
	opts := engine.DefaultOptions()

	// The standard panels: a help bar, an inspector for the focused node and
	// a palette of the registered node types.
	opts.Chrome.Panels.EnableHelp = true
	opts.Chrome.Panels.EnableInspector = true
	opts.Chrome.Panels.EnablePalette = true

	// Snap dragged nodes to a 2-cell grid.
	snap := model.Point{X: 2, Y: 2}
	opts.Viewport.SnapGrid = &snap

	opts.Events = model.EventHandlers{
		// A connection is only valid between two different nodes.
		IsValidConnection: func(conn model.Connection) bool {
			return conn.Source != conn.Target
		},

		// Refuse to delete the entry point: it would orphan the graph.
		OnBeforeDelete: func(nodes []model.Node, edges []model.Edge) (bool, []model.Node, []model.Edge) {
			for _, n := range nodes {
				if n.ID == "checkout" {
					fmt.Println("the entry point cannot be deleted")
					return false, nil, nil
				}
			}
			return true, nodes, edges
		},

		OnSelectionChange: func(nodes []model.Node, edges []model.Edge) {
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
func seed(store *engine.Store) error {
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

	if err := store.SetNodes(nodes); err != nil {
		return fmt.Errorf("set nodes: %w", err)
	}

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

	if err := store.SetEdges(edges); err != nil {
		return fmt.Errorf("set edges: %w", err)
	}

	return nil
}
