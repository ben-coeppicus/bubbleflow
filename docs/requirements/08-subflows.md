# Batch 08 — Subflows & grouping

**Status:** Agreed v1.0
**Area:** `SUB`
**Depends on:** batch 01 (parent reference, extent), batch 05 (hit-testing)

Grouping: nodes that contain other nodes.

---

## 1. Parent/child semantics

### REQ-SUB-001 — Children are positioned relative to the parent

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A node with a `ParentID` shall have its `Position` interpreted relative to the parent's **origin point** — the anchor defined by the parent's `Origin`. With the default origin this is the parent's top-left corner. |
| **Rationale** | Svelte Flow's model. With `Origin{0.5, 0.5}` the parent's origin is its centre, so a child's position is measured from the parent's centre. |
| **Acceptance** | A child at `Position{5, 5}` in a parent whose origin is `{0.5, 0.5}` appears at the parent's centre plus (5,5). |
| **Edge cases** | A child of a child composes the offsets through the whole chain. |

### REQ-SUB-002 — Absolute positions are derived

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall expose `Node.AbsolutePosition() Point` returning the node's position in flow space, composed through its ancestor chain. |
| **Rationale** | Hit-testing, bounds and rendering all need the absolute position. |
| **Acceptance** | A child of a parent at `(100, 100)` with `Position{10, 10}` has absolute position `(110, 110)`. |
| **Edge cases** | A node whose parent does not exist is treated as a root, and reported through `OnError`. |

### REQ-SUB-003 — Cyclic parents are rejected

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A mutation that would create a cycle in the parent chain shall be rejected with an error, and the store shall be left unchanged. |
| **Rationale** | A cycle would make absolute positions undefined. |
| **Acceptance** | Setting a node's `ParentID` to one of its own descendants returns an error and changes nothing. |

### REQ-SUB-004 — The parent chain is finite

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall tolerate a parent chain of any depth. |
| **Rationale** | Nested subflows are a first-class Svelte Flow feature. |
| **Acceptance** | A four-level nesting resolves its absolute positions correctly. |

---

## 2. Rendering

### REQ-SUB-010 — Groups render as containers

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A node of type `group` shall be rendered as a container frame, behind its children. |
| **Rationale** | Svelte Flow's `<GroupNode/>`. |
| **Acceptance** | A group's children are drawn over the group's frame. |

### REQ-SUB-011 — Children are clipped to the parent

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A child shall not be drawn outside its parent's box, unless the parent has `ExpandParent` enabled or the child is dragged beyond it. |
| **Rationale** | Svelte Flow clips children to the parent, giving the group a container semantic. |
| **Acceptance** | A child positioned partly outside the parent is drawn only within the parent's rect. |
| **Notes** | The cells outside the parent's rect are erased, and the background pattern is drawn into them again. See ADR-0016. |
| **Edge cases** | A parent with `ExpandParent` grows to contain its children instead of clipping them. |

### REQ-SUB-012 — The parent is drawn first

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A parent node shall always be drawn beneath its children, regardless of z-index. |
| **Rationale** | A container must be behind its contents. |
| **Acceptance** | A group with `ZIndex: 100` still renders behind its child with `ZIndex: 0`. |
| **Edge cases** | This overrides the normal z-index ordering for parent/child pairs only. |

### REQ-SUB-013 — Children inherit the parent's visibility

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A hidden parent shall hide all of its descendants. |
| **Rationale** | Hiding a group should hide its contents. |
| **Acceptance** | `Hidden` on a group removes the whole subtree from rendering. |

---

## 3. Expanding

### REQ-SUB-020 — ExpandParent

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | When a node has `ExpandParent` set and it is a child of a group, dragging it beyond the group's bounds shall grow the group to contain it. |
| **Rationale** | Svelte Flow's `expandParent`. Lets users resize a group by dragging its contents. |
| **Acceptance** | Dragging a child past the right edge of an expanding group widens the group. |
| **Edge cases** | A group without `ExpandParent` clips the child instead. |

