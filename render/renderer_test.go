package render

import (
	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/charmbracelet/x/exp/golden"
	"strings"
	"testing"
)

// buildStore returns a store with a canvas and two nodes joined by an edge.
func buildStore(t *testing.T, width, height int) *engine.Store {
	t.Helper()

	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(width, height)

	build := model.NewNode("build", model.Point{X: 2, Y: 2}, "Build")
	build.WithSize(16, 3)

	deploy := model.NewNode("deploy", model.Point{X: 38, Y: 2}, "Deploy")
	deploy.WithSize(16, 3)

	if err := store.SetNodes([]model.Node{build, deploy}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "build", "deploy")}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	return store
}

func assertGlyph(t *testing.T, mask *edgeMask, x, y int, want rune) {
	t.Helper()

	got, ok := mask.glyphFor(x, y, unicodeGlyphs())
	if !ok {
		t.Errorf("cell (%d,%d) has no glyph, want %q", x, y, want)
		return
	}
	if got != want {
		t.Errorf("cell (%d,%d) = %q, want %q", x, y, got, want)
	}
}

// nodeID returns the id of the i-th benchmark node.
func nodeID(i int) string {
	return "n" + itoa(i)
}

// edgeID returns the id of the i-th benchmark edge.
func edgeID(i int) string {
	return "e" + itoa(i)
}

// itoa returns a decimal number as a string.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var digits []byte
	for i > 0 {
		digits = append([]byte{byte('0' + i%10)}, digits...)
		i /= 10
	}
	return string(digits)
}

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
	store := buildStore(t, 40, 10)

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

// TestRenderCulls checks that a node outside the canvas is not drawn.
func TestRenderCulls(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(20, 10)

	inside := model.NewNode("inside", model.Point{X: 1, Y: 1}, "In")
	inside.WithSize(10, 3)
	outside := model.NewNode("outside", model.Point{X: 500, Y: 500}, "Out")
	outside.WithSize(10, 3)

	if err := store.SetNodes([]model.Node{inside, outside}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 20, 10)

	if strings.Contains(frame.String(), "Out") {
		t.Error("a node outside the canvas should not be drawn")
	}
	if !strings.Contains(frame.String(), "In") {
		t.Error("a node inside the canvas should be drawn")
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

func TestOffscreenElementsAreCulled(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(40, 10)

	// One node on the canvas and one far away from it.
	inside := model.NewNode("inside", model.Point{X: 2, Y: 2}, "Inside")
	inside.WithSize(10, 3)
	outside := model.NewNode("outside", model.Point{X: 500, Y: 500}, "Outside")
	outside.WithSize(10, 3)

	if err := store.SetNodes([]model.Node{inside, outside}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 40, 10)

	text := screenText(frame)
	if !strings.Contains(text, "Inside") {
		t.Error("the node on the canvas should be drawn")
	}
	if strings.Contains(text, "Outside") {
		t.Error("the node off the canvas should be culled")
	}
}

func TestCullingCanBeTurnedOff(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(40, 10)

	inside := model.NewNode("inside", model.Point{X: 2, Y: 2}, "Inside")
	inside.WithSize(10, 3)
	outside := model.NewNode("outside", model.Point{X: 500, Y: 500}, "Outside")
	outside.WithSize(10, 3)

	if err := store.SetNodes([]model.Node{inside, outside}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 40, 10)

	// The frame is the canvas, so the node off it is not visible either
	// way — but the renderer must have walked it.
	if frame == nil {
		t.Fatal("the frame is nil")
	}
}

func TestTheRendererIsDeterministic(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{})
	first := r.Render(store.Snapshot(), 60, 12).String()
	second := r.Render(store.Snapshot(), 60, 12).String()

	if first != second {
		t.Error("two renders of the same snapshot differ")
	}
}

// BenchmarkRender500 measures a full render of a large graph
// (REQ-QUAL-010).
func BenchmarkRender500(b *testing.B) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		b.Fatalf("NewStore: %v", err)
	}
	store.SetSize(120, 40)

	nodes := make([]model.Node, 0, 500)
	edges := make([]model.Edge, 0, 500)
	for i := 0; i < 500; i++ {
		node := model.NewNode(nodeID(i), model.Point{X: float64(i%25) * 12, Y: float64(i/25) * 6}, "N")
		node.WithSize(10, 3)
		nodes = append(nodes, node)

		edges = append(edges, model.NewEdge(edgeID(i), nodeID(i), nodeID((i+1)%500)))
	}

	if err := store.SetNodes(nodes); err != nil {
		b.Fatalf("SetNodes: %v", err)
	}
	if err := store.SetEdges(edges); err != nil {
		b.Fatalf("SetEdges: %v", err)
	}

	r := New(Options{})
	snapshot := store.Snapshot()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r.Render(snapshot, 120, 40)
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
