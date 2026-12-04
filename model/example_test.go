package model_test

import (
	"fmt"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// example_test.go — the examples.
//
// Every package has one: the package comment is the documentation, and an
// example is the part of it that is checked (REQ-QUAL-052).

// This example builds a graph out of values, and asks the model about it.
//
// The model holds no state: a node is a value, an edge is a value, and the
// geometry is a function of them. A host that only wants to describe a graph
// never has to import the state machine that mutates it.
func Example() {
	build := model.NewNode("build", model.Point{X: 4, Y: 4}, "Build")
	build.WithSize(20, 3)

	deploy := model.NewNode("deploy", model.Point{X: 40, Y: 8}, "Deploy")
	deploy.WithSize(20, 3)

	edge := model.NewEdge("build-deploy", "build", "deploy")

	fmt.Printf("%s -> %s\n", edge.Source, edge.Target)
	fmt.Printf("the build node is %v cells wide\n", build.Width)

	// The viewport is the camera: it maps flow space onto screen space.
	viewport := model.Viewport{X: 10, Y: 20, Zoom: 1}
	fmt.Printf("the build node is at %v on the screen\n", viewport.Project(build.Position))

	// Output:
	// build -> deploy
	// the build node is 20 cells wide
	// the build node is at {14 24} on the screen
}

// This example walks a group and its children.
//
// A child's position is relative to its parent, so the model composes the
// absolute position of every node from the parent chain (REQ-SUB-001).
func ExampleResolve() {
	group := model.NewNode("group", model.Point{X: 10, Y: 10}, "Group")
	group.WithSize(40, 10)

	child := model.NewNode("child", model.Point{X: 5, Y: 2}, "Child")
	child.WithParent("group")

	nodes := map[string]*model.Node{
		"group": &group,
		"child": &child,
	}

	model.Resolve(nodes)

	fmt.Printf("the child is at %v in flow space\n", child.AbsolutePosition())

	// Output:
	// the child is at {15 12} in flow space
}
