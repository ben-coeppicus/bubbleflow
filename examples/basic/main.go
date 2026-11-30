//go:build bubbleflow_pending

// Command basic is the smallest useful bubbleflow program.
//
// It is the "30 lines to a first interactive graph" of the project's goals: a
// store with two nodes and one edge, handed to the Bubble Tea adapter.
//
// Run it with:
//
//	go run ./examples/basic
//
// The build tag is temporary. It is removed once the `render` and `tea`
// packages land — see examples/README.md.
package main

import (
	"log"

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

	if err := store.SetNodes([]core.Node{
		core.NewNode("hello", core.Point{X: 4, Y: 4}, "Hello"),
		core.NewNode("world", core.Point{X: 30, Y: 8}, "World"),
	}); err != nil {
		log.Fatal(err)
	}

	if err := store.SetEdges([]core.Edge{
		core.NewEdge("hello-world", "hello", "world"),
	}); err != nil {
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
