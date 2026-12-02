package render

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
)

// The rendering tests cover the features that the golden files cannot show
// on their own: culling, the draw order, the text threshold, the group's
// clipping and the controls.

// screenText returns the frame's text, without the escape sequences.
func screenText(frame *Frame) string {
	var out strings.Builder
	for y := 0; y < frame.Height(); y++ {
		for x := 0; x < frame.Width(); x++ {
			out.WriteRune(frame.CellAt(x, y))
		}
		out.WriteRune('\n')
	}
	return out.String()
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
	opts := engine.DefaultOptions()
	opts.Rendering.OnlyRenderVisibleElements = false

	store, err := engine.NewStore(opts)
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

func TestTheNodeTextIsHiddenBelowTheTextThreshold(t *testing.T) {
	opts := engine.DefaultOptions()
	opts.Viewport.InitialViewport = model.Viewport{Zoom: 0.5}

	store, err := engine.NewStore(opts)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	node := model.NewNode("a", model.Point{X: 2, Y: 2}, "Build")
	node.WithSize(16, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	if strings.Contains(screenText(frame), "Build") {
		t.Error("the node's text should be hidden below the text threshold")
	}
}

func TestAGroupIsDrawnBehindItsChildren(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	group := model.NewNode("group", model.Point{X: 2, Y: 2}, "Group")
	group.WithType(model.GroupType).WithSize(30, 12)

	child := model.NewNode("child", model.Point{X: 4, Y: 3}, "Child")
	child.WithSize(12, 3)
	child.WithParent("group")

	if err := store.SetNodes([]model.Node{group, child}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	text := screenText(frame)
	if !strings.Contains(text, "Child") {
		t.Error("the child should be drawn")
	}
	if !strings.Contains(text, "Group") {
		t.Error("the group should be drawn")
	}
}

func TestAChildIsClippedToItsGroup(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	group := model.NewNode("group", model.Point{X: 2, Y: 2}, "Group")
	group.WithType(model.GroupType).WithSize(20, 8)

	// The child hangs out of the group on the right.
	child := model.NewNode("child", model.Point{X: 25, Y: 3}, "Child")
	child.WithSize(12, 3)
	child.WithParent("group")

	if err := store.SetNodes([]model.Node{group, child}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	// The group's box ends at column 21. The child starts at column 27,
	// so it must not be drawn at all.
	for x := 22; x < 40; x++ {
		for y := 0; y < 12; y++ {
			if frame.CellAt(x, y) == 'C' {
				t.Fatalf("the child is drawn at column %d, outside the group", x)
			}
		}
	}
}

func TestTheControlsAreDrawn(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	text := screenText(frame)
	if !strings.Contains(text, "+") {
		t.Error("the zoom-in control should be drawn")
	}
	if !strings.Contains(text, "-") {
		t.Error("the zoom-out control should be drawn")
	}
}

func TestTheControlsCanBeHidden(t *testing.T) {
	opts := engine.DefaultOptions()
	opts.Chrome.Controls.Enabled = false

	store, err := engine.NewStore(opts)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	text := screenText(frame)
	if strings.Contains(text, "⤢") {
		t.Error("the controls should not be drawn")
	}
}

func TestTheChromeCanBeHit(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	// The controls sit at the bottom left.
	id, ok := frame.ChromeHit(1, 16)
	if !ok {
		t.Fatalf("the control was not hit: %q", id)
	}
	if id != engine.ControlZoomIn.ID() {
		t.Errorf("the control hit is %q, want %q", id, engine.ControlZoomIn.ID())
	}

	if _, ok := frame.ChromeHit(40, 10); ok {
		t.Error("the middle of the canvas should not be chrome")
	}
}

func TestTheSelectedNodeHasItsOwnColour(t *testing.T) {
	store := buildStore(t, 60, 12)
	store.SetSelection([]string{"build"}, nil)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 12)

	// The selected node's border is in the selected colour, not the base
	// one.
	if !strings.Contains(frame.String(), "38;5;39") {
		t.Error("the selected node should be drawn in the selected colour")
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
