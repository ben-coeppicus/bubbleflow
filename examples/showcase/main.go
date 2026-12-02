// Command showcase shows one of the project's demonstration scenes.
//
// The recordings are made from this program. Each scene sets up a graph, a
// set of options and a viewport, and then waits for the user. The tapes drive
// it with synthetic keystrokes, because the keyboard model is complete on its
// own (REQ-QUAL-030) and because VHS cannot send mouse events.
//
// Every scene puts a distinctive word on screen, so a tape can synchronise on
// application state with `Wait+Screen /word/` instead of sleeping.
//
// Run it with:
//
//	go run ./examples/showcase -scene connect
//
// List the scenes with:
//
//	go run ./examples/showcase -list
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"sort"

	tea "charm.land/bubbletea/v2"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/panels"
	"github.com/ben-coeppicus/bubbleflow/render"
	flowtea "github.com/ben-coeppicus/bubbleflow/tea"
)

// scene is one demonstration: a graph, some options, and the word a tape
// waits for.
type scene struct {
	// name is the scene's identifier, as passed to -scene.
	name string

	// label is a word that is visible on screen when the scene is up.
	label string

	// store builds the scene's graph.
	store func(opts engine.Options) (*engine.Store, error)

	// options adjusts the engine's configuration for the scene.
	options func(*engine.Options)

	// renderOptions adjusts the renderer's configuration for the scene.
	renderOptions func(*render.Options)

	// panels are the panels the host supplies, if any. It takes the
	// renderer, so that a panel can read its registry.
	panels func(renderer *render.Renderer) []render.PanelContent

	// toolbars produces the node and edge toolbars the scene shows, if any.
	toolbars render.ToolbarProvider
}

// scenes holds every scene, keyed by name.
var scenes = map[string]scene{
	"basic": {
		name:  "basic",
		label: "Hello",
		store: basicScene,
	},
	"drag": {
		name:  "drag",
		label: "Drag me",
		store: dragScene,
	},
	"connect": {
		name:  "connect",
		label: "Connect from",
		store: connectScene,
	},
	"reconnect": {
		name:  "reconnect",
		label: "Reconnect me",
		store: reconnectScene,
	},
	"select": {
		name:  "select",
		label: "Select me",
		store: selectScene,
	},
	"multi-select": {
		name:  "multi-select",
		label: "First",
		store: multiSelectScene,
		options: func(o *engine.Options) {
			// Ctrl+Enter is the library's default, but a terminal cannot
			// tell Ctrl+Enter from Enter: both arrive as a carriage
			// return. Ctrl+Space arrives as NUL, which every terminal
			// delivers, so the scene rebinds the toggle.
			o.Interaction.KeyMap.ToggleSelect = []string{"ctrl+space"}
		},
	},
	"delete": {
		name:  "delete",
		label: "Delete me",
		store: deleteScene,
	},
	"pan-zoom": {
		name:  "pan-zoom",
		label: "Pan me",
		store: panZoomScene,
	},
	"fit-view": {
		name:  "fit-view",
		label: "Fit me",
		store: fitViewScene,
	},
	"keyboard": {
		name:  "keyboard",
		label: "Focus me",
		store: keyboardScene,
	},
	"resize": {
		name:  "resize",
		label: "Resize me",
		store: resizeScene,
	},
	"subflow": {
		name:  "subflow",
		label: "Group",
		store: subflowScene,
	},
	"chrome": {
		name:  "chrome",
		label: "Chrome",
		store: chromeScene,
		renderOptions: func(o *render.Options) {
			// A dotted background makes the canvas read as a canvas.
			o.Background = render.BackgroundOptions{
				Variant: render.BackgroundDots,
				Gap:     4,
			}
		},
	},
	"panels": {
		name:  "panels",
		label: "Panels",
		store: panelsScene,
		options: func(o *engine.Options) {
			o.Chrome.Panels.EnableHelp = true
			o.Chrome.Panels.EnableInspector = true
			o.Chrome.Panels.EnablePalette = true
		},
		panels: scenePanels,
	},
	"edge-types": {
		name:  "edge-types",
		label: "Bezier",
		store: edgeTypesScene,
	},
	"markers": {
		name:  "markers",
		label: "Arrow",
		store: markersScene,
	},
	"animated": {
		name:  "animated",
		label: "Animated",
		store: animatedScene,
	},
	"toolbars": {
		name:     "toolbars",
		label:    "Toolbar",
		store:    toolbarsScene,
		toolbars: sceneToolbars(),
	},
	"zoomed-out": {
		name:  "zoomed-out",
		label: "Overview",
		store: zoomedOutScene,
	},
	"export-text": {
		name:  "export-text",
		label: "",
		store: exportTextScene,
	},
}

