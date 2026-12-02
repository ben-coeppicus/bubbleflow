// Command headless drives bubbleflow without a terminal.
//
// The core package has no dependency on Bubble Tea and no dependency on any
// terminal: it can be loaded, queried and mutated headlessly. That is what
// makes the engine testable, reusable from other TUI stacks such as tview or
// tcell, and usable from a server or a CI job.
//
// This example builds a small CI/CD pipeline and then:
//
//  1. prints the graph as an indented tree,
//  2. answers the graph questions a host typically asks,
//  3. computes the viewport that frames the content,
//  4. subscribes to the change stream and mutates the graph.
//
// Run it with:
//
//	go run ./examples/headless
package main

import (
	"fmt"
	"log"
	"os"
	"sort"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
)

// canvas is the size of the virtual terminal the viewport is computed for.
// It matches the size used by the tests and by the recordings: 120×40 cells.
const (
	canvasCols = 120
	canvasRows = 40
)

func main() {
	if err := run(os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func run(w *os.File) error {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		return fmt.Errorf("new store: %w", err)
	}

	if err := seed(store); err != nil {
		return err
	}

	fmt.Fprintln(w, "── the graph ──────────────────────────────────────────")
	printTree(w, store)

	fmt.Fprintln(w, "\n── the neighbourhood of \"test\" ──────────────────────────")
	for _, n := range store.Incomers("test") {
		fmt.Fprintf(w, "  ← %s (%s)\n", n.Label, n.ID)
	}
	for _, n := range store.Outgoers("test") {
		fmt.Fprintf(w, "  → %s (%s)\n", n.Label, n.ID)
	}
	for _, e := range store.ConnectedEdges("test") {
		fmt.Fprintf(w, "  ─ %s → %s\n", e.Source, e.Target)
	}

	fmt.Fprintln(w, "\n── framing the content ─────────────────────────────────")
	bounds := store.NodeBounds()
	fmt.Fprintf(w, "  bounds      %s\n", formatRect(bounds))

	vp := model.GetViewportForBounds(
		bounds,
		canvasCols, canvasRows,
		store.Options().Viewport.MinZoom, store.Options().Viewport.MaxZoom,
		model.Padding{Fraction: 0.05},
	)
	fmt.Fprintf(w, "  viewport    x=%.2f y=%.2f zoom=%.3f\n", vp.X, vp.Y, vp.Zoom)

	fmt.Fprintln(w, "\n── the change stream ───────────────────────────────────")
	unsubscribe := store.OnChange(func(cs model.ChangeSet) {
		for _, ch := range cs.NodeChanges {
			fmt.Fprintf(w, "  node %s: %s", ch.ID, changeKind(ch.Kind))
			if ch.Position != nil {
				fmt.Fprintf(w, " to (%.0f, %.0f)", ch.Position.X, ch.Position.Y)
			}
			fmt.Fprintln(w)
		}
		for _, ch := range cs.EdgeChanges {
			fmt.Fprintf(w, "  edge %s: %s\n", ch.ID, changeKind(ch.Kind))
		}
	})
	defer unsubscribe()

	// Mutating the store publishes a change set.
	if err := store.UpdateNode("deploy", func(n *model.Node) {
		n.Position = model.Point{X: n.Position.X, Y: n.Position.Y + 6}
	}); err != nil {
		return fmt.Errorf("move deploy: %w", err)
	}

	store.SetSelection([]string{"deploy"}, nil)

	fmt.Fprintf(w, "\n  selection: %v\n", store.Selection().Nodes)

	return nil
}

// seed fills the store with a small CI/CD pipeline.
//
// The layout is a diamond: checkout feeds two parallel jobs, which both feed
// deploy.
func seed(store *engine.Store) error {
	checkout := model.NewNode("checkout", model.Point{X: 0, Y: 4}, "Checkout")
	checkout.WithType("input").WithSize(20, 3)

	build := model.NewNode("build", model.Point{X: 26, Y: 0}, "Build")
	build.WithType("service").WithSize(20, 3)

	test := model.NewNode("test", model.Point{X: 26, Y: 4}, "Test")
	test.WithType("service").WithSize(20, 3)

	lint := model.NewNode("lint", model.Point{X: 26, Y: 8}, "Lint")
	lint.WithType("service").WithSize(20, 3)

	deploy := model.NewNode("deploy", model.Point{X: 52, Y: 4}, "Deploy")
	deploy.WithType("output").WithSize(20, 3)

	if err := store.SetNodes([]model.Node{checkout, build, test, lint, deploy}); err != nil {
		return fmt.Errorf("set nodes: %w", err)
	}

	edges := []model.Edge{
		model.NewEdge("checkout-build", "checkout", "build"),
		model.NewEdge("checkout-test", "checkout", "test"),
		model.NewEdge("checkout-lint", "checkout", "lint"),
		model.NewEdge("build-deploy", "build", "deploy"),
		model.NewEdge("test-deploy", "test", "deploy"),
		model.NewEdge("lint-deploy", "lint", "deploy"),
	}
	for i := range edges {
		edges[i].WithLabel(edges[i].Source + " → " + edges[i].Target)
	}

	if err := store.SetEdges(edges); err != nil {
		return fmt.Errorf("set edges: %w", err)
	}

	return nil
}

// printTree writes the graph as an indented tree of nodes and their edges.
//
// The output is sorted, so it is stable between runs and diffs cleanly — the
// same property REQ-QUAL-032 asks of the library's own text export.
func printTree(w *os.File, store *engine.Store) {
	snapshot := store.Snapshot()

	edges := snapshot.Edges()
	sort.Slice(edges, func(i, j int) bool { return edges[i].ID < edges[j].ID })

	bySource := map[string][]model.Edge{}
	for _, e := range edges {
		bySource[e.Source] = append(bySource[e.Source], e)
	}

	for _, n := range snapshot.Nodes() {
		fmt.Fprintf(w, "  ▸ %s [%s]\n", n.Label, n.Type)
		for _, e := range bySource[n.ID] {
			fmt.Fprintf(w, "      → %s\n", e.Target)
		}
	}
}

// changeKind names a change kind for the change stream.
func changeKind(k model.ChangeKind) string {
	switch k {
	case model.ChangeAdd:
		return "added"
	case model.ChangeRemove:
		return "removed"
	case model.ChangePosition:
		return "moved"
	case model.ChangeDimensions:
		return "resized"
	case model.ChangeSelect:
		return "selected"
	case model.ChangeReplace:
		return "replaced"
	case model.ChangeUpdate:
		return "updated"
	case model.ChangeData:
		return "data changed"
	default:
		return "changed"
	}
}

// formatRect formats a rectangle for the report.
func formatRect(r model.Rect) string {
	return fmt.Sprintf("(%.0f, %.0f) %.0f×%.0f", r.X, r.Y, r.Width, r.Height)
}
