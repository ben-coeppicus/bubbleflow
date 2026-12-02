package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// select_test.go — the selection and the rubber band.

// TestAPlainClickReplacesTheSelection checks REQ-INPUT-020.
func TestAPlainClickReplacesTheSelection(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	if err := store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{X: 5, Y: 5}, "A"),
		model.NewNode("b", model.Point{X: 40, Y: 5}, "B"),
	}); err != nil {
		t.Fatal(err)
	}

	store.SetSelection([]string{"a", "b"}, nil)

	// A plain click on "a" leaves only "a" selected.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 6, Y: 5})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 6, Y: 5})

	sel := store.Selection().Nodes
	if len(sel) != 1 || sel[0] != "a" {
		t.Errorf("the selection is %v, want only a", sel)
	}
}

// TestTheSelectionIsOnlyExistingIds checks REQ-STORE-010 and REQ-MODEL-040.
func TestTheSelectionIsOnlyExistingIds(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AddNode(model.NewNode("a", model.Point{}, "A")); err != nil {
		t.Fatal(err)
	}

	store.SetSelection([]string{"a", "ghost"}, []string{"nowhere"})
	sel := store.Selection()
	if len(sel.Nodes) != 1 || sel.Nodes[0] != "a" {
		t.Errorf("the selection is %v, want only a", sel.Nodes)
	}
	if len(sel.Edges) != 0 {
		t.Errorf("the selection is %v, want no edges", sel.Edges)
	}
}

// TestTheNudgeMovesTheWholeSelection checks REQ-KEYS-006.
func TestTheNudgeMovesTheWholeSelection(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{X: 5, Y: 5}, "A"),
		model.NewNode("b", model.Point{X: 20, Y: 5}, "B"),
	}); err != nil {
		t.Fatal(err)
	}

	store.SetSelection([]string{"a", "b"}, nil)

	store.HandleKey(model.KeyEvent{Key: "right"})

	a, _ := store.Node("a")
	b, _ := store.Node("b")
	if a.Position.X != 6 || b.Position.X != 21 {
		t.Errorf("the nodes are at %v and %v, want both moved by one", a.Position, b.Position)
	}

	// A larger nudge moves them further.
	store.HandleKey(model.KeyEvent{Key: "shift+right"})
	a, _ = store.Node("a")
	if a.Position.X != 11 {
		t.Errorf("the node is at %v, want it moved by five", a.Position)
	}
}

// TestTheFocusedNodeMovesWhenNothingIsSelected checks REQ-KEYS-006.
func TestTheFocusedNodeMovesWhenNothingIsSelected(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{model.NewNode("a", model.Point{X: 5, Y: 5}, "A")}); err != nil {
		t.Fatal(err)
	}
	store.SetFocused("a")

	store.HandleKey(model.KeyEvent{Key: "right"})

	a, _ := store.Node("a")
	if a.Position.X != 6 {
		t.Errorf("the focused node is at %v, want it moved by one", a.Position)
	}
}

// TestSelectAllSelectsTheEdgesToo checks REQ-KEYS-008.
func TestSelectAllSelectsTheEdgesToo(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{}, "A"),
		model.NewNode("b", model.Point{}, "B"),
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}

	store.HandleKey(model.KeyEvent{Key: "ctrl+a"})

	sel := store.Selection()
	if len(sel.Nodes) != 2 {
		t.Errorf("the selection has %d nodes, want 2", len(sel.Nodes))
	}
	if len(sel.Edges) != 1 {
		t.Errorf("the selection has %d edges, want 1", len(sel.Edges))
	}
}

func TestSelectAllSelectsEverything(t *testing.T) {
	store := testStore(t)

	store.HandleKey(model.KeyEvent{Key: "ctrl+a"})

	sel := store.Selection()
	if len(sel.Nodes) != 2 {
		t.Errorf("expected 2 selected nodes, got %d", len(sel.Nodes))
	}
}

