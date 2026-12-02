# Batch 06 — Events & callbacks

**Status:** Agreed v1.0
**Area:** `EVENT`
**Depends on:** batch 02 (change stream), batch 05 (gestures)

The host-facing callback surface: what exists, what it receives, and in what order.

---

## 1. Subscription model

### REQ-EVENT-001 — One callback per event type

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall expose each event as a settable function field on `engine.Options` (e.g. `Options.OnNodeClick`), so a host registers at most one handler per event type. |
| **Rationale** | Go's idiomatic alternative to a listener list. One handler keeps ordering deterministic and avoids "who handles this first" ambiguity. |
| **Acceptance** | Assigning a handler replaces the previous one. `nil` means "not handled". |
| **Edge cases** | Options are read at store construction; handlers assigned after construction are not seen. |

### REQ-EVENT-002 — Handlers receive snapshots

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Every handler shall receive an immutable snapshot of the relevant element, not a pointer into the store's data. |
| **Rationale** | A pointer would let a handler mutate the store's internals behind the store's back, bypassing invariants and the change stream. |
| **Acceptance** | Mutating the `model.Node` passed to `OnNodeClick` has no effect on the store. |
| **Edge cases** | A handler that wants to change a node calls `store.UpdateNode`. |

### REQ-EVENT-003 — Handler ordering

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | For a single user action, handlers shall be invoked in a fixed order: `Before*` handlers first, then the store mutation, then the corresponding `After*` handler. |
| **Rationale** | Svelte Flow's `onBeforeConnect` → `onConnect` ordering. Hosts rely on it to prepare and to observe. |
| **Acceptance** | `OnBeforeConnect` runs before the edge exists; `OnConnect` runs after. |
| **Edge cases** | A `Before*` handler that vetoes suppresses the mutation and the corresponding `After*` handler. |

### REQ-EVENT-004 — Handlers run outside the lock

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Handlers shall be invoked after the store's internal lock is released. |
| **Rationale** | REQ-STORE-004. A handler that calls back into the store must not deadlock. |
| **Acceptance** | `store.SetNodes(...)` from inside a handler completes. |

### REQ-EVENT-005 — Handler panics propagate

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A panic in a host handler shall propagate to the caller rather than being swallowed. |
| **Rationale** | Swallowing a panic hides bugs. Go's default behaviour is correct here. |
| **Edge cases** | The store's internal state must remain consistent after a handler panics — the mutation it was reporting has already been applied. |

---

## 2. Lifecycle

### REQ-EVENT-010 — OnInit

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnInit` shall fire exactly once, after the first successful render. |
| **Rationale** | Svelte Flow's `oninit`. Hosts commonly call `fitView` from it. |
| **Acceptance** | The `tea` adapter fires it after the first `View()`. Calling `FitView` from the handler works. |
| **Edge cases** | It fires even for an empty graph. It does not fire again on resize. |

### REQ-EVENT-011 — OnError

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnError func(id string, message string)` shall receive engine-level errors that the library cannot return to a caller. |
| **Rationale** | Svelte Flow's `onFlowError`. |
| **Acceptance** | A dangling edge reports once through `OnError` with the edge's id. |
| **Edge cases** | `OnError` is called outside the lock. |

---

## 3. Node events

### REQ-EVENT-020 — OnNodeClick

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnNodeClick func(node model.Node, ev model.PointerEvent)` shall fire when a node is clicked (pressed and released within the drag threshold). |
| **Rationale** | Svelte Flow's `onNodeClick`. |
| **Acceptance** | A click on a node's text fires the handler with that node. |
| **Edge cases** | A drag beyond the threshold does not fire it. |

### REQ-EVENT-021 — OnNodeDoubleClick

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | `Options.OnNodeDoubleClick` shall fire on a double click on a node. |
| **Rationale** | Hosts commonly use it to open a node's editor (Q-24: an inspector form). |

### REQ-EVENT-022 — OnNodeDragStart / OnNodeDrag / OnNodeDragStop

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnNodeDragStart`, `Options.OnNodeDrag` and `Options.OnNodeDragStop` shall fire at the beginning, during and at the end of a node drag. |
| **Rationale** | Svelte Flow's `onNodeDragStart` / `onNodeDrag` / `onNodeDragStop`. |
| **Acceptance** | `OnNodeDragStart` fires once, `OnNodeDrag` once per move, `OnNodeDragStop` once. |
| **Edge cases** | A cancelled drag (Escape) still fires `OnNodeDragStop`. |

