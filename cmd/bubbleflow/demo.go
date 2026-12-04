package main

import (
	"errors"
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
and delete them. The bar at the bottom lists the key bindings.

Press q to leave the editor.`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			m, err := demoProgram()
			if err != nil {
				return err
			}

			if _, err := tea.NewProgram(&demoModel{Model: m}).Run(); err != nil {
				// An interrupt is how the program ends: the user pressed
				// Ctrl-C, or the hot reload interrupted it. It is not a
				// failure, and it is not worth an error message.
				if errors.Is(err, tea.ErrInterrupted) {
					return nil
				}
				return fmt.Errorf("run: %w", err)
			}

			return nil
		},
	}
}

// demoModel is the flow with a way out.
//
// The flow has no quit action of its own: how a program ends is the host's
// business. The keyboard is in raw mode while the flow is on the screen, so
// Ctrl-C is a keystroke and not a signal, and the program has to be told to
// stop.
type demoModel struct {
	*flowtea.Model
}

// Update implements [tea.Model].
//
// It watches for the quit keys and passes everything else to the flow.
func (m *demoModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	_, cmd := m.Model.Update(msg)
	return m, cmd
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
