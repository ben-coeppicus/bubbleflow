package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	wishbubbletea "charm.land/wish/v2/bubbletea"
	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/internal/hostkey"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/render"
	flowtea "github.com/ben-coeppicus/bubbleflow/tea"
)

// serveBanner is shown before the editor starts.
//
// The server has no authentication, so the warning matters: anyone who can
// reach the address can use the editor.
const serveBanner = `
  ┌──────────────────────────────────────────────────────────┐
  │  bubbleflow — an interactive flow editor, over SSH       │
  │                                                          │
  │  This server has NO authentication. Anyone who can       │
  │  reach it can use the editor.                            │
  └──────────────────────────────────────────────────────────┘
`

// serveCommand serves the editor over SSH.
func serveCommand() *cobra.Command {
	var addr string

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve the editor over SSH",
		Long: `Serve the editor over SSH.

Each connection gets its own graph. The server has no authentication, so it
binds to localhost by default; pass --addr to listen elsewhere, and only do
so on a network you trust.`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			hostKey, err := hostkey.PEM()
			if err != nil {
				return fmt.Errorf("host key: %w", err)
			}

			srv, err := wish.NewServer(
				wish.WithAddress(addr),
				wish.WithBanner(serveBanner),
				wish.WithHostKeyPEM(hostKey),
				wish.WithMiddleware(
					wishbubbletea.Middleware(newFlow),
				),
			)
			if err != nil {
				return fmt.Errorf("new server: %w", err)
			}

			fmt.Fprintf(os.Stderr, "bubbleflow is listening on %s\n", addr)

			if err := srv.ListenAndServe(); err != nil {
				return fmt.Errorf("listen and serve: %w", err)
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&addr, "addr", "localhost:2323", "the address to listen on")

	return cmd
}

// newFlow builds the model for one connection.
//
// Each connection gets its own store, so two people editing at the same time
// do not share a graph (Q-62: one *Store per flow).
func newFlow(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	m, opts, err := newFlowModel()
	if err != nil {
		// One broken connection must not take the server down with it: the
		// session is told why it ended, and the server stays up for the
		// others.
		wish.Fatalln(s, "bubbleflow: ", err)
		return nil, nil
	}

	return m, opts
}

// newFlowModel builds the model for one connection.
//
// It is separate from [newFlow] so that it can be tested: the model needs no
// terminal, but the session does.
func newFlowModel() (tea.Model, []tea.ProgramOption, error) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		return nil, nil, fmt.Errorf("new store: %w", err)
	}

	nodes := []model.Node{
		model.NewNode("in", model.Point{X: 2, Y: 4}, "Source"),
		model.NewNode("work", model.Point{X: 26, Y: 4}, "Transform"),
		model.NewNode("out", model.Point{X: 50, Y: 4}, "Sink"),
	}
	if err := store.SetNodes(nodes); err != nil {
		return nil, nil, fmt.Errorf("set nodes: %w", err)
	}
	if err := store.SetEdges([]model.Edge{
		model.NewEdge("in-work", "in", "work"),
		model.NewEdge("work-out", "work", "out"),
	}); err != nil {
		return nil, nil, fmt.Errorf("set edges: %w", err)
	}

	m, err := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: render.New(render.Options{Theme: render.DefaultDarkTheme()}),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("new flow: %w", err)
	}

	return m, nil, nil
}
