# Batch 05 — Pointer & keyboard interaction

**Status:** Agreed v1.1
**Area:** `INPUT`, `KEYS`
**Depends on:** batch 02 (gesture state machine), batch 03 (viewport), ADR-0001 (the engine is framework-free)

Everything the user can do, and precisely what the engine does about it. This
batch is the largest behavioural surface of the library; conflicting gestures are
the usual source of bugs, so precedence is specified explicitly.

---

## 1. The pointer event model

### REQ-INPUT-001 — The engine speaks only `model.PointerEvent`

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The gesture state machine shall be driven exclusively by `model.PointerEvent` values. No Bubble Tea type shall appear in the `model` or the `engine` package. |
| **Rationale** | Makes the engine testable without a terminal and reusable from another TUI stack. |
| **Acceptance** | The `model` and `engine` packages' import graphs contain no dependency on `charm.land/bubbletea/v2`. A test can drive a full drag with two struct literals. |
| **Edge cases** | None. |

### REQ-INPUT-002 — The pointer event type

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `model.PointerEvent` shall carry `Kind` (`PointerDown`, `PointerUp`, `PointerMove`, `PointerWheel`, `PointerDoubleClick`), `Button` (`MouseLeft`, `MouseMiddle`, `MouseRight`), position `X, Y` in screen cells, a `Modifiers` bitmask (`ModShift`, `ModAlt`, `ModCtrl`, `ModSuper`), a click `Count`, and a `Time`. |
| **Rationale** | A single normalised event type is the boundary between the adapter and the engine. |
| **Acceptance** | The type is exported and constructible with a struct literal. |
| **Edge cases** | `Count` is 1 for a single click and 2 for a double click; it is supplied by the adapter, not inferred by the engine. |

### REQ-INPUT-003 — Pointer position is screen space

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `PointerEvent.X`/`Y` shall be in screen cells; the engine shall convert to flow space internally using the current viewport. |
| **Rationale** | Terminals report cell positions; converting once inside the engine keeps every consumer consistent. |
| **Acceptance** | A pointer at screen `(10,5)` is compared against node rectangles transformed by the viewport. |

