package engine

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// subflow_test.go — grouping: the parent chain, the absolute positions and the draw order.

// asParentCycle reports whether err is a *ParentCycleError.
func asParentCycle(err error, target **model.ParentCycleError) bool {
	cycle, ok := err.(*model.ParentCycleError)
	if ok {
		*target = cycle
	}
	return ok
}

func TestChildPositionsAreRelativeToTheParent(t *testing.T) {
	store := groupStore(t)

	child, _ := store.Node("child")
	if got := child.AbsolutePosition(); got != (model.Point{X: 110, Y: 104}) {
		t.Errorf("the child's absolute position is %v, want {110 104}", got)
	}

	if got := store.AbsolutePosition("child"); got != (model.Point{X: 110, Y: 104}) {
		t.Errorf("the store's absolute position is %v, want {110 104}", got)
	}
}

func TestChildBoundsAreMeasuredFromTheAbsolutePosition(t *testing.T) {
	store := groupStore(t)

	child, _ := store.Node("child")
	want := model.Rect{X: 110, Y: 104, Width: 20, Height: 5}
	if got := child.Bounds(); got != want {
		t.Errorf("the child's bounds are %v, want %v", got, want)
	}
}

func TestMovingAGroupMovesItsChildren(t *testing.T) {
	store := groupStore(t)

	if err := store.UpdateNode("group", func(n *model.Node) {
		n.Position = model.Point{X: 120, Y: 100}
	}); err != nil {
		t.Fatalf("UpdateNode: %v", err)
	}

	child, _ := store.Node("child")
	if got := child.AbsolutePosition(); got != (model.Point{X: 130, Y: 104}) {
		t.Errorf("the child's absolute position is %v, want {130 104}", got)
	}
}

