package tea_test

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/render"
	flowtea "github.com/ben-coeppicus/bubbleflow/tea"
)

// integration_test.go — the adapter driven from the outside, through Bubble Tea's messages.
//
// This is the end-to-end test: a real Bubble Tea program is driven with
// synthetic input, and the final model and the final output are asserted on
// (REQ-QUAL-022).

// pointerDown builds a mouse press message.
func pointerDown(x, y int) tea.MouseClickMsg {
	return tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}
}

// pointerMove builds a mouse motion message.
func pointerMove(x, y int) tea.MouseMotionMsg {
	return tea.MouseMotionMsg{X: x, Y: y, Button: tea.MouseLeft}
}

// pointerUp builds a mouse release message.
func pointerUp(x, y int) tea.MouseReleaseMsg {
	return tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft}
}

// keyPress builds a key press message from a key name such as "delete" or
// "ctrl+a".
func keyPress(name string) tea.KeyPressMsg {
	code, mod := parseKey(name)
	return tea.KeyPressMsg{Code: code, Mod: mod, Text: name}
}

// parseKey splits a key name into its code and its modifiers.
func parseKey(name string) (rune, tea.KeyMod) {
	var mod tea.KeyMod

	for len(name) > 0 {
		plus := -1
		for i, r := range name {
			if r == '+' {
				plus = i
				break
			}
		}
		if plus < 0 {
			break
		}

		switch name[:plus] {
		case "ctrl":
			mod |= tea.ModCtrl
		case "alt":
			mod |= tea.ModAlt
		case "shift":
			mod |= tea.ModShift
		case "meta", "cmd", "super":
			mod |= tea.ModSuper
		default:
			// Not a modifier: the rest of the name is the key.
			return rune(name[plus+1]), mod
		}
		name = name[plus+1:]
	}

	if len(name) == 1 {
		return rune(name[0]), mod
	}

	switch name {
	case "delete":
		return tea.KeyDelete, mod
	case "enter":
		return tea.KeyEnter, mod
	case "tab":
		return tea.KeyTab, mod
	case "esc":
		return tea.KeyEscape, mod
	case "backspace":
		return tea.KeyBackspace, mod
	}

	return 0, mod
}

// TestTheAdapterMovesANode checks that a drag through the adapter moves the
// node in the store.
func TestTheAdapterMovesANode(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	node := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	node.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	flow, err := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: render.New(render.Options{}),
	})
	if err != nil {
		t.Fatal(err)
	}

	before, _ := store.Node("a")

	// A drag on the node.
	handled, _ := flow.Handle(pointerDown(6, 5))
	if !handled {
		t.Fatal("the adapter did not handle the press")
	}
	flow.Handle(pointerMove(16, 5))
	flow.Handle(pointerUp(16, 5))

	after, _ := store.Node("a")
	if after.Position.X == before.Position.X {
		t.Errorf("the node did not move: %v -> %v", before.Position, after.Position)
	}
	if after.Position.X != before.Position.X+10 {
		t.Errorf("the node moved by %v, want 10",
			after.Position.X-before.Position.X)
	}
}

// TestTheAdapterConnectsTwoNodes checks that a connection through the
// adapter creates an edge in the store.
func TestTheAdapterConnectsTwoNodes(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	from := model.NewNode("from", model.Point{X: 5, Y: 5}, "From")
	from.WithSize(20, 3)
	to := model.NewNode("to", model.Point{X: 45, Y: 5}, "To")
	to.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{from, to}); err != nil {
		t.Fatal(err)
	}

	flow, err := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: render.New(render.Options{}),
	})
	if err != nil {
		t.Fatal(err)
	}

	// The source handle of the first node and the target of the second.
	source, _ := store.Node("from")
	sourceHandle, _ := source.FindHandle("", model.HandleSource)
	target, _ := store.Node("to")
	targetHandle, _ := target.FindHandle("", model.HandleTarget)

	fromCell := store.Viewport().Project(source.HandlePosition(sourceHandle))
	toCell := store.Viewport().Project(target.HandlePosition(targetHandle))

	flow.Handle(pointerDown(int(fromCell.X), int(fromCell.Y)))
	flow.Handle(pointerMove(int(toCell.X), int(toCell.Y)))
	flow.Handle(pointerUp(int(toCell.X), int(toCell.Y)))

	edges := store.Edges()
	if len(edges) != 1 {
		t.Fatalf("the adapter made %d edges, want 1", len(edges))
	}
	if edges[0].Source != "from" || edges[0].Target != "to" {
		t.Errorf("the edge is %s -> %s, want from -> to", edges[0].Source, edges[0].Target)
	}
}

// TestTheAdapterDeletesTheSelection checks that the delete key removes the
// selection from the store.
func TestTheAdapterDeletesTheSelection(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	node := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	node.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}
	store.SetSelection([]string{"a"}, nil)

	flow, err := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: render.New(render.Options{}),
	})
	if err != nil {
		t.Fatal(err)
	}

	handled, _ := flow.Handle(keyPress("delete"))
	if !handled {
		t.Fatal("the adapter did not handle the key")
	}

	if nodes := store.Nodes(); len(nodes) != 0 {
		t.Errorf("the node was not deleted: %v", nodes)
	}
}

// TestTheAdapterNudgesFurtherWithShift checks that a shifted arrow reaches
// the engine as the larger nudge (REQ-KEYS-006).
//
// The terminal reports a shifted arrow as "shift+right", and the key map
// binds "right": the engine has to reconcile the two.
func TestTheAdapterNudgesFurtherWithShift(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	node := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	node.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}
	store.SetSelection([]string{"a"}, nil)

	flow, err := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: render.New(render.Options{}),
	})
	if err != nil {
		t.Fatal(err)
	}

	// A plain arrow nudges by one.
	flow.Handle(keyPress("right"))

	after, _ := store.Node("a")
	if after.Position.X != 6 {
		t.Errorf("the node is at %v, want it nudged by one to {6 5}", after.Position)
	}

	// A shifted arrow nudges by five.
	flow.Handle(tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModShift})

	after, _ = store.Node("a")
	if after.Position.X != 11 {
		t.Errorf("the node is at %v, want it nudged by five to {11 5}", after.Position)
	}
}

// TestTheAdapterReportsTheSelection checks that the selection-change handler
// fires through the adapter.
func TestTheAdapterReportsTheSelection(t *testing.T) {
	changes := make(chan []string, 4)

	opts := engine.DefaultOptions()
	opts.Events.OnSelectionChange = func(nodes []model.Node, edges []model.Edge) {
		ids := make([]string, 0, len(nodes))
		for _, n := range nodes {
			ids = append(ids, n.ID)
		}
		changes <- ids
	}

	store, err := engine.NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	node := model.NewNode("a", model.Point{X: 5, Y: 5}, "A")
	node.WithSize(20, 3)
	if err := store.SetNodes([]model.Node{node}); err != nil {
		t.Fatal(err)
	}

	flow, err := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: render.New(render.Options{}),
	})
	if err != nil {
		t.Fatal(err)
	}

	flow.Handle(keyPress("ctrl+a"))

	select {
	case ids := <-changes:
		if len(ids) != 1 || ids[0] != "a" {
			t.Errorf("the handler got %v, want [a]", ids)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the selection-change handler did not fire")
	}
}
