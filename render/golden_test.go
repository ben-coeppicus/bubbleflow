package render

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/charmbracelet/x/exp/golden"
)

// The golden tests in this file cover every built-in node type, every
// built-in edge type, both themes, the background patterns and the overlays
// (REQ-QUAL-021).
//
// They are pictures rather than assertions: a picture shows what the frame
// actually looks like, and a diff says exactly what changed.

// goldenStore builds a store with the given nodes and edges.
func goldenStore(t *testing.T, width, height int, nodes []model.Node, edges []model.Edge) *engine.Store {
	t.Helper()

	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(width, height)

	if err := store.SetNodes(nodes); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}
	if edges != nil {
		if err := store.SetEdges(edges); err != nil {
			t.Fatalf("SetEdges: %v", err)
		}
	}

	return store
}

// goldenNode builds a node with a declared size.
func goldenNode(id, nodeType string, x, y float64, label string) model.Node {
	n := model.NewNode(id, model.Point{X: x, Y: y}, label)
	n.Type = nodeType
	n.WithSize(16, 3)
	return n
}

// TestGoldenNodeTypes has a golden for every built-in node type.
func TestGoldenNodeTypes(t *testing.T) {
	for _, nodeType := range []string{
		model.NodeTypeDefault,
		model.NodeTypeInput,
		model.NodeTypeOutput,
		model.GroupType,
	} {
		t.Run(nodeType, func(t *testing.T) {
			store := goldenStore(t, 40, 10, []model.Node{
				goldenNode("a", nodeType, 2, 2, "Node"),
			}, nil)

			r := New(Options{})
			frame := r.Render(store.Snapshot(), 40, 10)

			golden.RequireEqual(t, []byte(frame.String()))
		})
	}
}

// TestGoldenEdgeTypes has a golden for every built-in edge type.
func TestGoldenEdgeTypes(t *testing.T) {
	for _, edgeType := range []string{
		model.EdgeTypeDefault,
		model.EdgeTypeStraight,
		model.EdgeTypeStep,
		model.EdgeTypeSmoothStep,
		model.EdgeTypeBezier,
	} {
		t.Run(edgeType, func(t *testing.T) {
			store := goldenStore(t, 60, 12, []model.Node{
				goldenNode("from", model.NodeTypeDefault, 2, 4, "From"),
				goldenNode("to", model.NodeTypeDefault, 40, 4, "To"),
			}, []model.Edge{
				{ID: "e", Source: "from", Target: "to", Type: edgeType},
			})

			r := New(Options{})
			frame := r.Render(store.Snapshot(), 60, 12)

			golden.RequireEqual(t, []byte(frame.String()))
		})
	}
}

// TestGoldenThemes has a golden for each theme.
func TestGoldenThemes(t *testing.T) {
	for name, theme := range map[string]Theme{
		"dark":  DefaultDarkTheme(),
		"light": DefaultLightTheme(),
	} {
		t.Run(name, func(t *testing.T) {
			store := goldenStore(t, 40, 10, []model.Node{
				goldenNode("a", model.NodeTypeDefault, 2, 2, "Node"),
			}, nil)

			r := New(Options{Theme: theme})
			frame := r.Render(store.Snapshot(), 40, 10)

			golden.RequireEqual(t, []byte(frame.String()))
		})
	}
}

// TestGoldenBackgrounds has a golden for every background pattern.
func TestGoldenBackgrounds(t *testing.T) {
	for name, variant := range map[string]engine.BackgroundVariant{
		"dots":  engine.BackgroundDots,
		"lines": engine.BackgroundLines,
		"cross": engine.BackgroundCross,
	} {
		t.Run(name, func(t *testing.T) {
			opts := engine.DefaultOptions()
			opts.Chrome.Background.Variant = variant
			opts.Chrome.Background.Gap = 3

			store, err := engine.NewStore(opts)
			if err != nil {
				t.Fatalf("NewStore: %v", err)
			}
			store.SetSize(40, 10)

			r := New(Options{})
			frame := r.Render(store.Snapshot(), 40, 10)

			golden.RequireEqual(t, []byte(frame.String()))
		})
	}
}

