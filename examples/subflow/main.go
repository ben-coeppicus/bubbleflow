//go:build bubbleflow_pending

// Command subflow demonstrates nested graphs.
//
// A node with children is a *subflow*: the children carry the parent's id in
// their `ParentID`, and their positions are relative to the parent's origin
// (REQ-SUB-001). Dragging the parent moves the whole subtree.
//
// Run it with:
//
//	go run ./examples/subflow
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
	store, err := core.NewStore(core.DefaultOptions())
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

// seed fills the store with a group that contains two nodes, plus an edge
// that crosses the group boundary.
func seed(store *core.Store) error {
	// The group. It is an ordinary node whose type is "group"; the renderer
	// draws it as a labelled frame.
	group := core.NewNode("group", core.Point{X: 0, Y: 0}, "Build")
	group.WithType("group").WithSize(44, 12)

	// The children. Their positions are relative to the group's origin.
	compile := core.NewNode("compile", core.Point{X: 4, Y: 4}, "Compile")
	compile.WithType("service").WithSize(18, 3).WithParent("group")

	package_ := core.NewNode("package", core.Point{X: 24, Y: 4}, "Package")
	package_.WithType("service").WithSize(18, 3).WithParent("group")

	// A node outside the group, so the edge crossing the boundary is
	// visible.
	publish := core.NewNode("publish", core.Point{X: 52, Y: 4}, "Publish")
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
