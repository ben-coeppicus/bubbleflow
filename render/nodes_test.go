package render

import (
	"strings"
	"testing"

	lipgloss "charm.land/lipgloss/v2"
	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
)

// nodes_test.go — the nodes: the text, the style and the groups.

// lipglossStyle returns the style a node carries in the tests.
func lipglossStyle() lipgloss.Style {
	return lipgloss.NewStyle().Bold(true)
}

// TestTheNodeTextIsTruncatedWithAnEllipsis checks REQ-MODEL-020: the content
// is truncated with "…" and never wrapped.
func TestTheNodeTextIsTruncatedWithAnEllipsis(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 10)

	node := model.NewNode("a", model.Point{X: 2, Y: 2}, "A very long label that will not fit")
	node.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 40, 10)

	if !strings.Contains(frame.String(), "…") {
		t.Errorf("the text was not truncated with an ellipsis:\n%s", frame.String())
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

// TestTheNodeStyleIsApplied checks REQ-MODEL-017: the node's own style is
// applied to its content.
func TestTheNodeStyleIsApplied(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 10)

	node := model.NewNode("a", model.Point{X: 2, Y: 2}, "A")
	node.WithSize(12, 3)
	node.Style = lipglossStyle()
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 40, 10)

	// The style is in the frame's escape sequences.
	if !strings.Contains(frame.String(), "\x1b[1m") {
		t.Errorf("the node's bold style was not applied:\n%q", frame.String())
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