func TestANestedGroupComposesThroughTheWholeChain(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(120, 40)

	outer := model.NewNode("outer", model.Point{X: 10, Y: 10}, "Outer")
	outer.WithType(model.GroupType).WithSize(60, 30)

	inner := model.NewNode("inner", model.Point{X: 5, Y: 5}, "Inner")
	inner.WithType(model.GroupType).WithSize(30, 20)
	inner.WithParent("outer")

	leaf := model.NewNode("leaf", model.Point{X: 2, Y: 2}, "Leaf")
	leaf.WithSize(10, 3)
	leaf.WithParent("inner")

	if err := store.SetNodes([]model.Node{outer, inner, leaf}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	got, _ := store.Node("leaf")
	if want := (model.Point{X: 17, Y: 17}); got.AbsolutePosition() != want {
		t.Errorf("the leaf's absolute position is %v, want %v", got.AbsolutePosition(), want)
	}
}

func TestACyclicParentIsRejected(t *testing.T) {
	store := groupStore(t)

	err := store.UpdateNode("group", func(n *model.Node) {
		n.ParentID = "child"
	})
	if err == nil {
		t.Fatal("a cyclic parent should be rejected")
	}

	var cycle *model.ParentCycleError
	if !asParentCycle(err, &cycle) {
		t.Errorf("the error is %v, want a *ParentCycleError", err)
	}

	group, _ := store.Node("group")
	if group.ParentID != "" {
		t.Errorf("the group's parent is %q, want it unchanged", group.ParentID)
	}
}

func TestACycleCreatedBySetNodesIsRejected(t *testing.T) {
	store := groupStore(t)

	a := model.NewNode("a", model.Point{}, "A")
	b := model.NewNode("b", model.Point{}, "B")
	b.WithParent("a")
	a.ParentID = "b"

	if err := store.SetNodes([]model.Node{a, b}); err == nil {
		t.Fatal("a cyclic parent should be rejected")
	}

	// The store is unchanged.
	if _, ok := store.Node("group"); !ok {
		t.Error("the original nodes should still be there")
	}
}

func TestACycleInTheGraphIsTreatedAsARoot(t *testing.T) {
	// A cycle cannot be created through the store, but a graph can be
	// built by hand. The engine must not loop.
	order := model.DrawOrder([]model.Node{
		{ID: "a", ParentID: "b"},
		{ID: "b", ParentID: "a"},
	})

	if len(order) != 2 {
		t.Errorf("the draw order has %d nodes, want 2", len(order))
	}
}

func TestDeletingAGroupDeletesItsChildren(t *testing.T) {
	store := groupStore(t)

	if err := store.RemoveNode("group"); err != nil {
		t.Fatalf("RemoveNode: %v", err)
	}

	if _, ok := store.Node("child"); ok {
		t.Error("the child should have gone with the group")
	}
	if _, ok := store.Node("group"); ok {
		t.Error("the group should be gone")
	}
}

func TestDeletingAGroupReportsTheWholeSubtree(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(120, 40)

	group := model.NewNode("group", model.Point{X: 10, Y: 10}, "Group")
	group.WithType(model.GroupType).WithSize(40, 20)
	child := model.NewNode("child", model.Point{X: 5, Y: 5}, "Child")
	child.WithParent("group")

	if err := store.SetNodes([]model.Node{group, child}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	store.SetSelection([]string{"group"}, nil)

	var deleted []string
	store.opts.Events.OnDelete = func(nodes []model.Node, edges []model.Edge) {
		for _, node := range nodes {
			deleted = append(deleted, node.ID)
		}
	}

	store.HandleKey(model.KeyEvent{Key: "delete"})

	if len(deleted) != 2 {
		t.Errorf("the delete reported %v, want the group and the child", deleted)
	}
}

func TestAGroupsBoundsCoverItsChildren(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(120, 40)

	group := model.NewNode("group", model.Point{X: 10, Y: 10}, "Group")
	group.WithType(model.GroupType).WithSize(20, 10)

	child := model.NewNode("child", model.Point{X: 40, Y: 5}, "Child")
	child.WithSize(10, 3)
	child.WithParent("group")

	if err := store.SetNodes([]model.Node{group, child}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	bounds := store.NodeBounds()
	if bounds.X > 10 || bounds.Y > 10 {
		t.Errorf("the bounds are %v, want them to start at the group", bounds)
	}
	if bounds.X+bounds.Width < 60 {
		t.Errorf("the bounds are %v, want them to cover the child", bounds)
	}
}

func TestAnUnsizedGroupIsSizedToItsChildren(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(120, 40)

	group := model.NewNode("group", model.Point{X: 10, Y: 10}, "Group")
	group.WithType(model.GroupType)

	child := model.NewNode("child", model.Point{X: 4, Y: 2}, "Child")
	child.WithSize(10, 3)
	child.WithParent("group")

	if err := store.SetNodes([]model.Node{group, child}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	got, _ := store.Node("group")
	size := got.EffectiveSize()
	if size.Width < 14 || size.Height < 5 {
		t.Errorf("the group is %v, want it to cover the child", size)
	}
}

func TestDraggingAChildBeyondItsGroupGrowsTheGroup(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(200, 60)

	group := model.NewNode("group", model.Point{X: 10, Y: 10}, "Group")
	group.WithType(model.GroupType).WithSize(40, 20)

	child := model.NewNode("child", model.Point{X: 5, Y: 5}, "Child")
	child.WithSize(10, 3)
	child.WithParent("group")
	child.ExpandParent = true

	if err := store.SetNodes([]model.Node{group, child}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	// Drag the child to the right, past the group's edge.
	if err := store.UpdateNode("child", func(n *model.Node) {
		n.Position = model.Point{X: 60, Y: 5}
	}); err != nil {
		t.Fatalf("UpdateNode: %v", err)
	}
	store.expandParentLocked("child")

	got, _ := store.Node("group")
	if got.EffectiveSize().Width < 70 {
		t.Errorf("the group is %v wide, want it to have grown", got.EffectiveSize().Width)
	}
}

func TestGrowingAGroupDoesNotMoveItsOrigin(t *testing.T) {
	store := groupStore(t)

	before, _ := store.Node("group")
	origin := before.Position

	store.expandParentLocked("child")

	after, _ := store.Node("group")
	if after.Position != origin {
		t.Errorf("the group moved from %v to %v", origin, after.Position)
	}
}

func TestAHiddenGroupHidesItsChildren(t *testing.T) {
	store := groupStore(t)

	if err := store.UpdateNode("group", func(n *model.Node) {
		n.Hidden = true
	}); err != nil {
		t.Fatalf("UpdateNode: %v", err)
	}

	nodes := store.Nodes()
	child, _ := store.Node("child")

	if !model.EffectiveHidden(nodes, child) {
		t.Error("the child of a hidden group should be hidden")
	}
}

func TestTheParentIsDrawnBeforeItsChildren(t *testing.T) {
	order := model.DrawOrder([]model.Node{
		{ID: "child", ParentID: "group", ZIndex: 100},
		{ID: "group", ZIndex: 0},
	})

	if len(order) != 2 || order[0].ID != "group" {
		t.Errorf("the draw order is %v, want the group first", order)
	}
}

func TestAGroupIsSizedByItsChildrenOnlyWhenItHasNoDeclaredSize(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(120, 40)

	group := model.NewNode("group", model.Point{X: 10, Y: 10}, "Group")
	group.WithType(model.GroupType).WithSize(30, 10)

	child := model.NewNode("child", model.Point{X: 40, Y: 5}, "Child")
	child.WithSize(10, 3)
	child.WithParent("group")

	if err := store.SetNodes([]model.Node{group, child}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	got, _ := store.Node("group")
	if got.EffectiveSize().Width != 30 {
		t.Errorf("the group is %v wide, want its declared 30", got.EffectiveSize().Width)
	}
}

func TestWriteTextTreatsABrokenParentAsARoot(t *testing.T) {
	store := newTestStore(t)

	orphan := model.NewNode("orphan", model.Point{}, "Orphan")
	orphan.ParentID = "nowhere"

	if err := store.SetNodes([]model.Node{orphan}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	var out strings.Builder
	if err := WriteText(&out, store.Snapshot()); err != nil {
		t.Fatalf("WriteText: %v", err)
	}

	if !strings.Contains(out.String(), "Orphan") {
		t.Errorf("the export is %q, want it to mention the orphan", out.String())
	}
}

func TestAnUnknownParentIsReported(t *testing.T) {
	store := newTestStore(t)

	var reported string
	store.opts.Events.OnError = func(id, message string) {
		reported = id
	}

	orphan := model.NewNode("orphan", model.Point{}, "Orphan")
	orphan.ParentID = "nowhere"

	if err := store.SetNodes([]model.Node{orphan}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	if reported != "orphan" {
		t.Errorf("the error reported %q, want %q", reported, "orphan")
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

// TestTheParentCycleError checks the error's message.
func TestTheParentCycleError(t *testing.T) {
	err := &model.ParentCycleError{NodeID: "a", ParentID: "b"}
	if err.Error() == "" {
		t.Error("the error has no message")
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

// TestTheSubflowAccessors checks the store's subflow accessors.
func TestTheSubflowAccessors(t *testing.T) {
	store := groupStore(t)

	if children := store.Children("group"); len(children) != 1 || children[0] != "child" {
		t.Errorf("the children are %v, want the child", children)
	}
	if descendants := store.Descendants("group"); len(descendants) != 1 {
		t.Errorf("the descendants are %v, want the child", descendants)
	}
	if got := store.AbsolutePosition("nope"); got != (model.Point{}) {
		t.Errorf("the position of a node that does not exist is %v", got)
	}
	if got := store.AbsolutePosition("child"); got != (model.Point{X: 110, Y: 104}) {
		t.Errorf("the position is %v, want {110 104}", got)
	}
}