### REQ-EVENT-023 — OnNodePointerEnter / OnNodePointerLeave

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | `Options.OnNodePointerEnter` and `Options.OnNodePointerLeave` shall fire when the hovered node *changes*, not on every pointer-move event. |
| **Rationale** | Svelte Flow fires these per pointer event; in a terminal the motion event rate is high and the change-only semantics are what a host actually wants (to show a tooltip, not to repaint). |
| **Acceptance** | Moving within one node fires no enter/leave. Moving from node `a` to node `b` fires leave(`a`) then enter(`b`). |
| **Edge cases** | Moving from a node to empty canvas fires leave(`a`). |

### REQ-EVENT-024 — Node secondary click

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | A secondary (right) click on a node shall fire `Options.OnSecondaryClick` with the node and the pointer event. |
| **Rationale** | Terminals have no context menu (Q-11). The host decides what a secondary click means. |
| **Acceptance** | Right-clicking a node fires the handler and does nothing else. |

---

## 4. Edge events

### REQ-EVENT-030 — OnEdgeClick

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnEdgeClick func(edge model.Edge, ev model.PointerEvent)` shall fire when an edge is clicked. |
| **Rationale** | Svelte Flow's `onEdgeClick`. |
| **Acceptance** | Clicking within `InteractionWidth` of the edge's path fires it. |

### REQ-EVENT-031 — OnEdgePointerEnter / OnEdgePointerLeave

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | `Options.OnEdgePointerEnter` and `Options.OnEdgePointerLeave` shall fire when the hovered edge changes. |
| **Rationale** | Same change-only rule as REQ-EVENT-023. |
| **Acceptance** | The nearest edge within the interaction width is the hovered one. |

### REQ-EVENT-032 — Edge secondary click

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | A secondary click on an edge shall fire `Options.OnSecondaryClick` with the edge. |

---

## 5. Connection events

### REQ-EVENT-040 — OnConnectStart

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnConnectStart func(node model.Node, handle model.Handle, ev model.PointerEvent)` shall fire when a connection gesture starts. |
| **Rationale** | Svelte Flow's `onConnectStart`. |
| **Acceptance** | Fires once per connection gesture. |

### REQ-EVENT-041 — OnBeforeConnect

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnBeforeConnect func(conn model.Connection) (model.Connection, bool)` shall be consulted before a connection creates an edge. Returning `false` shall abort; returning a modified connection shall create the edge with the modified endpoints. |
| **Rationale** | Svelte Flow's `onBeforeConnect`, which can modify the edge. |
| **Acceptance** | A handler that rewrites the target creates the edge to the rewritten target. |
| **Edge cases** | A handler returning `false` suppresses the edge *and* the `OnConnect` event, but `OnConnectEnd` still fires. |

### REQ-EVENT-042 — OnConnect

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnConnect func(conn model.Connection)` shall fire after a connection has created an edge. |
| **Rationale** | Svelte Flow's `onConnect`. |
| **Acceptance** | Fires once per created edge. |
| **Edge cases** | The library creates the edge itself; the handler is an observation, not the mechanism. (This differs from React Flow, where the handler is responsible for adding the edge.) |

