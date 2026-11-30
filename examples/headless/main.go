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

	"github.com/ben-coeppicus/bubbleflow/core"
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
	store, err := core.NewStore(core.DefaultOptions())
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

	vp := core.GetViewportForBounds(
		bounds,
		canvasCols, canvasRows,
		store.Options().Viewport.MinZoom, store.Options().Viewport.MaxZoom,
		core.Padding{Fraction: 0.05},
	)
	fmt.Fprintf(w, "  viewport    x=%.2f y=%.2f zoom=%.3f\n", vp.X, vp.Y, vp.Zoom)

	fmt.Fprintln(w, "\n── the change stream ───────────────────────────────────")
	unsubscribe := store.OnChange(func(cs core.ChangeSet) {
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
	if err := store.UpdateNode("deploy", func(n *core.Node) {
		n.Position = core.Point{X: n.Position.X, Y: n.Position.Y + 6}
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
func seed(store *core.Store) error {
	checkout := core.NewNode("checkout", core.Point{X: 0, Y: 4}, "Checkout")
	checkout.WithType("input").WithSize(20, 3)

	build := core.NewNode("build", core.Point{X: 26, Y: 0}, "Build")
	build.WithType("service").WithSize(20, 3)

	test := core.NewNode("test", core.Point{X: 26, Y: 4}, "Test")
	test.WithType("service").WithSize(20, 3)

	lint := core.NewNode("lint", core.Point{X: 26, Y: 8}, "Lint")
	lint.WithType("service").WithSize(20, 3)

	deploy := core.NewNode("deploy", core.Point{X: 52, Y: 4}, "Deploy")
	deploy.WithType("output").WithSize(20, 3)

	if err := store.SetNodes([]core.Node{checkout, build, test, lint, deploy}); err != nil {
		return fmt.Errorf("set nodes: %w", err)
	}

	edges := []core.Edge{
		core.NewEdge("checkout-build", "checkout", "build"),
		core.NewEdge("checkout-test", "checkout", "test"),
		core.NewEdge("checkout-lint", "checkout", "lint"),
		core.NewEdge("build-deploy", "build", "deploy"),
		core.NewEdge("test-deploy", "test", "deploy"),
		core.NewEdge("lint-deploy", "lint", "deploy"),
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
func printTree(w *os.File, store *core.Store) {
	snapshot := store.Snapshot()

	edges := snapshot.Edges()
	sort.Slice(edges, func(i, j int) bool { return edges[i].ID < edges[j].ID })

	bySource := map[string][]core.Edge{}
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
func changeKind(k core.ChangeKind) string {
	switch k {
	case core.ChangeAdd:
		return "added"
	case core.ChangeRemove:
		return "removed"
	case core.ChangePosition:
		return "moved"
	case core.ChangeDimensions:
		return "resized"
	case core.ChangeSelect:
		return "selected"
	case core.ChangeReplace:
		return "replaced"
	case core.ChangeUpdate:
		return "updated"
	case core.ChangeData:
		return "data changed"
	default:
		return "changed"
	}
}

// formatRect formats a rectangle for the report.
func formatRect(r core.Rect) string {
	return fmt.Sprintf("(%.0f, %.0f) %.0f×%.0f", r.X, r.Y, r.Width, r.Height)
}
