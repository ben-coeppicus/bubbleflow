// Command subflow demonstrates nested graphs.
//
// A node with children is a *subflow*: the children carry the parent's id in
// their `ParentID`, and their positions are relative to the parent's origin
// (REQ-SUB-001). Dragging the parent moves the whole subtree.
//
// Run it with:
//
//	go run ./examples/subflow
package main

import (
	"fmt"
	"log"

	tea "charm.land/bubbletea/v2"

	"github.com/ben-coeppicus/bubbleflow/core"
	"github.com/ben-coeppicus/bubbleflow/render"
	flowtea "github.com/ben-coeppicus/bubbleflow/tea"
)

func main() {
	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		log.Fatal(err)
	}

	if err := seed(store); err != nil {
		log.Fatal(err)
	}

	m, err := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: render.New(render.Options{Theme: render.DefaultDarkTheme()}),
	})
	if err != nil {
		log.Fatal(err)
	}

	if _, err := tea.NewProgram(m).Run(); err != nil {
		log.Fatal(err)
	}
}

// seed fills the store with a group that contains two nodes, plus an edge
// that crosses the group boundary.
func seed(store *core.Store) error {
	// The group. It is an ordinary node whose type is "group"; the renderer
	// draws it as a labelled frame.
	group := core.NewNode("group", core.Point{X: 6, Y: 4}, "Build")
	group.WithType("group").WithSize(44, 12)

	// The children. Their positions are relative to the group's origin
	// (REQ-SUB-001), so they move with the group when it is dragged.
	compile := core.NewNode("compile", core.Point{X: 2, Y: 3}, "Compile")
	compile.WithType("service").WithSize(16, 3)
	compile.WithParent("group")

	package_ := core.NewNode("package", core.Point{X: 20, Y: 3}, "Package")
	package_.WithType("service").WithSize(16, 3)
	package_.WithParent("group")

	// A node outside the group, so the edge crossing the boundary is
	// visible.
	publish := core.NewNode("publish", core.Point{X: 62, Y: 10}, "Publish")
	publish.WithType("output").WithSize(18, 3)

	nodes := []core.Node{group, compile, package_, publish}
	if err := store.SetNodes(nodes); err != nil {
		return fmt.Errorf("set nodes: %w", err)
	}

	edges := []core.Edge{
		core.NewEdge("compile-package", "compile", "package"),
		core.NewEdge("package-publish", "package", "publish"),
	}
	if err := store.SetEdges(edges); err != nil {
		return fmt.Errorf("set edges: %w", err)
	}

	return nil
}
