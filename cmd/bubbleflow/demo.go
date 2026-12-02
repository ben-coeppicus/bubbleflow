package main

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/bubbleflow/internal/demo"
	"github.com/ben-coeppicus/bubbleflow/render"
	flowtea "github.com/ben-coeppicus/bubbleflow/tea"
)

// demoCommand runs the built-in demo editor.
func demoCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "demo",
		Short: "Run the built-in demo editor",
		Long: `Run the built-in demo editor.

The demo is a small CI/CD pipeline. Drag the nodes, connect them, select them
and delete them. The bar at the bottom lists the key bindings.`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			m, err := demoProgram()
			if err != nil {
				return err
			}

			if _, err := tea.NewProgram(m).Run(); err != nil {
				return fmt.Errorf("run: %w", err)
			}

			return nil
		},
	}
}

// demoProgram builds the model the demo command runs.
//
// It is separate from the command so that it can be tested: the program
// itself needs a terminal, but the model does not.
func demoProgram() (*flowtea.Model, error) {
	store, err := demo.NewStore()
	if err != nil {
		return nil, err
	}

	m, err := flowtea.New(flowtea.Options{
		Store: store,
		Renderer: render.New(render.Options{
			Theme: render.DefaultDarkTheme(),
			// The background is off by default (Q-57), but the demo looks
			// better with it: the dots show the scale of the graph.
			Background: render.BackgroundOptions{Variant: render.BackgroundDots},
		}),
		Panels: demo.Panels(store),
	})
	if err != nil {
		return nil, err
	}

	return m, nil
}
