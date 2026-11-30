//go:build bubbleflow_pending

// Command custom-nodes registers its own node renderers.
//
// The renderer keeps a registry of node types. A type that is not registered
// falls back to the built-in default renderer; registering one replaces it.
// The palette panel reads the same registry, so a custom type shows up there
// for free (REQ-CHROME-025).
//
// Run it with:
//
//	go run ./examples/custom-nodes
//
// The build tag is temporary. It is removed once the `render` and `tea`
// packages land — see examples/README.md.
package main

import (
	"fmt"
	"log"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/bencoeppicus/bubbleflow/core"
	"github.com/bencoeppicus/bubbleflow/render"
	flowtea "github.com/bencoeppicus/bubbleflow/tea"
)

func main() {
	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		log.Fatal(err)
	}

	if err := seed(store); err != nil {
		log.Fatal(err)
	}

	renderer := render.New(render.Options{Theme: render.DefaultDarkTheme()})
	register(renderer)

	m := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: renderer,
	})

	if _, err := tea.NewProgram(m).Run(); err != nil {
		log.Fatal(err)
	}
}

// register adds the node types this example demonstrates.
func register(r *render.Renderer) {
	// A "database" node: a rounded frame with a title bar.
	r.RegisterNodeType("database", func(ctx render.NodeRenderContext) render.NodeRenderResult {
		title := strings.ToUpper(ctx.Node.Label)

		return render.NodeRenderResult{
			Frame: true,
			Lines: []string{
				title,
				strings.Repeat("─", max(0, len(title))),
				"rows: " + fmt.Sprint(ctx.Node.Data),
			},
		}
	})

	// A "note" node: no frame at all, just the text. This is what a
	// free-floating annotation looks like.
	r.RegisterNodeType("note", func(ctx render.NodeRenderContext) render.NodeRenderResult {
		return render.NodeRenderResult{
			Frame: false,
			Lines: []string{ctx.Node.Label},
		}
	})
}

// seed fills the store with the nodes the custom renderers are for.
func seed(store *core.Store) error {
	db := core.NewNode("db", core.Point{X: 4, Y: 4}, "postgres")
	db.WithType("database").WithSize(24, 5).WithData("1.2M")

	api := core.NewNode("api", core.Point{X: 36, Y: 4}, "api")
	api.WithType("service").WithSize(20, 3)

	note := core.NewNode("note", core.Point{X: 36, Y: 12}, "← the only write path")
	note.WithType("note").WithSize(26, 1)

	if err := store.SetNodes([]core.Node{db, api, note}); err != nil {
		return fmt.Errorf("set nodes: %w", err)
	}

	if err := store.SetEdges([]core.Edge{
		core.NewEdge("db-api", "db", "api"),
	}); err != nil {
		return fmt.Errorf("set edges: %w", err)
	}

	return nil
}
