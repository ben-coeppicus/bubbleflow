# ADR-0016 — The subflow model: relative positions and clipping

- **Status:** Accepted
- **Date:** 2026-12-01
- **Deciders:** ben-coeppicus

## Context

Batch 08 asks for nesting: a node that contains other nodes. Svelte Flow's
model is that a child's position is measured from its parent's *origin*, not
from the flow's origin.

That single rule is worth having, because it makes three other things fall out
for free:

- dragging a group moves its whole subtree, because the children are
  positioned relative to it;
- a child needs no code to know where it is: the store composes the chain
  once;
- a group is a container, so the renderer can treat it as one.

Two things are not settled by the rule, and both were open questions.

**Where does the composition happen?** The renderer, the hit-tester and the
path maths all need a node's position in flow space. If each of them walked
the parent chain itself, they would each have to get it right, and they would
all be quadratic in the depth of the nesting.

**What does "clipped to the parent" mean in a cell canvas?** In a browser, a
group is a `<div>` and a child that overflows it is hidden by the browser's
`overflow: hidden`. A cell canvas has no such mechanism: the renderer writes
cells, and a cell it has written is a cell it has written.

## Decision

### 1. The store resolves the parent chain once

The store composes the chain whenever the graph changes and writes the result
onto each node:

```go
func (n Node) AbsolutePosition() Point
```

A node that the store has resolved knows where it is; a node outside a store
is its own root. Every consumer — the renderer, the hit-tester, the path
maths — reads the same number, so they cannot disagree.

A cycle in the parent chain is **rejected at the mutation**, with an error and
no change to the store. The alternative — treating a cyclic node as a root —
would leave the graph in a state the host did not ask for and cannot see.

### 2. The parent is drawn before its children, whatever the z-index

A container must be behind its contents. The draw order is therefore a
depth-first walk of the parent tree: within a family, the nodes are ordered by
z-index and then by insertion order, and a parent always precedes its
children.

The hit-test order is the reverse of the draw order, so a child is hit before
the group that contains it.

### 3. A child is clipped by erasing what falls outside the group

The renderer draws a child's box and then erases the cells of that box which
fall outside the parent's box. The erased cells are given the background
pattern again, so the canvas does not end up with a hole in it.

This is a real choice, and it has a cost: a child that hangs out of its group
erases what was under it, which may be an edge or a sibling. The alternative —
not erasing — leaves the child's overflow visible, which contradicts the
container semantics that make grouping worth having.

Only the child's own box is erased, not the whole subtree's bounding box, so
the damage is exactly as large as the overflow.

### 4. A group grows; it does not move

When a child with `ExpandParent` is dragged past the edge of its group, the
group grows to contain it. The group's anchor does not move, so the children
do not jump when the group grows around them.

A group whose size is not declared is sized to its children. A group whose
size *is* declared keeps it, until it has to grow.

## Consequences

- The store is the only place that knows about the parent chain.
- `Node.Bounds()` is absolute, so the renderer and the hit-tester need no
  special case for children.
- A group that is deleted takes its subtree with it, and the deletion event
  reports the whole subtree.
- A hidden group hides its subtree.
- The clipping is destructive, and a host that wants a child to overflow its
  group can give the child an `ExpandParent` or leave the group unclipped by
  not making it a group at all.
