package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// The tests in this file cover the subflow requirements of batch 08 that the
// audit of 2026-12-02 found unexercised.

// TestDraggingAGroupMovesItsSubtree checks REQ-SUB-031.
func TestDraggingAGroupMovesItsSubtree(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(80, 30)

	group := model.NewNode("group", model.Point{X: 5, Y: 5}, "Group")
	group.Type = model.GroupType
	group.WithSize(30, 10)

	child := model.NewNode("child", model.Point{X: 2, Y: 2}, "Child")
	child.WithSize(12, 3)
	child.ParentID = "group"

	grandchild := model.NewNode("grandchild", model.Point{X: 2, Y: 2}, "Grandchild")
	grandchild.WithSize(12, 3)
	grandchild.ParentID = "child"

	if err := store.SetNodes([]model.Node{group, child, grandchild}); err != nil {
		t.Fatal(err)
	}

	before := store.AbsolutePosition("grandchild")

	// Drag the group.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 6, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 16, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 16, Y: 6})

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

	group := model.NewNode("group", model.Point{X: 5, Y: 5}, "Group")
	group.Type = model.GroupType
	group.WithSize(30, 10)

	child := model.NewNode("child", model.Point{X: 1, Y: 1}, "Child")
	child.WithSize(4, 3)
	child.ParentID = "group"
	// The child is pinned: it cannot leave this region. Its box is four
	// cells wide, so it can be at most at x = 6.
	child.Extent = &model.Extent{MinX: 0, MinY: 0, MaxX: 10, MaxY: 10}

	if err := store.SetNodes([]model.Node{group, child}); err != nil {
		t.Fatal(err)
	}

	before := store.AbsolutePosition("child")

	// Drag the group far to the right.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 6, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerMove, X: 40, Y: 6})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 40, Y: 6})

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
	outer := model.NewNode("outer", model.Point{X: 0, Y: 0}, "Outer")
	outer.Type = model.GroupType
	outer.WithSize(40, 20)

	inner := model.NewNode("inner", model.Point{X: 1, Y: 1}, "Inner")
	inner.Type = model.GroupType
	inner.WithSize(30, 15)
	inner.ParentID = "outer"

	middle := model.NewNode("middle", model.Point{X: 1, Y: 1}, "Middle")
	middle.Type = model.GroupType
	middle.WithSize(20, 10)
	middle.ParentID = "inner"

	leaf := model.NewNode("leaf", model.Point{X: 1, Y: 1}, "Leaf")
	leaf.WithSize(10, 3)
	leaf.ParentID = "middle"

	if err := store.SetNodes([]model.Node{outer, inner, middle, leaf}); err != nil {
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

	group := model.NewNode("group", model.Point{X: 5, Y: 5}, "Group")
	group.Type = model.GroupType
	group.WithSize(30, 10)

	child := model.NewNode("child", model.Point{X: 2, Y: 2}, "Child")
	child.WithSize(12, 3)
	child.ParentID = "group"

	if err := store.SetNodes([]model.Node{group, child}); err != nil {
		t.Fatal(err)
	}

	// A click on the group's own border selects the group.
	store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 5, Y: 5})
	store.HandlePointer(model.PointerEvent{Kind: model.PointerUp, X: 5, Y: 5})

	if sel := store.Selection().Nodes; len(sel) != 1 || sel[0] != "group" {
		t.Errorf("the selection is %v, want the group", sel)
	}

	// The group can hold the keyboard focus.
	store.SetFocused("group")
	if focus := store.FocusedID(); focus != "group" {
		t.Errorf("the focus is %q, want group", focus)
	}
}