func main() {
	var (
		sceneName = flag.String("scene", "basic", "the scene to show")
		list      = flag.Bool("list", false, "list the scenes and exit")
	)
	flag.Parse()

	if *list {
		names := make([]string, 0, len(scenes))
		for name := range scenes {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			fmt.Println(name)
		}
		return
	}

	sc, ok := scenes[*sceneName]
	if !ok {
		fmt.Fprintf(os.Stderr, "showcase: unknown scene %q\n", *sceneName)
		os.Exit(1)
	}

	opts := engine.DefaultOptions()
	if sc.options != nil {
		sc.options(&opts)
	}

	store, err := sc.store(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "showcase: %v\n", err)
		os.Exit(1)
	}

	// The text export is not a screen; it prints the tree and waits for a
	// keypress. The wait matters: a recording needs the text to stay on
	// screen long enough to be captured.
	if sc.name == "export-text" {
		if err := engine.WriteText(os.Stdout, store.Snapshot()); err != nil {
			fmt.Fprintf(os.Stderr, "showcase: write text: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("\n(press any key to exit)")
		var key [1]byte
		_, _ = os.Stdin.Read(key[:])
		return
	}

	renderOpts := render.Options{Theme: render.DefaultDarkTheme(), Toolbars: sc.toolbars}
	if sc.renderOptions != nil {
		sc.renderOptions(&renderOpts)
	}
	renderer := render.New(renderOpts)
	registerTypes(renderer)

	// The panels are built after the renderer, so that the palette can
	// read the renderer's registry (REQ-CHROME-025).
	var hostPanels []render.PanelContent
	if sc.panels != nil {
		hostPanels = sc.panels(renderer)
	}

	m, err := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: renderer,
		Panels:   hostPanels,
	})
	if err != nil {
		log.Fatal(err)
	}

	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Fprintf(os.Stderr, "showcase: %v\n", err)
		os.Exit(1)
	}
}

// scenePanels builds the panels the panel scene shows.
//
// A host supplies its own panels to replace the standard ones at the same
// position (REQ-CHROME-023). The palette reads the renderer's registry, so
// registering a node type adds it to the palette (REQ-CHROME-025).
func scenePanels(renderer *render.Renderer) []render.PanelContent {
	return []render.PanelContent{
		panels.NewHelpBar(panels.HelpOptions{
			KeyMap: model.DefaultKeyMap(),
			Width:  72,
		}),
		panels.NewInspector(panels.InspectorOptions{
			Fields: []panels.Field{
				{Label: "Type", Value: func(n model.Node) string { return n.Type }},
				{Label: "Label", Value: func(n model.Node) string { return n.Label }},
				{Label: "ID", Value: func(n model.Node) string { return n.ID }},
			},
		}),
		panels.NewPalette(panels.PaletteOptions{
			Registry: renderer,
		}),
	}
}

// registerTypes registers the node types the scenes use.
//
// A host that uses a type of its own registers a renderer for it, and the
// palette picks it up from the registry.
func registerTypes(renderer *render.Renderer) {
	renderer.RegisterNodeType("service", func(ctx render.NodeRenderContext) render.NodeRenderResult {
		lines := make([]string, 0, len(ctx.Node.Lines)+1)
		if ctx.Node.Label != "" {
			lines = append(lines, ctx.Node.Label)
		}
		lines = append(lines, ctx.Node.Lines...)

		return render.NodeRenderResult{Lines: lines}
	})

	renderer.DescribeNodeType("service", "Service", "a unit of work")
	renderer.DescribeNodeType("input", "Input", "where the flow starts")
	renderer.DescribeNodeType("output", "Output", "where the flow ends")
}

// node is a small helper for the scenes.
func node(id string, x, y float64, label, kind string) model.Node {
	n := model.NewNode(id, model.Point{X: x, Y: y}, label)
	n.WithType(kind).WithSize(18, 3)
	return n
}

// newStore returns a store holding the given nodes and edges.
func newStore(opts engine.Options, nodes []model.Node, edges []model.Edge) (*engine.Store, error) {
	store, err := engine.NewStore(opts)
	if err != nil {
		return nil, fmt.Errorf("new store: %w", err)
	}
	if err := store.SetNodes(nodes); err != nil {
		return nil, fmt.Errorf("set nodes: %w", err)
	}
	if err := store.SetEdges(edges); err != nil {
		return nil, fmt.Errorf("set edges: %w", err)
	}
	store.SetSize(120, 40)
	return store, nil
}

func basicScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("hello", 4, 4, "Hello", "service"),
			node("world", 30, 8, "World", "service"),
		},
		[]model.Edge{model.NewEdge("hello-world", "hello", "world")},
	)
}

func dragScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("drag", 10, 6, "Drag me", "service"),
			node("other", 50, 6, "Other", "service"),
		},
		[]model.Edge{model.NewEdge("drag-other", "drag", "other")},
	)
}

func connectScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("from", 8, 6, "Connect from", "service"),
			node("to", 52, 6, "Connect to", "service"),
		},
		nil,
	)
}

func reconnectScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("from", 8, 6, "Reconnect me", "service"),
			node("to", 40, 6, "Reconnect to", "service"),
			node("elsewhere", 72, 6, "Elsewhere", "service"),
		},
		[]model.Edge{model.NewEdge("from-to", "from", "to")},
	)
}

func selectScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("one", 6, 4, "Select me", "service"),
			node("two", 30, 4, "Second", "service"),
			node("three", 54, 4, "Third", "service"),
		},
		nil,
	)
}

func multiSelectScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("one", 6, 4, "First", "service"),
			node("two", 30, 4, "Second", "service"),
			node("three", 54, 4, "Third", "service"),
		},
		nil,
	)
}

func deleteScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("one", 6, 4, "Delete me", "service"),
			node("two", 30, 4, "Second", "service"),
		},
		nil,
	)
}

func panZoomScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("one", 4, 2, "Pan me", "service"),
			node("two", 30, 10, "Second", "service"),
			node("three", 56, 18, "Third", "service"),
		},
		nil,
	)
}

func fitViewScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("one", 4, 2, "Fit me", "service"),
			node("two", 60, 20, "Second", "service"),
			node("three", 120, 38, "Third", "service"),
		},
		nil,
	)
}

func keyboardScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("one", 8, 5, "Focus me", "service"),
			node("two", 34, 5, "Second", "service"),
			node("three", 60, 5, "Third", "service"),
		},
		nil,
	)
}

func resizeScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("one", 10, 6, "Resize me", "service"),
			node("two", 50, 6, "Other", "service"),
		},
		nil,
	)
}

func subflowScene(opts engine.Options) (*engine.Store, error) {
	// The group is a container: it is drawn behind its children, and the
	// children's positions are measured from the group's origin rather
	// than from the flow's (REQ-SUB-001).
	group := node("group", 6, 4, "Group", "group")
	group.WithSize(44, 12)

	compile := node("compile", 2, 3, "Compile", "service")
	compile.WithSize(16, 3)
	compile.WithParent("group")

	package_ := node("package", 20, 3, "Package", "service")
	package_.WithSize(16, 3)
	package_.WithParent("group")

	// The last child hangs out of the group, and is clipped by it
	// (REQ-SUB-011).
	overflow := node("overflow", 38, 3, "Clipped", "service")
	overflow.WithSize(16, 3)
	overflow.WithParent("group")

	publish := node("publish", 62, 10, "Publish", "service")

	return newStore(opts,
		[]model.Node{group, compile, package_, overflow, publish},
		[]model.Edge{
			model.NewEdge("compile-package", "compile", "package"),
			model.NewEdge("package-publish", "package", "publish"),
		},
	)
}

func chromeScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("one", 10, 5, "Chrome", "service"),
			node("two", 40, 12, "Second", "service"),
		},
		nil,
	)
}

func panelsScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("one", 20, 6, "Panels", "service"),
			node("two", 50, 6, "Second", "service"),
		},
		nil,
	)
}