### REQ-EVENT-043 — OnConnectEnd

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnConnectEnd func(state model.ConnectionState)` shall fire when a connection gesture ends, whether it succeeded, was cancelled or was vetoed. |
| **Rationale** | Svelte Flow's `onConnectEnd`. Hosts use it to clean up. |
| **Acceptance** | The final state reports whether a target was reached and whether it was valid. |

---

## 6. Reconnect events

### REQ-EVENT-050 — OnReconnectStart / OnReconnectEnd

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnReconnectStart` and `Options.OnReconnectEnd` shall fire at the beginning and end of a reconnect gesture. |
| **Rationale** | Svelte Flow's `onReconnectStart` / `onReconnectEnd`. |

### REQ-EVENT-051 — OnBeforeReconnect

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnBeforeReconnect func(edge model.Edge, conn model.Connection) (model.Connection, bool)` shall be consulted before a reconnect is applied and may modify or veto it. |
| **Rationale** | Svelte Flow's `onBeforeReconnect`. |
| **Acceptance** | Returning `false` leaves the edge unchanged. |

### REQ-EVENT-052 — OnReconnect

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnReconnect func(edge model.Edge, conn model.Connection)` shall fire after a reconnect has been applied. |
| **Rationale** | Svelte Flow's `onReconnect`. |
| **Acceptance** | The edge passed to the handler is the updated edge. |

---

## 7. Selection events

### REQ-EVENT-060 — OnSelectionChange

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnSelectionChange func(nodes []model.Node, edges []model.Edge)` shall fire whenever the selection changes, for any reason. |
| **Rationale** | Svelte Flow's `onSelectionChange`. |
| **Acceptance** | Fires after a click, a rubber band, a keyboard select, a programmatic `SetSelection`, and a deletion that changes the selection. |
| **Edge cases** | A selection change that results in the same set does not fire. |

### REQ-EVENT-061 — OnSelectionDragStart / OnSelectionDrag / OnSelectionDragStop

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | These shall fire during a rubber-band selection gesture. |
| **Rationale** | Svelte Flow's `onSelectionDrag*`. |
| **Acceptance** | `OnSelectionDrag` fires on each pointer move during the gesture. |

---

## 8. Pane events

### REQ-EVENT-070 — OnPaneClick

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnPaneClick func(ev model.PointerEvent)` shall fire when empty canvas is clicked. |
| **Rationale** | Svelte Flow's `onPaneClick`. |
| **Acceptance** | A click that does not hit a node, edge or handle fires it. |
| **Edge cases** | A pane *drag* does not fire it. |

### REQ-EVENT-071 — OnSecondaryClick

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | `Options.OnSecondaryClick func(target model.SecondaryTarget, ev model.PointerEvent)` shall fire on a secondary (right) click over the canvas, a node or an edge. |
| **Rationale** | The terminal replacement for a context menu. |
| **Acceptance** | The target describes what was clicked (pane, node or edge). |

---

## 9. Viewport events

### REQ-EVENT-080 — OnMoveStart / OnMove / OnMoveEnd

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnMoveStart`, `Options.OnMove` and `Options.OnMoveEnd` shall fire when the viewport moves. |
| **Rationale** | Svelte Flow's `onMoveStart` / `onMove` / `onMoveEnd`. |
| **Acceptance** | A pan gesture fires start once, move many times, end once. A programmatic `SetViewport` fires `OnMove` once and no start/end. |
| **Edge cases** | A viewport change that does not change the viewport does not fire. |

---

## 10. Deletion events

### REQ-EVENT-090 — OnBeforeDelete

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnBeforeDelete func(nodes []model.Node, edges []model.Edge) (bool, []model.Node, []model.Edge)` shall be consulted before a deletion, and may either veto the whole deletion or return a filtered subset of the nodes and edges to delete. |
| **Rationale** | Svelte Flow's `onBeforeDelete`, which supports both aborting and filtering. Filtering is what lets a host protect, say, a trigger node while deleting the rest. |
| **Acceptance** | Returning `false` aborts and deletes nothing. Returning `true` with a subset deletes only the subset. |
| **Edge cases** | The filtered lists must be a subset of the original; anything else is treated as a veto. |

