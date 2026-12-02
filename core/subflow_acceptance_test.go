package core

import "testing"

// The tests in this file cover the subflow requirements of batch 08 that the
// audit of 2026-12-02 found unexercised.

// TestDraggingAGroupMovesItsSubtree checks REQ-SUB-031.
func TestDraggingAGroupMovesItsSubtree(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	group := NewNode("group", Point{X: 5, Y: 5}, "Group")
	group.Type = GroupType
	group.WithSize(30, 10)

	child := NewNode("child", Point{X: 2, Y: 2}, "Child")
	child.WithSize(12, 3)
	child.ParentID = "group"

	grandchild := NewNode("grandchild", Point{X: 2, Y: 2}, "Grandchild")
	grandchild.WithSize(12, 3)
	grandchild.ParentID = "child"

	if err := store.SetNodes([]Node{group, child, grandchild}); err != nil {
		t.Fatal(err)
	}

	before := store.AbsolutePosition("grandchild")

	// Drag the group.
	store.HandlePointer(PointerEvent{Kind: PointerDown, X: 6, Y: 6})
	store.HandlePointer(PointerEvent{Kind: PointerMove, X: 16, Y: 6})
	store.HandlePointer(PointerEvent{Kind: PointerUp, X: 16, Y: 6})

	after := store.AbsolutePosition("grandchild")
	if after.X != before.X+10 {
		t.Errorf("the grandchild moved by %v, want 10", after.X-before.X)
	}
}

// TestAChildPinnedByItsExtentStaysPut checks the edge case of REQ-SUB-031.
func TestAChildPinnedByItsExtentStaysPut(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	group := NewNode("group", Point{X: 5, Y: 5}, "Group")
	group.Type = GroupType
	group.WithSize(30, 10)

	child := NewNode("child", Point{X: 1, Y: 1}, "Child")
	child.WithSize(4, 3)
	child.ParentID = "group"
	// The child is pinned: it cannot leave this region. Its box is four
	// cells wide, so it can be at most at x = 6.
	child.Extent = &Extent{MinX: 0, MinY: 0, MaxX: 10, MaxY: 10}

	if err := store.SetNodes([]Node{group, child}); err != nil {
		t.Fatal(err)
	}

	before := store.AbsolutePosition("child")

	// Drag the group far to the right.
	store.HandlePointer(PointerEvent{Kind: PointerDown, X: 6, Y: 6})
	store.HandlePointer(PointerEvent{Kind: PointerMove, X: 40, Y: 6})
	store.HandlePointer(PointerEvent{Kind: PointerUp, X: 40, Y: 6})

	after := store.AbsolutePosition("child")
	if after.X != before.X {
		t.Errorf("the pinned child moved from %v to %v", before, after)
	}
	if after.X > 10 {
		t.Errorf("the pinned child is at %v, want it inside the extent", after.X)
	}
}

// TestTheParentChainResolvesToAnyDepth checks REQ-SUB-004.
func TestTheParentChainResolvesToAnyDepth(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	// Four levels of nesting.
	outer := NewNode("outer", Point{X: 0, Y: 0}, "Outer")
	outer.Type = GroupType
	outer.WithSize(40, 20)

	inner := NewNode("inner", Point{X: 1, Y: 1}, "Inner")
	inner.Type = GroupType
	inner.WithSize(30, 15)
	inner.ParentID = "outer"

	middle := NewNode("middle", Point{X: 1, Y: 1}, "Middle")
	middle.Type = GroupType
	middle.WithSize(20, 10)
	middle.ParentID = "inner"

	leaf := NewNode("leaf", Point{X: 1, Y: 1}, "Leaf")
	leaf.WithSize(10, 3)
	leaf.ParentID = "middle"

	if err := store.SetNodes([]Node{outer, inner, middle, leaf}); err != nil {
		t.Fatal(err)
	}

	// The leaf's absolute position is the sum of the chain.
	at := store.AbsolutePosition("leaf")
	if at.X != 3 || at.Y != 3 {
		t.Errorf("the leaf is at %v, want {3 3}", at)
	}
}

// TestAGroupMayBeSelectedAndFocused checks REQ-SUB-032.
func TestAGroupMayBeSelectedAndFocused(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	group := NewNode("group", Point{X: 5, Y: 5}, "Group")
	group.Type = GroupType
	group.WithSize(30, 10)

	child := NewNode("child", Point{X: 2, Y: 2}, "Child")
	child.WithSize(12, 3)
	child.ParentID = "group"

	if err := store.SetNodes([]Node{group, child}); err != nil {
		t.Fatal(err)
	}

	// A click on the group's own border selects the group.
	store.HandlePointer(PointerEvent{Kind: PointerDown, X: 5, Y: 5})
	store.HandlePointer(PointerEvent{Kind: PointerUp, X: 5, Y: 5})

	if sel := store.Selection().Nodes; len(sel) != 1 || sel[0] != "group" {
		t.Errorf("the selection is %v, want the group", sel)
	}

	// The group can hold the keyboard focus.
	store.SetFocused("group")
	if focus := store.FocusedID(); focus != "group" {
		t.Errorf("the focus is %q, want group", focus)
	}
}