// TestTheSelectionCanBeExtendedAndReduced checks REQ-STORE-022.
func TestTheSelectionCanBeExtendedAndReduced(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{}, "A"),
		model.NewNode("b", model.Point{}, "B"),
		model.NewNode("c", model.Point{}, "C"),
	}); err != nil {
		t.Fatal(err)
	}

	store.SetSelection([]string{"a"}, nil)
	store.AddSelectedNodes("b")
	if sel := store.Selection().Nodes; len(sel) != 2 {
		t.Errorf("AddSelectedNodes: %v", sel)
	}

	store.UnselectNodesAndEdges([]string{"a"}, nil)
	if sel := store.Selection().Nodes; len(sel) != 1 || sel[0] != "b" {
		t.Errorf("UnselectNodesAndEdges: %v", sel)
	}

	store.ClearSelection()
	store.AddSelectedEdges("nothing")
	if sel := store.Selection().Edges; len(sel) != 0 {
		t.Errorf("AddSelectedEdges added an unknown edge: %v", sel)
	}
}

// TestTheToggleSelectWorksOnEdges checks that an edge can be toggled.
func TestTheToggleSelectWorksOnEdges(t *testing.T) {
	store := eventStore(t)
	store.SetFocused("a-b")

	store.HandleKey(model.KeyEvent{Key: "ctrl+enter"})
	if !store.Selection().HasEdge("a-b") {
		t.Error("the edge should be selected")
	}

	store.HandleKey(model.KeyEvent{Key: "ctrl+enter"})
	if store.Selection().HasEdge("a-b") {
		t.Error("the edge should be deselected")
	}
}

// TestTheSelectionMode checks REQ-INPUT-044.
func TestTheSelectionMode(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.SelectionMode = model.SelectionFull

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	a := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	a.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{a}); err != nil {
		t.Fatal(err)
	}

	// A band that covers only half the node does not select it. The band
	// starts on empty canvas, and the selection modifier starts a rubber
	// band rather than a pan.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 2, Y: 2, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 12, Y: 6, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 12, Y: 6, Mods: model.ModShift})

	if sel := store.Selection().Nodes; len(sel) != 0 {
		t.Errorf("the half-covered node was selected: %v", sel)
	}

	// A band that covers it all does.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 1, Y: 1, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 30, Y: 12, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 30, Y: 12, Mods: model.ModShift})

	if sel := store.Selection().Nodes; len(sel) != 1 {
		t.Errorf("the covered node was not selected: %v", sel)
	}
}

// TestTheRubberBandNeverSelectsAnEdge checks REQ-INPUT-046.
func TestTheRubberBandNeverSelectsAnEdge(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	a := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	a.WithSize(10, 3)
	b := model.NewNode("b", model.Point{X: 40, Y: 5}, "B")
	b.WithSize(10, 3)
	if err := store.SetNodes([]model.Node{a, b}); err != nil {
		t.Fatal(err)
	}
	if err := store.SetEdges([]model.Edge{model.NewEdge("e", "a", "b")}); err != nil {
		t.Fatal(err)
	}

	// A band over the whole graph. The selection modifier starts a rubber
	// band rather than a pan.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 1, Y: 1, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 60, Y: 12, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 60, Y: 12, Mods: model.ModShift})

	if sel := store.Selection().Edges; len(sel) != 0 {
		t.Errorf("the rubber band selected the edges: %v", sel)
	}
	if sel := store.Selection().Nodes; len(sel) != 2 {
		t.Errorf("the rubber band selected %v, want both nodes", sel)
	}
}

func TestShiftDraggingThePaneSelects(t *testing.T) {
	store := testStore(t)

	// Drag across node a with the selection modifier held.
	from := screen(store, model.Point{X: 5, Y: 2})
	to := screen(store, model.Point{X: 35, Y: 12})

	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: from.X, Y: from.Y, Button: model.MouseLeft, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: to.X, Y: to.Y, Mods: model.ModShift})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: to.X, Y: to.Y, Button: model.MouseLeft, Mods: model.ModShift})

	if !store.Selection().HasNode("a") {
		t.Errorf("node a should be selected, got %+v", store.Selection())
	}
}