### REQ-EVENT-091 — OnDelete

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnDelete func(nodes []model.Node, edges []model.Edge)` shall fire after elements have been deleted, reporting exactly what was removed. |
| **Rationale** | Svelte Flow's `onDelete`. |
| **Acceptance** | The reported sets match the elements that were actually removed, after filtering. |
| **Edge cases** | Edges removed as a consequence of a node deletion are included. |

---

## 11. Validation

### REQ-EVENT-100 — IsValidConnection

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.IsValidConnection func(conn model.Connection) bool` shall be consulted whenever a connection gesture hovers a candidate target and whenever a connection completes. |
| **Rationale** | Svelte Flow's `isValidConnection`. |
| **Acceptance** | A validator that rejects all connections prevents edge creation and shows the invalid preview. |
| **Edge cases** | A nil validator accepts everything `ConnectionMode` permits. The validator is called on hover, so it must be cheap. |

---

## 12. Traceability

| Requirement | Svelte Flow equivalent |
| --- | --- |
| REQ-EVENT-001 | the whole `on*` prop list |
| REQ-EVENT-002 | (new — Go safety) |
| REQ-EVENT-003 | `onBeforeConnect` → `onConnect` ordering |
| REQ-EVENT-004…005 | (new) |
| REQ-EVENT-010 | `oninit` |
| REQ-EVENT-011 | `onFlowError` |
| REQ-EVENT-020 | `onNodeClick` |
| REQ-EVENT-021 | (new) |
| REQ-EVENT-022 | `onNodeDragStart` / `onNodeDrag` / `onNodeDragStop` |
| REQ-EVENT-023 | `onNodePointerEnter` / `onNodePointerLeave` (change-only) |
| REQ-EVENT-024 | `onNodeContextMenu` (replaced) |
| REQ-EVENT-030 | `onEdgeClick` |
| REQ-EVENT-031 | `onEdgePointerEnter` / `onEdgePointerLeave` |
| REQ-EVENT-032 | `onEdgeContextMenu` (replaced) |
| REQ-EVENT-040…043 | `onConnectStart` / `onBeforeConnect` / `onConnect` / `onConnectEnd` |
| REQ-EVENT-050…052 | `onReconnectStart` / `onBeforeReconnect` / `onReconnectEnd` / `onReconnect` |
| REQ-EVENT-060 | `onSelectionChange` |
| REQ-EVENT-061 | `onSelectionDrag*` |
| REQ-EVENT-070 | `onPaneClick` |
| REQ-EVENT-071 | `onPaneContextMenu` / `onNodeContextMenu` (replaced) |
| REQ-EVENT-080 | `onMoveStart` / `onMove` / `onMoveEnd` |
| REQ-EVENT-090/091 | `onBeforeDelete` / `onDelete` |
| REQ-EVENT-100 | `isValidConnection` |

---

## 13. Confirmed defaults

Confirmed 2026-11-30.

| Item | Value |
| --- | --- |
| Handlers per event | Exactly one (replaceable) |
| Handler payload | an immutable snapshot of the element |
| `OnNodePointerEnter` semantics | on change only |
| `OnDelete` payload | includes edges removed as a consequence |
| `OnConnect` mechanism | the library creates the edge; the handler observes |
| `OnBeforeDelete` power | may veto *and* filter |
| `OnBeforeConnect` power | may modify *and* veto |
| `OnSecondaryClick` target | a discriminated union: pane / node / edge |

## 14. Open questions still blocking this batch

None. Every question that touched this batch has been answered (Q-11, Q-13).

## 15. Revision log

| Version | Date | Change |
| --- | --- | --- |
| v0.1 | 2026-11-30 | Initial batch. Answers incorporated: handlers receive immutable snapshots; `OnBeforeDelete` may veto or filter; pointer enter/leave fire only on change; `OnBeforeConnect` may modify or veto. |
| v0.3 | 2026-11-30 | Defaults confirmed. |
| v1.0 | 2026-12-01 | Every handler fires now. The `Before*` handlers are consulted outside the lock, so a handler may call back into the store. |
