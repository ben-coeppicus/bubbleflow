package render_test

import (
	"fmt"

	"github.com/ben-coeppicus/bubbleflow/core"
	"github.com/ben-coeppicus/bubbleflow/render"
)

// This example renders a graph to a cell buffer and prints it.
func Example() {
	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		panic(err)
	}
	store.SetSize(40, 10)

	build := core.NewNode("build", core.Point{X: 2, Y: 2}, "Build")
	build.WithSize(14, 3)
	deploy := core.NewNode("deploy", core.Point{X: 24, Y: 5}, "Deploy")
	deploy.WithSize(14, 3)

	if err := store.SetNodes([]core.Node{build, deploy}); err != nil {
		panic(err)
	}
	if err := store.SetEdges([]core.Edge{core.NewEdge("e", "build", "deploy")}); err != nil {
		panic(err)
	}

	renderer := render.New(render.Options{Theme: render.DefaultDarkTheme()})
	frame := renderer.Render(store.Snapshot(), 40, 10)

	fmt.Printf("the frame is %d by %d cells\n", frame.Width(), frame.Height())

	// Output:
	// the frame is 40 by 10 cells
}

// This example registers a renderer for a node type of its own.
func ExampleRenderer_RegisterNodeType() {
	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		panic(err)
	}
	store.SetSize(40, 10)

	service := core.NewNode("service", core.Point{X: 2, Y: 2}, "Service")
	service.Type = "service"
	service.WithSize(14, 3)
	if err := store.SetNodes([]core.Node{service}); err != nil {
		panic(err)
	}

	renderer := render.New(render.Options{})
	renderer.RegisterNodeType("service", func(ctx render.NodeRenderContext) render.NodeRenderResult {
		return render.NodeRenderResult{Lines: []string{"custom"}}
	})

	frame := renderer.Render(store.Snapshot(), 40, 10)

	fmt.Println(renderer.NodeTypes())
	fmt.Println(frame.String() != "")

	// Output:
	// [service]
	// true
}
