// Command ssh serves the flow editor over SSH.
//
// Wish runs one Bubble Tea program per connection, and the session's terminal
// size arrives as a tea.WindowSizeMsg exactly as it does locally, so the
// canvas logic is unchanged over SSH.
//
// The server has **no authentication**: anyone who can reach the port gets an
// editor. That is a deliberate choice for a demo, and it is why the server
// binds to localhost by default and prints a loud banner.
//
// Run it with:
//
//	go run ./examples/ssh
//
// Then, from another terminal:
//
//	ssh localhost -p 2323
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	wishbubbletea "charm.land/wish/v2/bubbletea"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/internal/hostkey"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/render"
	flowtea "github.com/ben-coeppicus/bubbleflow/tea"
)

// banner is shown before the editor starts.
//
// The warning matters: the server is unauthenticated, so anyone who can
// reach the address can use the editor.
const banner = `
  ┌──────────────────────────────────────────────────────────┐
  │  bubbleflow — an interactive flow editor, over SSH       │
  │                                                          │
  │  This server has NO authentication. Anyone who can       │
  │  reach it can use the editor.                            │
  │                                                          │
  │  Drag nodes, connect them, press ? for the key bindings. │
  └──────────────────────────────────────────────────────────┘
`

func main() {
	addr := flag.String("addr", "localhost:2323", "the address to listen on")
	flag.Parse()

	if err := serve(*addr); err != nil {
		log.Fatal(err)
	}
}

// serve runs the SSH server until it fails.
func serve(addr string) error {
	hostKey, err := hostkey.PEM()
	if err != nil {
		return fmt.Errorf("host key: %w", err)
	}

	srv, err := wish.NewServer(
		wish.WithAddress(addr),
		wish.WithBanner(banner),
		wish.WithHostKeyPEM(hostKey),
		wish.WithMiddleware(
			wishbubbletea.Middleware(newFlow),
		),
	)
	if err != nil {
		return fmt.Errorf("new server: %w", err)
	}

	fmt.Fprintf(os.Stderr, "bubbleflow is listening on %s\n", addr)
	fmt.Fprintln(os.Stderr, "connect with: ssh localhost -p 2323")

	if err := srv.ListenAndServe(); err != nil {
		return fmt.Errorf("listen and serve: %w", err)
	}

	return nil
}

// newFlow builds the model for one connection.
//
// Each connection gets its own store, so two people editing at the same time
// do not share a graph (Q-62: one *Store per flow).
func newFlow(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		log.Printf("bubbleflow: new store: %v", err)
		return nil, nil
	}

	if err := seed(store); err != nil {
		log.Printf("bubbleflow: seed: %v", err)
		return nil, nil
	}

	m, err := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: render.New(render.Options{Theme: render.DefaultDarkTheme()}),
	})
	if err != nil {
		log.Fatal(err)
	}

	return m, nil
}

// seed fills the store with a small pipeline.
func seed(store *engine.Store) error {
	nodes := []model.Node{
		model.NewNode("in", model.Point{X: 2, Y: 4}, "Source"),
		model.NewNode("work", model.Point{X: 26, Y: 4}, "Transform"),
		model.NewNode("out", model.Point{X: 50, Y: 4}, "Sink"),
	}
	nodes[0].WithType("input").WithSize(18, 3)
	nodes[1].WithType("service").WithSize(18, 3)
	nodes[2].WithType("output").WithSize(18, 3)

	if err := store.SetNodes(nodes); err != nil {
		return fmt.Errorf("set nodes: %w", err)
	}

	return store.SetEdges([]model.Edge{
		model.NewEdge("in-work", "in", "work"),
		model.NewEdge("work-out", "work", "out"),
	})
}
