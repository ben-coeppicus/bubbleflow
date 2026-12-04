package render

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/charmbracelet/x/exp/golden"
)

// renderer_test.go — the renderer: the frame, the registry and the warnings.

func TestRenderBasic(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 12)

	golden.RequireEqual(t, []byte(frame.String()))
}

func TestRenderEdgeTypes(t *testing.T) {
	for _, edgeType := range []string{"straight", "step", "smoothstep"} {
		t.Run(edgeType, func(t *testing.T) {
			store := buildStore(t, 60, 12)
			if err := store.SetEdges([]model.Edge{
				{ID: "e", Source: "build", Target: "deploy", Type: edgeType},
			}); err != nil {
				t.Fatalf("SetEdges: %v", err)
			}

			r := New(Options{})
			frame := r.Render(store.Snapshot(), 60, 12)

			golden.RequireEqual(t, []byte(frame.String()))
		})
	}
}

// TestRenderDefaultEdgeIsOrthogonal checks that an edge with no type is drawn
// as straight runs joined by ninety-degree corners, with no diagonal glyph
// anywhere on the path.
func TestRenderDefaultEdgeIsOrthogonal(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(60, 20)

	// The target is above and to the right of the source, so the path has to
	// turn at least once.
	build := model.NewNode("build", model.Point{X: 2, Y: 10}, "Build")
	build.WithSize(12, 3)

	deploy := model.NewNode("deploy", model.Point{X: 30, Y: 2}, "Deploy")
	deploy.WithSize(12, 3)

	if err := store.SetNodes([]model.Node{build, deploy}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "build", "deploy")}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	for _, diagonal := range []rune{'╲', '╱'} {
		if strings.ContainsRune(frame.String(), diagonal) {
			t.Errorf("the default edge drew a %q:\n%s", diagonal, frame.String())
		}
	}

	// A corner glyph is the proof that the path turned.
	corner := false
	for _, r := range frame.String() {
		if r == '┌' || r == '┐' || r == '└' || r == '┘' {
			corner = true
			break
		}
	}
	if !corner {
		t.Errorf("the default edge did not turn:\n%s", frame.String())
	}
}

func TestRenderSelected(t *testing.T) {
	store := buildStore(t, 60, 12)
	store.SetSelection([]string{"build"}, nil)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 12)

	golden.RequireEqual(t, []byte(frame.String()))
}

func TestRenderBackground(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 10)

	build := model.NewNode("build", model.Point{X: 2, Y: 2}, "Build")
	build.WithSize(16, 3)
	if err := store.SetNodes([]model.Node{build}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{Background: BackgroundOptions{Variant: BackgroundDots, Gap: 3}})
	frame := r.Render(store.Snapshot(), 40, 10)

	golden.RequireEqual(t, []byte(frame.String()))
}

func TestRenderASCII(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{GlyphSet: GlyphSetASCII})
	frame := r.Render(store.Snapshot(), 60, 12)

	golden.RequireEqual(t, []byte(frame.String()))
}

// TestTheEdgePathsAreCached checks REQ-RENDER-081.
//
// The path is computed in flow space, so panning the viewport must not
// re-sample it: the cache serves the second frame.
func TestTheEdgePathsAreCached(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{})
	r.Render(store.Snapshot(), 60, 12)

	if r.paths.misses != 1 {
		t.Fatalf("the first frame sampled %d paths, want 1", r.paths.misses)
	}

	// A pan moves the viewport but not the graph, so the path is still
	// valid.
	store.PanBy(4, 0)
	r.Render(store.Snapshot(), 60, 12)

	if r.paths.misses != 1 {
		t.Errorf("the pan re-sampled the path: %d misses, want 1", r.paths.misses)
	}
	if r.paths.hits != 1 {
		t.Errorf("the pan did not use the cache: %d hits, want 1", r.paths.hits)
	}
}

// TestTheEdgePathsAreResampledWhenTheEdgeMoves checks REQ-RENDER-081.
//
// The cache is keyed by the edge's endpoints, so a node that moves
// invalidates the path.
func TestTheEdgePathsAreResampledWhenTheEdgeMoves(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{})
	r.Render(store.Snapshot(), 60, 12)

	if err := store.UpdateNode("deploy", func(n *model.Node) {
		n.Position = model.Point{X: 40, Y: 6}
	}); err != nil {
		t.Fatalf("UpdateNode: %v", err)
	}
	r.Render(store.Snapshot(), 60, 12)

	if r.paths.misses != 2 {
		t.Errorf("the moved edge was not re-sampled: %d misses, want 2", r.paths.misses)
	}
}

