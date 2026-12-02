package render

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
)

// The tests in this file cover the parts of the renderer's surface that the
// picture tests do not reach: the registries, the panels, the toolbars and
// the glyph sets.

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

func TestTheStaticPanelIsAPanel(t *testing.T) {
	panel := NewStaticPanel("mine", engine.PanelTopLeft, []string{"hello"})

	if panel.ID() != "mine" {
		t.Errorf("the panel's id is %q", panel.ID())
	}
	if panel.Position() != engine.PanelTopLeft {
		t.Errorf("the panel's position is %v", panel.Position())
	}
	if lines := panel.Lines(engine.Snapshot{}); len(lines) != 1 || lines[0] != "hello" {
		t.Errorf("the panel's lines are %v", lines)
	}
}

func TestThePanelsAreDrawn(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	r := New(Options{})
	r.SetPanels([]PanelContent{
		NewStaticPanel("mine", engine.PanelTopLeft, []string{"HELLO"}),
	})

	frame := r.Render(store.Snapshot(), 60, 20)

	if !strings.Contains(screenText(frame), "HELLO") {
		t.Error("the panel should be drawn")
	}

	panels := r.Panels()
	if len(panels) != 1 {
		t.Errorf("the renderer has %d panels, want 1", len(panels))
	}
}

func TestTheToolbarsAreDrawn(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{})
	r.SetToolbars(func(snapshot engine.Snapshot) []Toolbar {
		return []Toolbar{
			{ID: "toolbar:build", NodeID: "build", Lines: []string{"TOOL"}},
		}
	})

	frame := r.Render(store.Snapshot(), 60, 12)

	if !strings.Contains(screenText(frame), "TOOL") {
		t.Error("the toolbar should be drawn")
	}
}

func TestTheEdgeLabelIsDrawn(t *testing.T) {
	store := buildStore(t, 60, 12)

	edge := model.NewEdge("e", "build", "deploy")
	edge.Label = "yes"
	if err := store.SetEdges([]model.Edge{edge}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 12)

	if !strings.Contains(screenText(frame), "yes") {
		t.Error("the edge's label should be drawn")
	}
}

func TestTheLightThemeIsUsable(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{Theme: DefaultLightTheme()})
	frame := r.Render(store.Snapshot(), 60, 12)

	if !strings.Contains(frame.String(), "Build") {
		t.Error("the graph should be drawn in the light theme")
	}
}

func TestTheAsciiGlyphSetIsUsed(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{GlyphSet: engine.GlyphSetASCII})
	frame := r.Render(store.Snapshot(), 60, 12)

	text := screenText(frame)
	if strings.Contains(text, "╭") {
		t.Error("the ASCII set should not draw box-drawing characters")
	}
	if !strings.Contains(text, "+") {
		t.Error("the ASCII set should draw its own corners")
	}
}

func TestTheNerdFontGlyphSetIsUsed(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{GlyphSet: engine.GlyphSetNerdFont})
	frame := r.Render(store.Snapshot(), 60, 12)

	if frame == nil {
		t.Fatal("the frame is nil")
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

func TestTheThemeStylesAreConverted(t *testing.T) {
	theme := DefaultDarkTheme()

	converted := styleOf(theme.Edge)
	if converted.Fg == nil && converted.Bg == nil {
		t.Error("the edge's style should have been converted")
	}
}
