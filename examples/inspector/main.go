//go:build bubbleflow_pending

// Command inspector demonstrates the standard chrome panels.
//
// The library ships three panels (REQ-CHROME-022):
//
//   - the **help bar**, generated from the active key map, so it can never
//     drift from the real bindings (REQ-CHROME-024);
//   - the **inspector**, showing the focused node's fields;
//   - the **palette**, listing the node types registered with the renderer
//     (REQ-CHROME-025).
//
// The panels are display-only: the host owns the underlying model. Interactive
// components — a text input, a text area — belong to the host, not to a
// panel.
//
// Run it with:
//
//	go run ./examples/inspector
//
// The build tag is temporary. It is removed once the `render` and `tea`
// packages land — see examples/README.md.
package main

import (
	"fmt"
	"log"

	tea "charm.land/bubbletea/v2"

	"github.com/bencoeppicus/bubbleflow/core"
	"github.com/bencoeppicus/bubbleflow/panels"
	"github.com/bencoeppicus/bubbleflow/render"
	flowtea "github.com/bencoeppicus/bubbleflow/tea"
)

func main() {
	store, err := core.NewStore(options())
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

// options turns the standard panels on.
func options() core.Options {
	opts := core.DefaultOptions()

	opts.Chrome.Panels.EnableHelp = true
	opts.Chrome.Panels.EnableInspector = true
	opts.Chrome.Panels.EnablePalette = true

	opts.Events.OnInit = func() {
		fmt.Println("tab cycles the focus, ? shows the help bar")
		for _, f := range inspectorFields() {
			fmt.Printf("inspector field: %s\n", f.Label)
		}
		for _, e := range paletteEntries() {
			fmt.Printf("palette entry: %s (%s)\n", e.Label, e.Type)
		}
	}

	return opts
}

// inspectorFields describes what the inspector shows for the focused node.
//
// The standard inspector shows the node's id, type and label. A host that
// wants more describes its own fields with the panels package:
//
//	fields := []panels.Field{
//	    {Label: "Type", Value: func(n core.Node) string { return n.Type }},
//	}
//
// TODO(REQ-CHROME-023): registering a host panel at a position — replacing
// the standard one there — is the one part of the panel API that the
// requirements leave open. It lands with the `panels` package.
func inspectorFields() []panels.Field {
	return []panels.Field{
		{Label: "Type", Value: func(n core.Node) string { return n.Type }},
		{Label: "Label", Value: func(n core.Node) string { return n.Label }},
		{Label: "ID", Value: func(n core.Node) string { return n.ID }},
	}
}

// paletteEntries describes the node types the palette lists.
//
// The palette reads the renderer's registry, so this list is really a
// description of what the host intends to register.
func paletteEntries() []panels.PaletteEntry {
	return []panels.PaletteEntry{
		{Type: "input", Label: "Input", Description: "where the flow starts"},
		{Type: "service", Label: "Service", Description: "a unit of work"},
		{Type: "output", Label: "Output", Description: "where the flow ends"},
	}
}

// seed fills the store with a small graph.
func seed(store *core.Store) error {
	nodes := []core.Node{
		core.NewNode("start", core.Point{X: 4, Y: 4}, "Start"),
		core.NewNode("work", core.Point{X: 30, Y: 4}, "Work"),
		core.NewNode("end", core.Point{X: 56, Y: 4}, "End"),
	}
	nodes[0].WithType("input").WithSize(20, 3)
	nodes[1].WithType("service").WithSize(20, 3)
	nodes[2].WithType("output").WithSize(20, 3)

	if err := store.SetNodes(nodes); err != nil {
		return fmt.Errorf("set nodes: %w", err)
	}

	if err := store.SetEdges([]core.Edge{
		core.NewEdge("start-work", "start", "work"),
		core.NewEdge("work-end", "work", "end"),
	}); err != nil {
		return fmt.Errorf("set edges: %w", err)
	}

	return nil
}