// TestTheRemovedEdgesLeaveTheCache checks REQ-RENDER-081.
//
// The cache is keyed by the edge's id, so an edge that is removed must not
// stay in it for ever.
func TestTheRemovedEdgesLeaveTheCache(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{})
	r.Render(store.Snapshot(), 60, 12)

	if len(r.paths.entries) != 1 {
		t.Fatalf("the cache holds %d paths, want 1", len(r.paths.entries))
	}

	if err := store.RemoveEdge("e"); err != nil {
		t.Fatalf("RemoveEdge: %v", err)
	}
	r.Render(store.Snapshot(), 60, 12)

	if len(r.paths.entries) != 0 {
		t.Errorf("the cache holds %d paths, want none", len(r.paths.entries))
	}
}

// TestEdgeMask checks the direction masks that decide which glyph a cell gets.
//
// This is the fiddly part of rasterising an edge, so it is tested directly
// rather than only through the pictures.
func TestEdgeMask(t *testing.T) {
	g := unicodeGlyphs()

	t.Run("a horizontal run", func(t *testing.T) {
		mask := newEdgeMask()
		mask.walkSegment(model.Point{X: 0, Y: 0}, model.Point{X: 4, Y: 0})

		assertGlyph(t, mask, 0, 0, '─')
		assertGlyph(t, mask, 2, 0, '─')
		assertGlyph(t, mask, 4, 0, '─')
	})

	t.Run("a vertical run", func(t *testing.T) {
		mask := newEdgeMask()
		mask.walkSegment(model.Point{X: 0, Y: 0}, model.Point{X: 0, Y: 4})

		assertGlyph(t, mask, 0, 0, '│')
		assertGlyph(t, mask, 0, 2, '│')
		assertGlyph(t, mask, 0, 4, '│')
	})

	t.Run("a corner", func(t *testing.T) {
		mask := newEdgeMask()
		mask.walkSegment(model.Point{X: 0, Y: 0}, model.Point{X: 4, Y: 0})
		mask.walkSegment(model.Point{X: 4, Y: 0}, model.Point{X: 4, Y: 4})

		// The corner arrives from the west and leaves to the south.
		assertGlyph(t, mask, 4, 0, '┐')
	})

	t.Run("the other corner", func(t *testing.T) {
		mask := newEdgeMask()
		mask.walkSegment(model.Point{X: 4, Y: 0}, model.Point{X: 4, Y: 4})
		mask.walkSegment(model.Point{X: 4, Y: 4}, model.Point{X: 0, Y: 4})

		// Arrives from the north, leaves to the west.
		assertGlyph(t, mask, 4, 4, '┘')
	})

	t.Run("a diagonal", func(t *testing.T) {
		mask := newEdgeMask()
		mask.walkSegment(model.Point{X: 0, Y: 0}, model.Point{X: 4, Y: 4})

		assertGlyph(t, mask, 0, 0, '╲')
		assertGlyph(t, mask, 2, 2, '╲')
		assertGlyph(t, mask, 4, 4, '╲')
	})

	t.Run("an empty cell has no glyph", func(t *testing.T) {
		mask := newEdgeMask()
		mask.walkSegment(model.Point{X: 0, Y: 0}, model.Point{X: 4, Y: 0})

		if _, ok := mask.glyphFor(0, 5, g); ok {
			t.Error("a cell the line does not touch should have no glyph")
		}
	})
}

// TestRenderIsPure checks that rendering the same snapshot twice gives the
// same output.
func TestRenderIsPure(t *testing.T) {
	store := buildStore(t, 60, 12)
	r := New(Options{})

	first := r.Render(store.Snapshot(), 60, 12).String()
	second := r.Render(store.Snapshot(), 60, 12).String()

	if first != second {
		t.Error("two renders of the same snapshot should be identical")
	}
}