### REQ-INPUT-004 — Modifier semantics

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Shift` shall mean "additive / box-select", `Ctrl`/`Cmd` shall mean "toggle membership", `Alt` shall mean "precise" (suppress snapping and auto-pan), and `Space` shall mean "temporary pan". |
| **Rationale** | Svelte Flow's `selectionKey`, `multiSelectionKey`, `panActivationKey`. |
| **Acceptance** | `Shift+click` on a node adds it to the selection without clearing it; `Ctrl+click` toggles it. |
| **Edge cases** | `Shift` and `Ctrl` may be combined: `Shift+Ctrl+click` adds without toggling. |

### REQ-INPUT-005 — Configurable modifiers

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The key or modifier bound to each role shall be configurable via `Options` / `model.KeyMap`. |
| **Rationale** | Mac and PC keyboards differ; users have preferences. |
| **Acceptance** | `Options.MultiSelectionKey` may be set to `Ctrl` on a Mac. |
| **Edge cases** | Two roles may not be bound to the same key; the store shall reject that at construction with an error. |

---

## 2. Hit-testing

### REQ-INPUT-010 — Hit-test order

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | On a pointer-down, the engine shall resolve the topmost target in this order: chrome (controls, panels) → node resize corners → edge reconnect anchors → handles → nodes → edges → pane. |
| **Rationale** | A deterministic order prevents the ambiguous cases that plague graph editors. |
| **Acceptance** | A pointer over a node's resize corner resizes rather than moves. A pointer over a handle connects rather than selects the node. |
| **Edge cases** | A pointer over a node's *text* selects the node; the whole node box is its hit area. |

### REQ-INPUT-011 — Nodes are hit before edges

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | When a pointer is over both a node and an edge, the node shall win. |
| **Rationale** | Edges are thin and often pass under nodes; the user almost always means the node. |
| **Acceptance** | Clicking where an edge crosses a node selects the node. |
| **Edge cases** | None. |

### REQ-INPUT-012 — Topmost node wins

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | When several nodes overlap, the one drawn on top (highest `ZIndex`, then latest in insertion order) shall be hit. |
| **Rationale** | Consistent with the rendering order, so what you see is what you click. |
| **Acceptance** | Clicking an overlap selects the visually topmost node. |

### REQ-INPUT-013 — Edge hit-testing is distance-based

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | An edge shall be hit when the pointer is within `InteractionWidth` cells of its sampled path. |
| **Rationale** | Svelte Flow draws an invisible wide path for exactly this reason. |
| **Acceptance** | With `InteractionWidth: 2`, an edge can be clicked up to 2 cells away from its line. |
| **Edge cases** | The radius is measured in screen cells and does not change with zoom. The nearest edge wins when several are within range. |

### REQ-INPUT-014 — Handle hit-testing

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A handle shall be hit when the pointer is within `Options.ConnectionRadius` cells of the handle's screen position. |
| **Rationale** | Svelte Flow's `connectionRadius` (20 px). In cells the default must be small. |
| **Acceptance** | The default radius is 1 cell; the handle's own cell plus its immediate neighbours are hit. |
| **Edge cases** | Handles are tested before nodes, so a handle on a node's border is reachable. |

### REQ-INPUT-015 — The pane is the fallback

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A pointer-down that hits nothing else shall target the pane. |
| **Rationale** | Panning and rubber-band selection start there. |

---

## 3. Node dragging

### REQ-INPUT-020 — Press selects

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A pointer-down on a node shall select it, replacing the existing selection unless the additive or toggle modifier is held. |
| **Rationale** | Svelte Flow's click-to-select. |
| **Acceptance** | Clicking node `b` after selecting `a` selects only `b`. `Shift+click` on `b` selects `a` and `b`. `Ctrl+click` on `b` toggles `b` in and out. |
| **Edge cases** | A node with `Selectable == false` is not selected by clicking, but may still be dragged. |

### REQ-INPUT-021 — Drag moves the node

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Dragging a node shall move it by the pointer's delta in flow space. |
| **Rationale** | The core gesture of a graph editor. |
| **Acceptance** | Moving the pointer 10 cells right moves the node 10 flow-space cells right (scaled by 1/zoom). |
| **Edge cases** | A node with `Draggable == false` does not move. |

### REQ-INPUT-022 — Dragging moves the whole selection

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | When the dragged node is part of the selection, every selected node shall move by the same delta. |
| **Rationale** | Svelte Flow's multi-node drag. |
| **Acceptance** | Dragging one of three selected nodes moves all three identically. |
| **Edge cases** | Selected *edges* are not dragged; they follow their endpoints automatically. |

### REQ-INPUT-023 — The drag threshold

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A pointer-down followed by a release within `Options.NodeDragThreshold` cells shall be treated as a click, not a drag: the node shall not move. |
| **Rationale** | Svelte Flow's `nodeDragThreshold`. Distinguishes a click from a sloppy drag. |
| **Acceptance** | A 1-cell jitter on a click leaves the node exactly where it was. |
| **Edge cases** | A threshold of 0 means every movement counts as a drag. |

### REQ-INPUT-024 — Dragging respects the node's extent

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A dragged node shall be clamped so that its box stays within its `Extent`, and within `Options.NodeExtent` when set. |
| **Rationale** | Svelte Flow's `extent` and `nodeExtent`. |
| **Acceptance** | Dragging a node against the edge of its extent stops it there. |
| **Edge cases** | Snapping is applied *before* the extent clamp so the node never ends up outside its extent (REQ-VIEW-051). |

### REQ-INPUT-025 — Dragging respects the drag handle

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | When a node declares a `DragHandle` content token, a drag shall start only if the pointer-down was on that token. |
| **Rationale** | Svelte Flow's `dragHandle`. Lets a node contain interactive regions. |
| **Acceptance** | A node with a `grip` token cannot be dragged by its body. |

### REQ-INPUT-026 — Escape cancels a drag

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Pressing Escape during a node drag shall cancel the drag and restore the node's original position. |
| **Rationale** | Svelte Flow's `Esc` behaviour and a general expectation in editors. |
| **Acceptance** | The node returns exactly to its pre-drag position; the change set reflects that. |

---

## 4. Panning and selection

### REQ-INPUT-040 — The pane drag pans by default

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A left-button drag starting on empty canvas shall pan the viewport, unless the additive-selection modifier is held. |
| **Rationale** | Svelte Flow's default (`panOnDrag: true`, `selectionOnDrag: false`). Panning is the more frequent gesture. |
| **Acceptance** | Dragging on empty canvas moves the content with the pointer. `Shift+drag` on empty canvas draws a selection rectangle instead. |
| **Edge cases** | The pan delta is scaled by 1/zoom so the content tracks the pointer at the same speed at any zoom. |

### REQ-INPUT-041 — The pane drag threshold

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A pointer-down on the pane followed by a release within `Options.PaneDragThreshold` cells shall be a pane *click*, and shall not pan. |
| **Rationale** | Svelte Flow's `paneDragThreshold`. Distinguishes a click from a drag. |
| **Acceptance** | A click on empty canvas clears the selection and fires `OnPaneClick`. |

### REQ-INPUT-042 — Middle and right buttons always pan

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A drag with the middle or right mouse button shall pan the viewport regardless of `PanOnDrag`. |
| **Rationale** | Svelte Flow's `panOnDrag` accepts a button list, but middle/right panning is universally expected. |
| **Acceptance** | Right-dragging on a node pans rather than moving the node. |
| **Edge cases** | The right button may be claimed by the host for a secondary action; see REQ-INPUT-131. |

### REQ-INPUT-043 — Rubber-band selection

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A drag on empty canvas with the additive-selection modifier held shall draw a selection rectangle and select nodes as it moves. |
| **Rationale** | Svelte Flow's `selectionOnDrag` + `selectionKey`. |
| **Acceptance** | `Shift+drag` from one corner to another selects the nodes inside the rectangle. |
| **Edge cases** | The modifier may be swapped for a dedicated modifier key via the key map. |

### REQ-INPUT-044 — Selection containment

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.SelectionMode` shall determine whether a node is selected by `SelectionFull` (the node's box entirely within the rectangle) or `SelectionPartial` (any overlap). |
| **Rationale** | Svelte Flow's `selectionMode`. |
| **Acceptance** | In `SelectionFull` a node half-covered by the rectangle is not selected; in `SelectionPartial` it is. |
| **Edge cases** | The default is `SelectionFull`. |

### REQ-INPUT-045 — Selection replaces or adds

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A rubber-band selection shall replace the node selection, unless the toggle modifier is also held, in which case it shall add to it. |
| **Rationale** | Consistent with click behaviour. |
| **Acceptance** | `Shift+drag` replaces the selection; `Shift+Ctrl+drag` adds to it. |

### REQ-INPUT-046 — Edges are not rubber-band selected

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A rubber-band selection shall select nodes only. |
| **Rationale** | Svelte Flow's box selection selects nodes; edges follow from their endpoints. |
| **Acceptance** | Edges are never added to the selection by a rubber band. |

---

## 5. Connecting

### REQ-INPUT-060 — Starting a connection

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A pointer-down on a source handle shall start a connection; a pointer-down on a target handle shall start one in `ConnectionLoose` mode, and shall otherwise select the node. |
| **Rationale** | Svelte Flow's drag-to-connect. |
| **Acceptance** | Pressing a source handle and releasing over a target handle creates an edge. |
| **Edge cases** | A node with `Connectable == false` exposes no connectable handles. |

### REQ-INPUT-061 — The connection preview

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | While a connection is in progress, the engine shall maintain the source handle, the source node, the current pointer position and the currently hovered target handle. |
| **Rationale** | Svelte Flow's `useConnection()` state. |
| **Acceptance** | `Store.ConnectionState()` reports these during a drag. |

### REQ-INPUT-062 — Connection mode

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.ConnectionMode` shall be `ConnectionStrict` (source handles connect only to target handles) or `ConnectionLoose` (any handle connects to any handle). |
| **Rationale** | Svelte Flow's `connectionMode`. |
| **Acceptance** | In strict mode, releasing a source handle over another source handle cancels the connection. |
| **Edge cases** | The default is `ConnectionStrict`. |

### REQ-INPUT-063 — Validity

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.IsValidConnection func(model.Connection) bool` shall be consulted before a connection is completed; returning false shall cancel it. |
| **Rationale** | Svelte Flow's `isValidConnection`. |
| **Acceptance** | A validator that rejects all connections prevents every new edge. |
| **Edge cases** | A nil validator accepts everything except what `ConnectionMode` forbids. |

### REQ-INPUT-064 — The invalid preview

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | While hovering a target that would be rejected, the connection preview shall be drawn in the invalid style. |
| **Rationale** | Feedback before the gesture completes. |
| **Acceptance** | The preview changes colour over an invalid target. |

### REQ-INPUT-065 — Releasing outside a handle cancels

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Releasing a connection over anything other than a valid target handle shall cancel it without creating an edge. |
| **Rationale** | Svelte Flow's behaviour. |
| **Acceptance** | No edge is created and `OnConnectEnd` still fires, with the final state. |

### REQ-INPUT-066 — Self-connections

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A connection from a node to itself shall be permitted, and shall be subject to `Options.IsValidConnection` like any other connection. |
| **Rationale** | The host gets the last word. A self-loop is unusual but legitimate in some domain models, and the library should not silently forbid what a host has explicitly allowed. |
| **Acceptance** | With no validator, a self-connection is accepted. With a validator that rejects it, it is cancelled and shown as invalid. |
| **Edge cases** | A self-loop's routing is degenerate; the default renderer draws it as a short loop-back on the source handle's side. |
| **Notes** | Confirmed 2026-11-30. This reverses the earlier proposal to reject self-connections unconditionally. |

### REQ-INPUT-067 — Click-to-connect

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | When `Options.ClickConnect` is true, a pointer-down on a source handle shall start a connection that persists after release; a subsequent pointer-down on a target handle shall complete it. |
| **Rationale** | Svelte Flow's `clickConnect`. Useful when dragging is impractical. |
| **Acceptance** | Press source, press target → an edge is created. Pressing the source handle again, or Escape, cancels. |
| **Edge cases** | Click-to-connect and drag-to-connect are mutually exclusive modes of the same gesture. |

### REQ-INPUT-068 — The connection creates an edge

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A completed connection shall create an edge whose `Source`, `Target`, `SourceHandleID` and `TargetHandleID` come from the gesture, with `DefaultEdgeOptions` applied as defaults. |
| **Rationale** | Svelte Flow's `addEdge` plus `defaultEdgeOptions`. |
| **Acceptance** | A created edge inherits `Type`, `Animated`, `MarkerEnd` etc. from the defaults unless the connection specifies otherwise. |
| **Edge cases** | The edge's id is generated if not supplied (REQ-STORE-015). |

---

## 6. Reconnecting

### REQ-INPUT-080 — Reconnect gesture

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Dragging an edge's endpoint anchor shall start a reconnect gesture that behaves exactly like a connection drag. |
| **Rationale** | Svelte Flow's `<EdgeReconnectAnchor/>` and `onreconnect`. |
| **Acceptance** | Dragging the target end of an edge to another node's handle re-attaches the edge. |

### REQ-INPUT-081 — Reconnect replaces the endpoints

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A successful reconnect shall replace the edge's `Source`/`Target`/`SourceHandleID`/`TargetHandleID` rather than creating a new edge. |
| **Rationale** | The edge's identity, label and data must be preserved. |
| **Acceptance** | The edge's id is unchanged after a reconnect. |

### REQ-INPUT-082 — Reconnect may be vetoed

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.OnBeforeReconnect` shall be consulted before a reconnect is applied and may veto it. |
| **Rationale** | Svelte Flow's `onbeforereconnect`. |
| **Acceptance** | A veto leaves the edge unchanged. |

---

## 7. Resizing

### REQ-INPUT-100 — Resize handles

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | A node shall expose up to four resize corners; dragging one shall resize the node. |
| **Rationale** | Svelte Flow's `<NodeResizer/>`. |
| **Acceptance** | The bottom-right corner changes `Width` and `Height`. |
| **Edge cases** | Resize handles are only shown on the focused or selected node (REQ-RENDER-051). |

### REQ-INPUT-101 — Resize steps

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A resize shall change the node's size by whole cells, with `Alt` halving the step and `Shift` constraining the aspect ratio. |
| **Rationale** | Cells are the atomic unit of a terminal layout. |
| **Acceptance** | A resize never produces a fractional width. |

### REQ-INPUT-102 — Minimum size

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A node's size shall never fall below `MinWidth`/`MinHeight` (defaults 2 and 2, i.e. the frame alone). |
| **Rationale** | A zero-size node cannot be interacted with. |
| **Acceptance** | Dragging a corner past the minimum stops at the minimum. |

### REQ-INPUT-103 — Resizing reports the new size

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A completed resize shall update the node's `Width`/`Height` and emit the change set. |
| **Rationale** | The declared size is the source of truth (ADR-0004). |
| **Edge cases** | Resizing a node whose size was auto-measured switches it to a declared size. |

---

## 8. Wheel, double-click and secondary actions

### REQ-INPUT-120 — The wheel

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A wheel event over the canvas shall zoom (when `ZoomOnScroll`) or pan (when `PanOnScroll`), as specified in REQ-VIEW-040/041. |
| **Rationale** | Standard map interaction. |
| **Edge cases** | A wheel event over chrome is handled by the chrome. |

### REQ-INPUT-121 — Double click

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A double click on empty canvas shall zoom in by one step, anchored at the click position, when `ZoomOnDoubleClick` is enabled. |
| **Rationale** | Svelte Flow's `zoomOnDoubleClick`. |
| **Acceptance** | A double click on a node selects it and does not zoom. |

### REQ-INPUT-122 — Double-click detection belongs to the adapter

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The engine shall rely on the adapter's click count and shall not infer double clicks from timing. |
| **Rationale** | Terminals deliver click sequences; timing heuristics are fragile and untestable. |
| **Acceptance** | The `engine` package contains no time-based click detection. |

### REQ-INPUT-130 — Secondary action

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | The right mouse button shall be available to the host for a secondary action via `Options.OnSecondaryClick`. |
| **Rationale** | Terminals have no context menu, but a right-click can be surfaced however the host likes (Q-11). |
| **Acceptance** | A right-click on a node fires `OnSecondaryClick` with the node and the pointer position, and does nothing else. |
| **Edge cases** | Right-drag still pans, per REQ-INPUT-042. |

### REQ-INPUT-131 — The right button and panning coexist

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A right *click* shall be reported as a secondary action; a right *drag* shall pan. |
| **Rationale** | Both are useful and distinguishable by the drag threshold. |

---

## 9. Auto-pan

### REQ-INPUT-140 — Auto-pan during gestures

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | When `AutoPanOnNodeDrag`, `AutoPanOnConnect` or `AutoPanOnSelection` is enabled and the pointer is within `Options.AutoPanMargin` cells of the canvas edge, the viewport shall pan in that direction at `Options.AutoPanSpeed` cells per second while the gesture continues. |
| **Rationale** | Svelte Flow's `autoPanOn*`. Lets the user reach content outside the canvas. |
| **Acceptance** | Dragging a node to the right edge scrolls the canvas right. |

### REQ-INPUT-141 — Alt suspends auto-pan

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Holding `Alt` shall suspend auto-pan for the duration of the gesture. |
| **Rationale** | Precision escape hatch. |

### REQ-INPUT-142 — Auto-pan requires ticks

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Auto-pan shall be driven by the adapter's tick, not by the engine's own timer. |
| **Rationale** | Keeps the engine free of timers (REQ-VIEW-063). |
| **Acceptance** | The `engine` package has no ticker in the auto-pan path. |

---

## 10. Keyboard

### REQ-KEYS-001 — The key map

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | All keyboard bindings shall be defined in a `model.KeyMap` value, with a `DefaultKeyMap()` constructor. |
| **Rationale** | Every binding is discoverable and overridable in one place. |
| **Acceptance** | `KeyMap` has a field per action, each holding a list of key names. |

### REQ-KEYS-002 — Consumption

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The flow shall report whether it handled a key. Unbound keys shall never be consumed. |
| **Rationale** | Essential for embedding: the host must keep its own shortcuts. |
| **Acceptance** | `Handle(msg) (handled bool, cmd tea.Cmd)` returns `false` for an unbound key. |

### REQ-KEYS-003 — The default key map

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The default key map shall bind: `Delete`/`Backspace` → delete selection; `Tab`/`Shift+Tab` → cycle focus; `Enter`/`Space` → select focused; arrows → nudge; `Ctrl/Cmd+A` → select all; `Ctrl/Cmd+0` → fit view; `+`/`-` → zoom; `0` → reset zoom; `Shift+F` → focus selection; `Ctrl+G` → move the focus onto the chrome; `Esc` → clear selection / cancel gesture; `Q`/`Ctrl+C` → quit (REQ-KEYS-014). |
| **Rationale** | A complete keyboard model is the primary interaction path (Q-10). |
| **Acceptance** | Every action listed is reachable without a mouse. |
| **Notes** | `Ctrl+G` moves the focus onto the chrome, and cycles through the controls; `Enter` activates the focused one (REQ-CHROME-012). The key is separate from `Tab` so that the flow does not take `Tab` away from the host. See ADR-0015. |

### REQ-KEYS-004 — Focus cycling

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Tab` shall move keyboard focus to the next focusable element and `Shift+Tab` to the previous. |
| **Rationale** | Svelte Flow's `nodesFocusable`/`edgesFocusable` and Tab cycling. |
| **Acceptance** | Focus cycles through nodes in z-order, then edges. |
| **Edge cases** | Elements with `Focusable == false` are skipped. The focus indicator is always visible. |

### REQ-KEYS-005 — Selecting the focused element

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Enter` or `Space` shall select the focused element, replacing the selection; with the toggle modifier it shall toggle the focused element's membership. |
| **Rationale** | Svelte Flow's keyboard selection. |
| **Acceptance** | `Enter` on a focused node selects it. |

### REQ-KEYS-006 — Nudging

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The arrow keys shall move the selection by `KeyMap.MoveStep` cells; if no nodes are selected, the focused node shall move. `Shift` shall use `KeyMap.MoveStepLarge`. |
| **Rationale** | Precise placement when dragging is impossible; Svelte Flow's `moveSelectedNodes`. |
| **Acceptance** | With three nodes selected, an arrow key moves all three by one cell. With none selected, the focused node moves. |
| **Edge cases** | The nudge respects the node's extent and the snap grid. |

### REQ-KEYS-007 — Deleting

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Delete` and `Backspace` shall delete the selection. |
| **Rationale** | Terminals send different codes for the two keys; supporting both is safest. |
| **Acceptance** | Both keys delete. |
| **Edge cases** | `OnBeforeDelete` may veto (batch 06). Nodes with `Deletable == false` are skipped. |

### REQ-KEYS-008 — Select all

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | `Ctrl/Cmd+A` shall select every node and edge. |
| **Rationale** | Standard editor behaviour. |

### REQ-KEYS-009 — Escape

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Escape` shall cancel any in-progress gesture (drag, connection, reconnect, resize) and otherwise clear the selection. |
| **Rationale** | The universal "get me out of this". |
| **Acceptance** | Escape during a node drag restores the original position. |

### REQ-KEYS-010 — The host may disable bindings

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Any binding may be disabled by setting its key list to empty. |
| **Rationale** | The host may want `Tab` for its own focus traversal. |
| **Acceptance** | With `KeyMap.FocusNext` empty, `Tab` is not consumed by the flow. |

### REQ-KEYS-011 — Key names

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Key names shall use Bubble Tea's canonical key names (e.g. `"ctrl+a"`, `"shift+tab"`, `"+"`, `"esc"`) so that the key map is portable across adapters. |
| **Rationale** | The adapter translates; the engine compares names. |
| **Acceptance** | The `model` package defines the names but does not depend on Bubble Tea's key type. |

### REQ-KEYS-011a — Every pointer gesture has a keyboard equivalent

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Connecting, reconnecting and resizing shall each have a keyboard-driven mode: a key starts the mode, the focus moves to the target, and the same key completes it. |
| **Rationale** | The keyboard model has to stand on its own (REQ-QUAL-030): a terminal may have no mouse at all, and over SSH it often has none. A gesture that only the pointer can perform is a gesture some users cannot perform. |
| **Acceptance** | The connect key on a focused source node starts a connection; moving the focus to a target node and pressing the key again creates the edge. The resize key turns the arrow keys into a resize until the key is pressed again. |
| **Edge cases** | The mode belongs to the store, not to the pointer machine, because it has to survive the focus moving from one element to the next. Escape leaves the mode. |
| **Notes** | Implemented in `engine/keyboard_modes.go`. |

### REQ-KEYS-012 — Suspending the flow

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The adapter shall expose a way to suspend input handling, so the host can run a modal interaction (such as a Huh form) without the flow consuming keys. |
| **Rationale** | Modal overlays are the norm in TUIs (Q-24). |
| **Acceptance** | While suspended, `Handle` returns `false` for every key and the flow does not update. |

### REQ-KEYS-013 — The pointer moves the focus

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A pointer press on an element shall move the element focus onto it. |
| **Rationale** | The focus and the selection are separate concepts, but the pointer and the keyboard must leave the flow in the same state: `Tab` and then `Enter` selects *and* focuses an element, so a click has to do the same. Without it, a panel that shows the focused element — the inspector — is permanently empty for a mouse user. |
| **Acceptance** | Clicking a node focuses it. Clicking an edge focuses the edge. |
| **Edge cases** | An element with `Focusable == false` is not focused: the pointer and the keyboard agree on which elements can hold the focus. The chrome focus is cleared when the pointer works on the graph — the graph and the chrome do not hold the focus at the same time (REQ-CHROME-012). |
| **Notes** | The focus itself is introduced by REQ-KEYS-004. A pointer *click* on the canvas does not clear the focus, for the same reason `Escape` does not: the focus stays where it is until something moves it (REQ-KEYS-009). |

### REQ-KEYS-014 — Quitting

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The key map shall bind a *quit* key, and the flow shall report that the user asked the program to end. |
| **Rationale** | A program that cannot be left from the keyboard is a program that has to be killed. The binding belongs in the key map, because that is where every binding lives (REQ-KEYS-001), and the flow is what owns the keyboard. |
| **Acceptance** | The default key map binds `q` and `ctrl+c`. Pressing one of them ends the Bubble Tea program. A host may rebind or disable the binding (REQ-KEYS-010). |
| **Edge cases** | The request is sticky: it stays until the program ends. The key works while a gesture is in progress, so the user is never trapped in one. A suspended flow does not end the program — the host owns the keys while it is (REQ-KEYS-012). |
| **Notes** | The engine records the request and does not end anything: it has no program to end. The adapter turns the request into `tea.Quit`. The help bar does not show the binding: the bar lists the keys that act on the graph, and it is at the width limit already (REQ-CHROME-024). |

---

## 11. Traceability

| Requirement | Svelte Flow equivalent |
| --- | --- |
| REQ-INPUT-001…005 | (new — the engine's own event model) |
| REQ-INPUT-010…015 | Svelte Flow's internal hit-testing order |
| REQ-INPUT-020…026 | `onnodeclick`, `onnodedrag*`, `nodeDragThreshold`, `dragHandle`, `nodeExtent` |
| REQ-INPUT-040…046 | `panOnDrag`, `selectionOnDrag`, `selectionKey`, `selectionMode`, `paneDragThreshold` |
| REQ-INPUT-060…068 | `onconnect*`, `isValidConnection`, `connectionMode`, `connectionRadius`, `clickConnect` |
| REQ-INPUT-080…082 | `onreconnect*`, `onbeforereconnect`, `<EdgeReconnectAnchor/>` |
| REQ-INPUT-100…103 | `<NodeResizer/>`, `<NodeResizeControl/>` |
| REQ-INPUT-120…131 | `zoomOnScroll`, `panOnScroll`, `zoomOnDoubleClick` |
| REQ-INPUT-140…142 | `autoPanOnConnect`, `autoPanOnNodeDrag`, `autoPanOnSelection` |
| REQ-KEYS-001…003 | the keyboard props |
| REQ-KEYS-004…006 | `nodesFocusable`, `edgesFocusable`, `moveSelectedNodes` |
| REQ-KEYS-007 | `deleteKey` |
| REQ-KEYS-008 | (new) |
| REQ-KEYS-009 | Escape handling in Svelte Flow |
| REQ-KEYS-010…012 | `disableKeyboardA11y` (partial) |
| REQ-KEYS-013 | (new — the pointer moves the focus, so that the pointer and the keyboard agree) |
| REQ-KEYS-014 | (new — the program can be left from the keyboard) |

---

## 12. Confirmed defaults

Confirmed 2026-11-30.

| Item | Value | Note |
| --- | --- | --- |
| `ConnectionRadius` | `1` cell | Svelte Flow uses 20 px; a cell is far bigger. |
| `NodeDragThreshold` | `1` cell | |
| `PaneDragThreshold` | `1` cell | |
| `ConnectionMode` | `ConnectionStrict` | Matches Svelte Flow. |
| `SelectionMode` | `SelectionFull` | Matches Svelte Flow. |
| `MoveStep` | `1` cell | |
| `MoveStepLarge` | `5` cells | |
| `AutoPanMargin` | `2` cells | |
| `AutoPanSpeed` | `20` cells/second | |
| `PanOnDrag` | `true` (left button) | Middle and right always pan. |
| `ClickConnect` | `false` | Drag-to-connect is the primary mode. |
| `ElementsSelectable` | `true` | |
| Self-connections | permitted; the host's validator decides | |
| Pane drag | pans by default; box-select with the additive modifier | |
| Delete keys | both `Delete` and `Backspace` | |
| Arrow keys | move the whole selection; the focused node if nothing is selected | |

## 13. Open questions still blocking this batch

None. Every question that touched this batch has been answered (Q-10, Q-11,
Q-14, Q-16, Q-53).

## 14. Revision log

| Version | Date | Change |
| --- | --- | --- |
| v0.1 | 2026-11-30 | Initial batch. Answers incorporated: left acts / middle+right pan; pane drag pans by default with box-select on the modifier; both Delete and Backspace delete; arrows move the whole selection, or the focused node when nothing is selected. |
| v0.2 | 2026-11-30 | Defaults confirmed. Self-connections permitted, host decides. |
| v0.3 | 2026-11-30 | Q-14 resolved: node-level `DragHandle` tokens only. |
| v1.0 | 2026-12-01 | The chrome focus has its own key, `ctrl+g`; `Space` selects the focused element, and the pan-activation key is a *held* key that the adapter reports; `Ctrl/Cmd+A` and `Ctrl/Cmd+0` are bound alongside their plain counterparts. |
| v1.1 | 2026-12-02 | A pointer press moves the element focus onto the element that was pressed (REQ-KEYS-013). The pointer and the keyboard now leave the flow in the same state: `Tab` then `Enter` selects *and* focuses an element, and a click does the same. |
