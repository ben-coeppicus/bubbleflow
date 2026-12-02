package core_test

import (
	"fmt"

	"github.com/ben-coeppicus/bubbleflow/core"
)

// This example builds a graph, moves a node, and reads the result back.
func Example() {
	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		panic(err)
	}

	build := core.NewNode("build", core.Point{X: 4, Y: 4}, "Build")
	build.WithSize(20, 3)

	deploy := core.NewNode("deploy", core.Point{X: 40, Y: 8}, "Deploy")
	deploy.WithSize(20, 3)

	if err := store.SetNodes([]core.Node{build, deploy}); err != nil {
		panic(err)
	}
	if err := store.SetEdges([]core.Edge{core.NewEdge("build-deploy", "build", "deploy")}); err != nil {
		panic(err)
	}

	// The store is the source of truth.
	node, _ := store.Node("build")
	fmt.Printf("%s is at %v\n", node.Label, node.Position)
	fmt.Printf("the graph has %d nodes and %d edges\n",
		len(store.Nodes()), len(store.Edges()))

	// Output:
	// Build is at {4 4}
	// the graph has 2 nodes and 1 edges
}

// This example observes the change stream, which is how a host knows what
// the graph did.
func ExampleStore_OnChange() {
	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		panic(err)
	}

	store.OnChange(func(changes core.ChangeSet) {
		for _, change := range changes.NodeChanges {
			fmt.Printf("%s %s\n", change.Kind, change.ID)
		}
	})

	_ = store.AddNode(core.NewNode("a", core.Point{}, "A"))

	// Output:
	// add a
}

// This example nests one node inside another.
func ExampleStore_SetNodes() {
	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		panic(err)
	}

	group := core.NewNode("group", core.Point{X: 4, Y: 4}, "Group")
	group.Type = core.GroupType
	group.WithSize(30, 12)

	child := core.NewNode("child", core.Point{X: 2, Y: 2}, "Child")
	child.WithSize(16, 3)
	child.ParentID = "group"

	if err := store.SetNodes([]core.Node{group, child}); err != nil {
		panic(err)
	}

	// The child's position is measured from its parent's origin.
	fmt.Printf("the child is at %v in flow space\n", store.AbsolutePosition("child"))

	// Output:
	// the child is at {6 6} in flow space
}

// This example draws the graph as text, which is the accessibility tree's
// equivalent.
func ExampleWriteText() {
	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		panic(err)
	}

	build := core.NewNode("build", core.Point{X: 0, Y: 0}, "Build")
	deploy := core.NewNode("deploy", core.Point{X: 20, Y: 6}, "Deploy")

	if err := store.SetNodes([]core.Node{build, deploy}); err != nil {
		panic(err)
	}
	if err := store.SetEdges([]core.Edge{core.NewEdge("e", "build", "deploy")}); err != nil {
		panic(err)
	}

	_ = core.WriteText(discard{}, store.Snapshot())

	// Output:
}

// discard is a writer that throws everything away.
type discard struct{}

func (discard) Write(p []byte) (int, error) { return len(p), nil }
