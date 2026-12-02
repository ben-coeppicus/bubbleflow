package tea_test

import (
	"fmt"

	"github.com/ben-coeppicus/bubbleflow/core"
	"github.com/ben-coeppicus/bubbleflow/render"
	flowtea "github.com/ben-coeppicus/bubbleflow/tea"
)

// This example builds the model an interactive editor needs.
//
// The program is not run here: it would take over the terminal. Run it with
// `go run ./examples/basic` instead.
func Example() {
	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		panic(err)
	}

	build := core.NewNode("build", core.Point{X: 4, Y: 4}, "Hello")
	build.WithSize(20, 3)
	world := core.NewNode("world", core.Point{X: 40, Y: 8}, "World")
	world.WithSize(20, 3)

	if err := store.SetNodes([]core.Node{build, world}); err != nil {
		panic(err)
	}
	if err := store.SetEdges([]core.Edge{core.NewEdge("e", "build", "world")}); err != nil {
		panic(err)
	}

	model, err := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: render.New(render.Options{Theme: render.DefaultDarkTheme()}),
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("the model holds %d nodes\n", len(model.Store().Nodes()))

	// Output:
	// the model holds 2 nodes
}
