package main

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/internal/flowfile"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/render"
)

// renderCommand renders a flow file to the terminal.
func renderCommand() *cobra.Command {
	var (
		cols  int
		rows  int
		theme string
	)

	cmd := &cobra.Command{
		Use:   "render <file>",
		Short: "Render a flow file to the terminal",
		Long: `Render a flow file to the terminal.

The file is a JSON description of a graph — see the flowfile package for the
format. The graph is framed to fit the canvas, so the output shows the whole
flow whatever its coordinates.`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			f, err := flowfile.Load(args[0])
			if err != nil {
				return err
			}

			store, err := engine.NewStore(engine.DefaultOptions())
			if err != nil {
				return fmt.Errorf("new store: %w", err)
			}
			if err := f.Apply(store); err != nil {
				return err
			}

			store.SetSize(cols, rows)
			if err := store.FitView(engine.FitViewOptions{
				Padding: model.Padding{Fraction: 0.05},
			}); err != nil {
				return fmt.Errorf("fit view: %w", err)
			}

			r := render.New(render.Options{Theme: themeFor(theme)})
			frame := r.Render(store.Snapshot(), cols, rows)

			fmt.Print(frame.String())

			return nil
		},
	}

	cmd.Flags().IntVar(&cols, "cols", 120, "the canvas width, in cells")
	cmd.Flags().IntVar(&rows, "rows", 40, "the canvas height, in cells")
	cmd.Flags().StringVar(&theme, "theme", "dark", "the colour theme: dark or light")

	return cmd
}

// themeFor picks a theme by name.
func themeFor(name string) render.Theme {
	switch name {
	case "light":
		return render.DefaultLightTheme()
	default:
		return render.DefaultDarkTheme()
	}
}
