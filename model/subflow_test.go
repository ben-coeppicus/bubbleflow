package model

import "testing"

// subflow_test.go — the grouping rules that do not need a store: the draw
// order, the hidden nodes and the resolved positions.

// ids returns the ids of the nodes.
func ids(nodes []Node) []string {
	out := make([]string, len(nodes))
	for i, n := range nodes {
		out[i] = n.ID
	}
	return out
}

func TestTheParentIsDrawnBeforeItsChildren(t *testing.T) {
	child := NewNode("child", Point{}, "Child")
	child.ParentID = "group"
	group := NewNode("group", Point{}, "Group")

	order := DrawOrder([]Node{child, group})

	if len(order) != 2 {
		t.Fatalf("the draw order is %v, want two nodes", ids(order))
	}
	if order[0].ID != "group" || order[1].ID != "child" {
		t.Errorf("the draw order is %v, want the group first", ids(order))
	}
}

func TestTheLowerZIndexIsDrawnFirst(t *testing.T) {
	first := NewNode("a", Point{}, "A")
	second := NewNode("b", Point{}, "B")
	second.ZIndex = 1

	order := DrawOrder([]Node{first, second})

	if order[0].ID != "a" || order[1].ID != "b" {
		t.Errorf("the draw order is %v, want the lower z-index first", ids(order))
	}
}

func TestAHiddenGroupHidesItsChildren(t *testing.T) {
	group := NewNode("group", Point{}, "Group")
	group.Hidden = true
	child := NewNode("child", Point{}, "Child")
	child.ParentID = "group"

	hidden := HiddenNodes([]Node{group, child})

	if !hidden["group"] {
		t.Error("the hidden group should be hidden")
	}
	if !hidden["child"] {
		t.Error("the child of a hidden group should be hidden")
	}
}

func TestTheEffectiveHiddennessFollowsTheAncestors(t *testing.T) {
	group := NewNode("group", Point{}, "Group")
	group.Hidden = true
	child := NewNode("child", Point{}, "Child")
	child.ParentID = "group"

	nodes := []Node{group, child}

	if !EffectiveHidden(nodes, group) {
		t.Error("the group should be hidden")
	}
	if !EffectiveHidden(nodes, child) {
		t.Error("the child of a hidden group should be hidden")
	}
}

func TestTheResolutionComposesTheParentChain(t *testing.T) {
	group := NewNode("group", Point{X: 10, Y: 20}, "Group")
	child := NewNode("child", Point{X: 1, Y: 2}, "Child")
	child.ParentID = "group"

	nodes := map[string]*Node{"group": &group, "child": &child}
	Resolve(nodes)

	if got := child.AbsolutePosition(); got != (Point{X: 11, Y: 22}) {
		t.Errorf("the child's position = %v, want {11 22}", got)
	}
}

func TestAnUnresolvedNodeIsItsOwnRoot(t *testing.T) {
	node := NewNode("a", Point{X: 3, Y: 4}, "A")

	if got := node.AbsolutePosition(); got != (Point{X: 3, Y: 4}) {
		t.Errorf("the position of an unresolved node = %v, want {3 4}", got)
	}
}

func TestACyclicParentIsRejected(t *testing.T) {
	a := NewNode("a", Point{}, "A")
	b := NewNode("b", Point{}, "B")
	a.ParentID = "b"
	b.ParentID = "a"

	nodes := map[string]*Node{"a": &a, "b": &b}

	if !ParentCycle(nodes, "a", "b") {
		t.Error("a cycle should be reported")
	}
	if ParentCycle(nodes, "a", "") {
		t.Error("a node without a parent cannot be in a cycle")
	}
}
