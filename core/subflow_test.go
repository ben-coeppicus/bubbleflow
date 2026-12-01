package core

import (
	"strings"
	"testing"
)

// The subflow tests cover the relative-position model, the group's role as a
// container, and the subtree operations that grouping needs.

// groupStore returns a store with a group at (100, 100) and a child at
// (10, 4) inside it.
func groupStore(t *testing.T) *Store {
	t.Helper()

	store := newTestStore(t)
	store.SetSize(120, 40)

	group := NewNode("group", Point{X: 100, Y: 100}, "Group")
	group.WithType(GroupType).WithSize(40, 20)

	child := NewNode("child", Point{X: 10, Y: 4}, "Child")
	child.WithSize(20, 5)
	child.WithParent("group")

	if err := store.SetNodes([]Node{group, child}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}
	return store
}

func TestChildPositionsAreRelativeToTheParent(t *testing.T) {
	store := groupStore(t)

	child, _ := store.Node("child")
	if got := child.AbsolutePosition(); got != (Point{X: 110, Y: 104}) {
		t.Errorf("the child's absolute position is %v, want {110 104}", got)
	}

	if got := store.AbsolutePosition("child"); got != (Point{X: 110, Y: 104}) {
		t.Errorf("the store's absolute position is %v, want {110 104}", got)
	}
}

func TestChildBoundsAreMeasuredFromTheAbsolutePosition(t *testing.T) {
	store := groupStore(t)

	child, _ := store.Node("child")
	want := Rect{X: 110, Y: 104, Width: 20, Height: 5}
	if got := child.Bounds(); got != want {
		t.Errorf("the child's bounds are %v, want %v", got, want)
	}
}

func TestMovingAGroupMovesItsChildren(t *testing.T) {
	store := groupStore(t)

	if err := store.UpdateNode("group", func(n *Node) {
		n.Position = Point{X: 120, Y: 100}
	}); err != nil {
		t.Fatalf("UpdateNode: %v", err)
	}

	child, _ := store.Node("child")
	if got := child.AbsolutePosition(); got != (Point{X: 130, Y: 104}) {
		t.Errorf("the child's absolute position is %v, want {130 104}", got)
	}
}

