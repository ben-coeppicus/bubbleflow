package tea_test

import (
	"fmt"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/render"
	flowtea "github.com/ben-coeppicus/bubbleflow/tea"
)

// example_test.go — the examples.

// This example builds the model an interactive editor needs.
//
// The program is not run here: it would take over the terminal. Run it with
// `go run ./examples/basic` instead.
func Example() {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		panic(err)
	}

	build := model.NewNode("build", model.Point{X: 4, Y: 4}, "Hello")
	build.WithSize(20, 3)
	world := model.NewNode("world", model.Point{X: 40, Y: 8}, "World")
	world.WithSize(20, 3)

	if err := store.SetNodes([]model.Node{build, world}); err != nil {
		panic(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "build", "world")}); err != nil {
		panic(err)
	}

	flow, err := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: render.New(render.Options{Theme: render.DefaultDarkTheme()}),
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("the model holds %d nodes\n", len(flow.Store().Nodes()))

	// Output:
	// the model holds 2 nodes
}