func TestTheNodeRegistryIsListed(t *testing.T) {
	r := New(Options{})

	r.RegisterNodeType("service", func(ctx NodeRenderContext) NodeRenderResult {
		return NodeRenderResult{Lines: []string{ctx.Node.Label}}
	})
	r.RegisterEdgeType("custom", func(ctx EdgeRenderContext) EdgeGeometry {
		return EdgeGeometry{Points: ctx.Path.Points, LabelPos: ctx.Path.LabelPos}
	})

	types := r.NodeTypes()
	if len(types) != 1 || types[0] != "service" {
		t.Errorf("the node types are %v, want the service", types)
	}

	edges := r.EdgeTypes()
	if len(edges) != 1 || edges[0] != "custom" {
		t.Errorf("the edge types are %v, want the custom one", edges)
	}

	// Registering nil removes the renderer.
	r.RegisterNodeType("service", nil)
	if len(r.NodeTypes()) != 0 {
		t.Error("the node type should have been removed")
	}
}

func TestTheNodeTypesAreDescribed(t *testing.T) {
	r := New(Options{})

	r.DescribeNodeType("service", "Service", "a unit of work")

	name, description := r.NodeTypeInfo("service")
	if name != "Service" || description != "a unit of work" {
		t.Errorf("the type is %q / %q", name, description)
	}

	name, description = r.NodeTypeInfo("nope")
	if name != "" || description != "" {
		t.Errorf("an unknown type is %q / %q", name, description)
	}
}

func TestANodeRendererMayDrawWithoutAFrame(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	node := model.NewNode("a", model.Point{X: 2, Y: 2}, "A")
	node.WithType("free")
	node.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	r := New(Options{})
	r.RegisterNodeType("free", func(ctx NodeRenderContext) NodeRenderResult {
		return NodeRenderResult{Lines: []string{"FREE"}, NoFrame: true}
	})

	frame := r.Render(store.Snapshot(), 60, 20)

	text := screenText(frame)
	if !strings.Contains(text, "FREE") {
		t.Error("the node's content should be drawn")
	}
	if strings.Contains(text, "╭") {
		t.Error("the node should not have a frame")
	}
}

func TestTheCanvasIsExposed(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 12)

	if frame.Canvas() == nil {
		t.Error("the canvas is nil")
	}
	if frame.Width() != 60 || frame.Height() != 12 {
		t.Errorf("the frame is %dx%d, want 60x12", frame.Width(), frame.Height())
	}
}

// TestTheWarningHookIsOptIn checks REQ-RENDER-023: a renderer with no hook
// says nothing.
func TestTheWarningHookIsOptIn(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(60, 12)

	node := model.NewNode("a", model.Point{X: 2, Y: 2}, "A")
	node.Type = "no-such-type"
	node.WithSize(12, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	// No hook: no panic, no output.
	r := New(Options{})
	r.Render(store.Snapshot(), 60, 12)
}

// TestTheRegisteredEdgeTypeIsReported checks REQ-MODEL-031: an unregistered
// edge type is reported once through the opt-in warning hook.
func TestTheRegisteredEdgeTypeIsReported(t *testing.T) {
	var warnings []string

	r := New(Options{Warn: func(format string, args ...any) {
		warnings = append(warnings, format)
	}})

	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(60, 12)

	from := model.NewNode("from", model.Point{X: 2, Y: 4}, "From")
	from.WithSize(10, 3)
	to := model.NewNode("to", model.Point{X: 40, Y: 4}, "To")
	to.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{from, to}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{
		{ID: "e", Source: "from", Target: "to", Type: "no-such-type"},
	}); err != nil {
		t.Fatal(err)
	}

	r.Render(store.Snapshot(), 60, 12)
	r.Render(store.Snapshot(), 60, 12)

	if len(warnings) != 1 {
		t.Errorf("the edge type was reported %d times, want 1: %v", len(warnings), warnings)
	}
}

func TestAnUnregisteredTypeIsReportedOnce(t *testing.T) {
	warnings := 0

	r := New(Options{
		Warn: func(format string, args ...any) {
			warnings++
		},
	})

	store := buildStore(t, 60, 12)

	first := model.NewNode("a", model.Point{X: 2, Y: 2}, "A")
	first.WithType("service")
	second := model.NewNode("b", model.Point{X: 30, Y: 2}, "B")
	second.WithType("service")

	if err := store.SetNodes([]model.Node{first, second}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	r.Render(store.Snapshot(), 60, 12)
	r.Render(store.Snapshot(), 60, 12)

	if warnings != 1 {
		t.Errorf("the type was reported %d times, want 1", warnings)
	}
}