// TestGoldenOverlays has a golden for every overlay: the selection rectangle,
// the connection line and the chrome.
func TestGoldenOverlays(t *testing.T) {
	t.Run("selection", func(t *testing.T) {
		store := goldenStore(t, 40, 10, []model.Node{
			goldenNode("a", model.NodeTypeDefault, 2, 2, "Node"),
			goldenNode("b", model.NodeTypeDefault, 25, 5, "Other"),
		}, nil)

		// Start a rubber-band selection over the second node.
		store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 22, Y: 4})
		store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 44, Y: 9})

		r := New(Options{})
		frame := r.Render(store.Snapshot(), 40, 10)

		golden.RequireEqual(t, []byte(frame.String()))
	})

	t.Run("connection", func(t *testing.T) {
		store := goldenStore(t, 40, 10, []model.Node{
			goldenNode("a", model.NodeTypeDefault, 2, 2, "Node"),
			goldenNode("b", model.NodeTypeDefault, 25, 5, "Other"),
		}, nil)

		// Start a connection from the source handle of the first node.
		node, _ := store.Node("a")
		handle, _ := node.FindHandle("", model.HandleSource)
		from := store.Viewport().Project(node.HandlePosition(handle))

		store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: from.X, Y: from.Y})
		store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 20, Y: 6})

		r := New(Options{})
		frame := r.Render(store.Snapshot(), 40, 10)

		golden.RequireEqual(t, []byte(frame.String()))
	})

	t.Run("chrome", func(t *testing.T) {
		opts := engine.DefaultOptions()
		opts.Chrome.Controls.Enabled = true

		store, err := engine.NewStore(opts)
		if err != nil {
			t.Fatalf("NewStore: %v", err)
		}
		store.SetSize(40, 10)

		r := New(Options{})
		frame := r.Render(store.Snapshot(), 40, 10)

		golden.RequireEqual(t, []byte(frame.String()))
	})
}

// TestGoldenMarkers has a golden for every marker type.
func TestGoldenMarkers(t *testing.T) {
	for name, marker := range map[string]model.MarkerType{
		"none":        model.MarkerNone,
		"arrow":       model.MarkerArrow,
		"arrowClosed": model.MarkerArrowClosed,
		"circle":      model.MarkerCircle,
		"square":      model.MarkerSquare,
		"diamond":     model.MarkerDiamond,
	} {
		t.Run(name, func(t *testing.T) {
			store := goldenStore(t, 60, 12, []model.Node{
				goldenNode("from", model.NodeTypeDefault, 2, 4, "From"),
				goldenNode("to", model.NodeTypeDefault, 40, 4, "To"),
			}, []model.Edge{
				{
					ID: "e", Source: "from", Target: "to",
					MarkerEnd: &model.Marker{Type: marker},
				},
			})

			r := New(Options{})
			frame := r.Render(store.Snapshot(), 60, 12)

			golden.RequireEqual(t, []byte(frame.String()))
		})
	}
}

// TestGoldenGlyphSets has a golden for every glyph set.
func TestGoldenGlyphSets(t *testing.T) {
	for name, set := range map[string]engine.GlyphSet{
		"unicode":  engine.GlyphSetUnicode,
		"ascii":    engine.GlyphSetASCII,
		"nerdFont": engine.GlyphSetNerdFont,
	} {
		t.Run(name, func(t *testing.T) {
			store := goldenStore(t, 40, 10, []model.Node{
				goldenNode("a", model.NodeTypeDefault, 2, 2, "Node"),
			}, nil)

			r := New(Options{GlyphSet: set})
			frame := r.Render(store.Snapshot(), 40, 10)

			golden.RequireEqual(t, []byte(frame.String()))
		})
	}
}

// TestGoldenDegradedMode has a golden for the zoomed-out view, where the
// text is not drawn (REQ-RENDER-070, REQ-RENDER-071).
func TestGoldenDegradedMode(t *testing.T) {
	store := goldenStore(t, 40, 10, []model.Node{
		goldenNode("a", model.NodeTypeDefault, 2, 2, "Node"),
	}, nil)

	store.SetViewport(model.Viewport{Zoom: 0.4})

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 40, 10)

	golden.RequireEqual(t, []byte(frame.String()))
}
