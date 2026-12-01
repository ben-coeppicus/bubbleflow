package main

import (
	"fmt"
	"log"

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
and delete them. Press ? for the key bindings.`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			store, err := demo.NewStore()
			if err != nil {
				return err
			}

			m, err := flowtea.New(flowtea.Options{
				Store:    store,
				Renderer: render.New(render.Options{Theme: render.DefaultDarkTheme()}),
			})
			if err != nil {
				log.Fatal(err)
			}

			if _, err := tea.NewProgram(m).Run(); err != nil {
				return fmt.Errorf("run: %w", err)
			}

			return nil
		},
	}
}