// edgeTypesScene shows the built-in edge types.
//
// Each type gets its own row, so that they are seen side by side rather than
// tangled in a fan of curves. The orthogonal edge is the default, so it
// carries no type at all — which is how most edges in a real graph are drawn.
// The other three are named.
func edgeTypesScene(opts engine.Options) (*engine.Store, error) {
	bezier := model.NewEdge("bezier", "a", "b")
	bezier.WithType(model.EdgeTypeBezier).WithLabel("Bezier")

	straight := model.NewEdge("straight", "c", "d")
	straight.WithType(model.EdgeTypeStraight).WithLabel("Straight")

	orthogonal := model.NewEdge("orthogonal", "e", "f")
	orthogonal.WithLabel("Orthogonal")

	smooth := model.NewEdge("smoothstep", "g", "h")
	smooth.WithType(model.EdgeTypeSmoothStep).WithLabel("Smoothstep")

	return newStore(opts,
		[]model.Node{
			node("a", 4, 0, "From", "service"),
			node("b", 56, 4, "Bezier", "service"),

			node("c", 4, 10, "From", "service"),
			node("d", 56, 14, "Straight", "service"),

			node("e", 4, 20, "From", "service"),
			node("f", 56, 24, "Orthogonal", "service"),

			node("g", 4, 30, "From", "service"),
			node("h", 56, 34, "Smoothstep", "service"),
		},
		[]model.Edge{bezier, straight, orthogonal, smooth},
	)
}

func zoomedOutScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("one", 4, 2, "Overview", "service"),
			node("two", 40, 14, "Second", "service"),
			node("three", 76, 26, "Third", "service"),
		},
		nil,
	)
}

// markersScene shows the five marker shapes.
//
// Each edge carries one marker type, and its label names the type, so that a
// tape can synchronise on the label rather than on a glyph. Each marker gets
// its own row, so that the shapes are seen side by side rather than tangled
// in a fan of curves.
func markersScene(opts engine.Options) (*engine.Store, error) {
	types := []struct {
		id     string
		label  string
		marker model.MarkerType
	}{
		{"arrow", "Arrow", model.MarkerArrow},
		{"closed", "Closed", model.MarkerArrowClosed},
		{"circle", "Circle", model.MarkerCircle},
		{"square", "Square", model.MarkerSquare},
		{"diamond", "Diamond", model.MarkerDiamond},
	}

	nodes := make([]model.Node, 0, len(types)*2)
	edges := make([]model.Edge, 0, len(types))

	for i, t := range types {
		y := float64(i * 7)

		from := node(t.id+"-from", 4, y, "From", "service")
		to := node(t.id+"-to", 40, y, t.label, "service")

		nodes = append(nodes, from, to)

		edge := model.NewEdge(t.id, t.id+"-from", t.id+"-to")
		edge.WithLabel(t.label).WithMarkerEnd(model.Marker{Type: t.marker})
		edges = append(edges, edge)
	}

	return newStore(opts, nodes, edges)
}

// animatedScene shows an animated edge.
//
// The dash pattern moves along the path, which is what makes an animated edge
// read as a flow.
func animatedScene(opts engine.Options) (*engine.Store, error) {
	animated := model.NewEdge("flow", "source", "sink")
	animated.WithLabel("Animated").WithAnimated(true)

	plain := model.NewEdge("plain", "source", "sink2")
	plain.WithLabel("Plain")

	return newStore(opts,
		[]model.Node{
			node("source", 8, 6, "Source", "service"),
			node("sink", 56, 4, "Sink", "service"),
			node("sink2", 56, 14, "Sink", "service"),
		},
		[]model.Edge{animated, plain},
	)
}

// toolbarsScene shows a node toolbar and an edge toolbar.
//
// A toolbar appears for the selected element, the way Svelte Flow's
// `<NodeToolbar/>` and `<EdgeToolbar/>` do.
func toolbarsScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("one", 10, 8, "Toolbar", "service"),
			node("two", 60, 8, "Second", "service"),
		},
		[]model.Edge{model.NewEdge("one-two", "one", "two")},
	)
}

// sceneToolbars builds the toolbars the toolbar scene shows.
//
// A host supplies them to the renderer; the renderer draws whatever the
// provider returns.
func sceneToolbars() render.ToolbarProvider {
	return func(snapshot engine.Snapshot) []render.Toolbar {
		selection := snapshot.Selection()

		var toolbars []render.Toolbar

		for _, id := range selection.Nodes {
			toolbars = append(toolbars, render.Toolbar{
				NodeID: id,
				Lines:  []string{"Duplicate", "Delete"},
			})
		}

		for _, id := range selection.Edges {
			toolbars = append(toolbars, render.Toolbar{
				EdgeID: id,
				Lines:  []string{"Edit path"},
			})
		}

		return toolbars
	}
}
func exportTextScene(opts engine.Options) (*engine.Store, error) {
	return newStore(opts,
		[]model.Node{
			node("build", 0, 0, "Build", "service"),
			node("deploy", 24, 0, "Deploy", "service"),
		},
		[]model.Edge{model.NewEdge("build-deploy", "build", "deploy")},
	)
}