func TestANestedGroupComposesThroughTheWholeChain(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(120, 40)

	outer := NewNode("outer", Point{X: 10, Y: 10}, "Outer")
	outer.WithType(GroupType).WithSize(60, 30)

	inner := NewNode("inner", Point{X: 5, Y: 5}, "Inner")
	inner.WithType(GroupType).WithSize(30, 20)
	inner.WithParent("outer")

	leaf := NewNode("leaf", Point{X: 2, Y: 2}, "Leaf")
	leaf.WithSize(10, 3)
	leaf.WithParent("inner")

	if err := store.SetNodes([]Node{outer, inner, leaf}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	got, _ := store.Node("leaf")
	if want := (Point{X: 17, Y: 17}); got.AbsolutePosition() != want {
		t.Errorf("the leaf's absolute position is %v, want %v", got.AbsolutePosition(), want)
	}
}

func TestACyclicParentIsRejected(t *testing.T) {
	store := groupStore(t)

	err := store.UpdateNode("group", func(n *Node) {
		n.ParentID = "child"
	})
	if err == nil {
		t.Fatal("a cyclic parent should be rejected")
	}

	var cycle *ParentCycleError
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

	a := NewNode("a", Point{}, "A")
	b := NewNode("b", Point{}, "B")
	b.WithParent("a")
	a.ParentID = "b"

	if err := store.SetNodes([]Node{a, b}); err == nil {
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
	order := DrawOrder([]Node{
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

	group := NewNode("group", Point{X: 10, Y: 10}, "Group")
	group.WithType(GroupType).WithSize(40, 20)
	child := NewNode("child", Point{X: 5, Y: 5}, "Child")
	child.WithParent("group")

	if err := store.SetNodes([]Node{group, child}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	store.SetSelection([]string{"group"}, nil)

	var deleted []string
	store.opts.Events.OnDelete = func(nodes []Node, edges []Edge) {
		for _, node := range nodes {
			deleted = append(deleted, node.ID)
		}
	}

	store.HandleKey(KeyEvent{Key: "delete"})

	if len(deleted) != 2 {
		t.Errorf("the delete reported %v, want the group and the child", deleted)
	}
}

func TestAGroupsBoundsCoverItsChildren(t *testing.T) {
	store := newTestStore(t)
	store.SetSize(120, 40)

	group := NewNode("group", Point{X: 10, Y: 10}, "Group")
	group.WithType(GroupType).WithSize(20, 10)

	child := NewNode("child", Point{X: 40, Y: 5}, "Child")
	child.WithSize(10, 3)
	child.WithParent("group")

	if err := store.SetNodes([]Node{group, child}); err != nil {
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

	group := NewNode("group", Point{X: 10, Y: 10}, "Group")
	group.WithType(GroupType)

	child := NewNode("child", Point{X: 4, Y: 2}, "Child")
	child.WithSize(10, 3)
	child.WithParent("group")

	if err := store.SetNodes([]Node{group, child}); err != nil {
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

	group := NewNode("group", Point{X: 10, Y: 10}, "Group")
	group.WithType(GroupType).WithSize(40, 20)

	child := NewNode("child", Point{X: 5, Y: 5}, "Child")
	child.WithSize(10, 3)
	child.WithParent("group")
	child.ExpandParent = true

	if err := store.SetNodes([]Node{group, child}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	// Drag the child to the right, past the group's edge.
	if err := store.UpdateNode("child", func(n *Node) {
		n.Position = Point{X: 60, Y: 5}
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

	if err := store.UpdateNode("group", func(n *Node) {
		n.Hidden = true
	}); err != nil {
		t.Fatalf("UpdateNode: %v", err)
	}

	nodes := store.Nodes()
	child, _ := store.Node("child")

	if !EffectiveHidden(nodes, child) {
		t.Error("the child of a hidden group should be hidden")
	}
}

func TestAChildIsHitBeforeItsGroup(t *testing.T) {
	store := groupStore(t)

	// The child is at (110, 104) in flow space, and the group covers
	// (100, 100) to (140, 120).
	hit := store.hitTestLocked(Point{X: 115, Y: 106})
	if hit.kind != hitNode || hit.nodeID != "child" {
		t.Errorf("the hit is %v, want the child", hit)
	}
}

func TestAGroupIsHitWhereThereIsNoChild(t *testing.T) {
	store := groupStore(t)

	hit := store.hitTestLocked(Point{X: 135, Y: 115})
	if hit.kind != hitNode || hit.nodeID != "group" {
		t.Errorf("the hit is %v, want the group", hit)
	}
}

func TestTheParentIsDrawnBeforeItsChildren(t *testing.T) {
	order := DrawOrder([]Node{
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

	group := NewNode("group", Point{X: 10, Y: 10}, "Group")
	group.WithType(GroupType).WithSize(30, 10)

	child := NewNode("child", Point{X: 40, Y: 5}, "Child")
	child.WithSize(10, 3)
	child.WithParent("group")

	if err := store.SetNodes([]Node{group, child}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	got, _ := store.Node("group")
	if got.EffectiveSize().Width != 30 {
		t.Errorf("the group is %v wide, want its declared 30", got.EffectiveSize().Width)
	}
}

func TestWriteTextTreatsABrokenParentAsARoot(t *testing.T) {
	store := newTestStore(t)

	orphan := NewNode("orphan", Point{}, "Orphan")
	orphan.ParentID = "nowhere"

	if err := store.SetNodes([]Node{orphan}); err != nil {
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

	orphan := NewNode("orphan", Point{}, "Orphan")
	orphan.ParentID = "nowhere"

	if err := store.SetNodes([]Node{orphan}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}

	if reported != "orphan" {
		t.Errorf("the error reported %q, want %q", reported, "orphan")
	}
}

// asParentCycle reports whether err is a *ParentCycleError.
func asParentCycle(err error, target **ParentCycleError) bool {
	cycle, ok := err.(*ParentCycleError)
	if ok {
		*target = cycle
	}
	return ok
}
