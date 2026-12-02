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
// A host that wants different panels supplies its own: `tea.Options.Panels`
// takes a list of panel content, and a panel at the same position replaces
// the standard one there (REQ-CHROME-023).
//
// The panels are display-only: the host owns the underlying model. Interactive
// components — a text input, a text area — belong to the host, not to a
// panel.
//
// Run it with:
//
//	go run ./examples/inspector
package main

import (
	"fmt"
	"log"

	tea "charm.land/bubbletea/v2"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/panels"
	"github.com/ben-coeppicus/bubbleflow/render"
	flowtea "github.com/ben-coeppicus/bubbleflow/tea"
)

func main() {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		log.Fatal(err)
	}

	if err := seed(store); err != nil {
		log.Fatal(err)
	}

	m, err := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: render.New(render.Options{Theme: render.DefaultDarkTheme()}),
		Panels:   hostPanels(),
	})
	if err != nil {
		log.Fatal(err)
	}

	if _, err := tea.NewProgram(m).Run(); err != nil {
		log.Fatal(err)
	}
}

// hostPanels builds the panels this host wants.
//
// Passing them to `tea.Options.Panels` replaces the standard panels at the
// same positions, so the inspector below shows the fields this application
// cares about rather than the default set.
func hostPanels() []render.PanelContent {
	help := panels.NewHelpBar(panels.HelpOptions{
		KeyMap: model.DefaultKeyMap(),
		Width:  72,
	})

	inspector := panels.NewInspector(panels.InspectorOptions{
		Fields: []panels.Field{
			{Label: "Type", Value: func(n model.Node) string { return n.Type }},
			{Label: "Label", Value: func(n model.Node) string { return n.Label }},
			{Label: "ID", Value: func(n model.Node) string { return n.ID }},
		},
	})

	palette := panels.NewPalette(panels.PaletteOptions{
		Types: []panels.PaletteEntry{
			{Type: "input", Label: "Input", Description: "where the flow starts"},
			{Type: "service", Label: "Service", Description: "a unit of work"},
			{Type: "output", Label: "Output", Description: "where the flow ends"},
		},
	})

	return []render.PanelContent{help, inspector, palette}
}

// seed fills the store with a small graph.
func seed(store *engine.Store) error {
	nodes := []model.Node{
		model.NewNode("start", model.Point{X: 4, Y: 4}, "Start"),
		model.NewNode("work", model.Point{X: 30, Y: 4}, "Work"),
		model.NewNode("end", model.Point{X: 56, Y: 4}, "End"),
	}
	nodes[0].WithType("input").WithSize(20, 3)
	nodes[1].WithType("service").WithSize(20, 3)
	nodes[2].WithType("output").WithSize(20, 3)

	if err := store.SetNodes(nodes); err != nil {
		return fmt.Errorf("set nodes: %w", err)
	}

	if err := store.SetEdges([]model.Edge{
		model.NewEdge("start-work", "start", "work"),
		model.NewEdge("work-end", "work", "end"),
	}); err != nil {
		return fmt.Errorf("set edges: %w", err)
	}

	return nil
}