### REQ-SUB-021 — The group grows, it does not move

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | When a group expands, its origin (and therefore its children's absolute positions) shall not move. |
| **Rationale** | The children must not jump when the group grows. |
| **Acceptance** | A child stays visually in place as the group expands around it. |
| **Edge cases** | A group with `Origin{0.5, 0.5}` grows in all directions from its centre. |

### REQ-SUB-022 — Automatic group sizing

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | A group whose size is not declared shall be sized to the bounding box of its children. |
| **Rationale** | Users should not have to manually resize a group to fit what they put in it. |
| **Acceptance** | Adding a child to an unsized group grows the group to contain it. |
| **Edge cases** | An empty group falls back to the default node size. A group with a declared size keeps it until it must grow. |

---

## 4. Interaction

### REQ-SUB-030 — Hit-testing descends the tree

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Hit-testing shall consider children before their parent. |
| **Rationale** | Clicking a child inside a group must select the child, not the group. |
| **Acceptance** | Clicking a child's text selects the child. |
| **Edge cases** | Clicking a group's own title or its empty area selects the group. |

### REQ-SUB-031 — Dragging a group moves its children

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Because child positions are relative, dragging a group shall move all of its descendants. |
| **Rationale** | This falls out of the relative-position model; it must be specified so it is not "fixed" later by accident. |
| **Acceptance** | Dragging a group moves the subtree rigidly. |
| **Edge cases** | A child pinned by its own extent does not move with the group. |

### REQ-SUB-032 — Selecting a group

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A group may be selected, focused, and given a toolbar like any other node. |
| **Rationale** | Groups are nodes. |
| **Acceptance** | Clicking a group's title selects the group, not its children. |

### REQ-SUB-033 — Group deletion removes its children

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Deleting a group shall delete all of its descendants, recursively. |
| **Rationale** | Svelte Flow's behaviour. Leaving orphaned children in the graph would be surprising. |
| **Acceptance** | Deleting a group removes the whole subtree, and the `OnDelete` event reports all of it. |
| **Edge cases** | `OnBeforeDelete` may veto or filter the whole set, including the subtree. |

### REQ-SUB-034 — Bounds

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A group's bounds shall include its children's boxes. |
| **Rationale** | `fitView` must frame the whole subtree. |
| **Acceptance** | A group with a child outside its own box has bounds covering both. |

---

## 5. Traceability

| Requirement | Svelte Flow equivalent |
| --- | --- |
| REQ-SUB-001…004 | `Node.parentId` and the relative-position model |
| REQ-SUB-010 | `<GroupNode/>` |
| REQ-SUB-011 | Svelte Flow's parent clipping |
| REQ-SUB-012 | (new — explicit) |
| REQ-SUB-013 | (new) |
| REQ-SUB-020…022 | `Node.expandParent` |
| REQ-SUB-030 | Svelte Flow's hit-testing order |
| REQ-SUB-031 | (implied by relative positions) |
| REQ-SUB-032 | (new) |
| REQ-SUB-033 | Svelte Flow's cascading deletion |
| REQ-SUB-034 | Svelte Flow's group bounds |

---

## 6. Confirmed defaults

Confirmed 2026-11-30.

| Item | Value | Note |
| --- | --- | --- |
| Group type name | `"group"` | Matches Svelte Flow's `GroupNode`. |
| Group visual | square corners, lighter border, title only | |
| Group default size | the bounding box of its children | REQ-SUB-022 |
| Group clipping | on by default | Children are clipped to the group. |
| Child coordinate space | relative to the parent's origin | |
| Group drag | moves the subtree; does not change the selection | |
| Group deletion | deletes the children too, recursively | |
| Selecting a group | does not select its children | |

## 7. Open questions still blocking this batch

None. Every question that touched this batch has been answered (Q-09, Q-52).

## 8. Revision log

| Version | Date | Change |
| --- | --- | --- |
| v0.1 | 2026-11-30 | Initial batch. Answers incorporated: child positions are relative to the parent's origin; deleting a group deletes its children too. |
| v0.3 | 2026-11-30 | Defaults confirmed; group drag does not change the selection. |
| v1.0 | 2026-12-01 | Implemented in full. The store resolves the parent chain once and writes the absolute position onto each node; a cycle is rejected rather than tolerated; a child is clipped by erasing what falls outside its group. See ADR-0016. |
