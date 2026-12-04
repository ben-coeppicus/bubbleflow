# 06 — Interaction specification

**Status:** Agreed v1.0

This document defines *what the user does* and *what the engine does about it*.
It is deliberately explicit about precedence, because conflicting gestures are the
usual source of bugs in graph editors.

## 1. Pointer model

### 1.1 Events

The engine consumes a normalised pointer event, independent of Bubble Tea:

```go
type PointerEvent struct {
    Kind   PointerKind // Down, Up, Move, Wheel, DoubleClick
    Button MouseButton // Left, Middle, Right
    X, Y   float64     // screen space, in cells
    Mod    Modifiers   // Shift, Alt, Ctrl, Super
    Count  int         // click count (1 = single, 2 = double)
    Time   time.Time
}
```

Bubble Tea's `tea.MouseClickMsg` / `tea.MouseReleaseMsg` / `tea.MouseMotionMsg` /
`tea.MouseWheelMsg` are translated into this struct by the `tea` adapter. Because
the engine only speaks `PointerEvent`, it can be driven by tests or by a host
application's own input source.

**Cell coordinates, not pixels.** The terminal reports the cell under the cursor,
so the pointer's position is inherently quantised. Sub-cell precision is
unavailable; the engine therefore works in *cell* space and the flow-space
conversion happens after the quantisation.

### 1.2 Hit-testing order

On a pointer-down, the engine resolves the topmost target in this order:

1. Chrome overlays (controls, panels) — they capture the event.
2. Node resize corners (only for the focused/selected node).
3. Edge reconnect anchors.
4. Handles (of nodes in the topmost node under the cursor).
5. Nodes (topmost first, i.e. highest z-index, then latest in draw order).
6. Edges (nearest to the pointer within `InteractionWidth`).
7. The pane (empty canvas).

The first match wins.

### 1.3 Gesture table

| Target | Modifier | Gesture | Result |
| --- | --- | --- | --- |
| Node | — | press | Select node (replacing selection unless multi-select modifier is held) |
| Node | multi-select | press | Toggle node in selection |
| Node | — | drag | Move node (and selection) |
| Node | `DragHandle` token matched | drag | Move node; presses elsewhere on the node do not move it |
| Node corner | — | drag | Resize node |
| Handle (source) | — | press + drag | Start a connection from this handle |
| Handle (target) | — | press | Start a *target* connection (loose mode) / select |
| Edge endpoint | — | drag | Reconnect the edge |
| Edge | — | press | Select edge |
| Edge | — | drag | Pan the viewport (edges are not draggable) |
| Pane | — | press + drag | Pan (if `PanOnDrag` allows the button) or rubber-band select (if `SelectionOnDrag`) |
| Pane | — | double click | Zoom in (if `ZoomOnDoubleClick`) |
| Pane | — | wheel | Zoom (if `ZoomOnScroll`) or pan (if `PanOnScroll`) |
| Controls | — | press | Invoke the button's action |
| Controls | — | press | Invoke the button's action |
| Panel or toolbar | — | press | The host's `OnChromeClick` handler |

### 1.4 Modifier semantics

| Modifier | Meaning |
| --- | --- |
| `Shift` (configurable, default `SelectionBox`) | Rubber-band selection; additive selection when clicking nodes. |
| `Ctrl`/`Cmd` (configurable, default `MultiSelect`) | Toggle membership in the selection. |
| `Alt` | Reserved: suppress auto-pan and snap-to-grid (precise placement). |
| `Space` (configurable, default `PanActivation`) | Temporary pan mode regardless of `PanOnDrag`. |
| `Ctrl`/`Cmd` + wheel (configurable, default `ZoomActivation`) | Zoom even when `ZoomOnScroll` is off. |

`Shift` and `Ctrl`/`Cmd` may be used together: `Shift+Ctrl+click` adds to the
selection without clearing it.

### 1.5 Thresholds

- `NodeDragThreshold` (default 1 cell): a press-and-release under this distance is a
  *click*, not a drag. The node is not moved.
- `PaneDragThreshold` (default 1 cell): a press-and-release under this distance on
  the pane is a `PaneClick` and does not pan.

Both are measured in screen cells and are configurable.

### 1.6 Auto-pan

When `AutoPanOnNodeDrag`, `AutoPanOnConnect` or `AutoPanOnSelection` is enabled and
the pointer is within `autoPanMargin` (default 2 cells) of the canvas edge, the
viewport pans in that direction at `autoPanSpeed` cells/second while the gesture
continues. Auto-pan is suspended while `Alt` is held.

### 1.7 Connection gestures

Two connection styles are supported, matching Svelte Flow:

- **Drag** (`clickConnect = false`): press a source handle, drag, release over a
  target handle.
- **Click** (`clickConnect = true`): press a source handle (connection starts and
  the gesture "sticks"), then press a target handle to complete. Pressing the
  source handle again, or pressing `Esc`, cancels.

During a connection the engine maintains:

```go
type ConnectionState struct {
    InProgress bool
    From       Point        // flow space
    FromHandle model.Handle
    FromNode   model.Node
    FromPos    model.Position
    To         Point        // flow space, follows the pointer
    ToHandle   *model.Handle
    ToNode     *model.Node
    ToPos      *model.Position
    IsValid    *bool        // nil == "not over a handle"
    Pointer    Point        // screen space
}
```

The validity of the *current* target is evaluated on every move using
`IsValidConnection`, `ConnectionMode`, `Connectable` flags and handle types.

On release over a valid target, the engine:

1. builds a `model.Connection{Source, Target, SourceHandleID, TargetHandleID}`,
2. calls `OnBeforeConnect` (which may modify it or return nil to abort),
3. creates the edge (with `DefaultEdgeOptions` applied as defaults),
4. emits `OnConnect`.

`OnConnectEnd` always fires, with the final connection state, even if cancelled.

### 1.8 Reconnection

Dragging an edge's endpoint enters the *reconnect* gesture: it behaves exactly
like a connection drag, except that on success the existing edge's
`Source`/`Target`/`SourceHandleID`/`TargetHandleID` are replaced rather than a new
edge being created. `OnBeforeReconnect` may veto/modify; `OnReconnect` receives
the old edge and the new connection.

### 1.9 Resize

A node may expose up to four resize corners (all by default). Dragging a corner
changes the node's `Width`/`Height`:

- The step is 1 cell.
- `Shift` constrains to the aspect ratio of the original node.
- `Alt` halves the step (fine resize).
- `MinWidth`/`MinHeight` are enforced per node type.

## 2. Keyboard model

### 2.1 Focus

The flow owns a *focused element* (node or edge id) distinct from the
*selection*. Focus is shown with a distinct style: the focused node's border
takes the focus colour and its title takes the focus style.

- `Tab` → next focusable element; `Shift+Tab` → previous.
- Focus order: nodes in z-order, then edges.
- Elements that are not `Focusable` are skipped.
- `Enter`/`Space` → select the focused element (replacing the selection).
- The multi-select modifier + `Enter` → toggle the focused element's membership.

A pointer press moves the focus onto the element that was pressed, so that
the pointer and the keyboard leave the flow in the same state: `Tab` and then
`Enter` selects *and* focuses an element, and a click does the same
(REQ-KEYS-013). A press on the canvas does not clear the focus, for the same
reason `Escape` does not — the focus stays where it is until something moves
it.

The flow **never** takes focus away from the host application: if the host wants
`Tab` for its own focus traversal, it can disable `FocusNext` in the `KeyMap`.

### 2.1a The chrome's own focus

The chrome — the zoom controls — has a focus of its own, because the controls
have to be reachable from the keyboard (REQ-CHROME-012).

- `Ctrl+G` → move the focus onto the chrome; pressing it again cycles through
  the controls.
- `Enter` → activate the focused control.
- The element focus gives way to the chrome focus, and comes back when the
  chrome focus is cleared.

The key is separate from `Tab` on purpose: `Tab` cycles the elements, so that a
host that uses `Tab` for its own traversal is not interrupted. See ADR-0015.

### 2.2 Movement

Arrow keys move the focused node by `MoveStep` (default 1 cell). If several nodes
are selected, all of them move together. `Shift`+arrow uses `MoveStepLarge`
(default 5 cells). Movement respects `Extent`, `NodeExtent` and `SnapGrid`.

### 2.3 Deletion

`Delete`/`Backspace` deletes the selection:

1. `OnBeforeDelete` is called with the nodes and edges to be removed. It may
   return `false` (abort) or a filtered set.
2. `Deletable == false` elements are excluded.
3. Removing a node also removes its incident edges.
4. `OnDelete` is called with what was actually removed.

### 2.4 Viewport keys

| Keys | Action |
| --- | --- |
| `+` / `=` | Zoom in |
| `-` | Zoom out |
| `0` | Reset zoom to 1 (keeping the centre) |
| `1` / `f` | Fit view |
| `F` (Shift+f) | Focus/zoom to the current selection |
| `Ctrl/Cmd+A` | Select all |
| `Esc` | Clear the selection / cancel an in-progress connection |
| `Ctrl/Cmd+0` | Fit view (alias) |
| `Ctrl+G` | Move the focus onto the chrome |

All of these are configurable and individually disableable.

### 2.5 Quitting

`Q` and `Ctrl+C` ask the program to end. The binding lives in the key map
(`KeyMap.Quit`), like every other binding, and a host may rebind it or set
it to an empty list to keep the key for itself.

The engine does not end anything: it records the request
(`Store.QuitRequested()`), because it has no program to end. The adapter
turns the request into Bubble Tea's `tea.Quit`.

The help bar does not show the binding. The bar lists the keys that act on
the graph, and it is at the width limit already; the quit key is documented
here and in the key map itself.

### 2.6 Event consumption

`Handle(msg)` returns `(handled bool, cmd tea.Cmd)`. The flow handles a key only
if it is bound in the `KeyMap`. Unbound keys are never consumed, so host apps can
keep their own shortcuts. This is essential for embedding.

## 3. Focus & modality between host and flow

| Concern | Owner |
| --- | --- |
| Terminal cursor position/visibility | Host |
| Which pane has keyboard focus | Host |
| Flow-internal focus (focused node) | Flow |
| Modality (e.g. a text input open) | Host — it should stop forwarding keys to the flow |

The `tea` adapter exposes `Enabled bool` (or `Suspend()`/`Resume()`) so a host can
temporarily stop the flow from consuming input — for example while a modal text
prompt is open.

## 4. Sequence diagram — dragging a node

```
User            Adapter            Core(store)          Renderer
 │  press        │                   │                     │
 │──────────────▶│ PointerEvent{Down}│                     │
 │               │──────────────────▶│ hit-test → node id  │
 │               │                   │ select node        │
 │               │                   │ dragState=Dragging  │
 │  move         │                   │                     │
 │──────────────▶│ PointerEvent{Move}│                     │
 │               │──────────────────▶│ new position       │
 │               │                   │ (clamp/snap/extent) │
 │  release      │                   │                     │
 │──────────────▶│ PointerEvent{Up}  │ dragState=Idle      │
 │               │                   │ emit ChangeSet      │
 │               │                   │                     │
 │               │  (next frame)     │────────────────────▶│ render
```

## 5. Edge cases to be specified by tests

| Case | Expected behaviour |
| --- | --- |
| Drag a node while it is being resized | Resize wins; the drag is ignored |
| Press a node, then press `Esc` mid-drag | The drag is cancelled and the node returns to its original position |
| Drop a connection on a node with no handles | The connection is cancelled |
| Drop a connection on an incompatible handle (strict mode) | Invalid styling during the drag; cancelled on release |
| Drag a node outside the canvas | The node follows the pointer, clamped to the canvas bounds by default |
| Drag a node into a group | The parent is set if the group's `parentID` semantics allow it (see Q-09) |
| Click the pane while a node is selected | Selection is cleared (unless the multi-select modifier is held) |
| Wheel over a node | Zooms the viewport, does not scroll the node |
| Resize a node to zero | Clamped to `MinWidth`/`MinHeight` |
| Remove a node that is the target of edges | Incident edges are removed too |
| Add an edge referencing a missing node | The edge is stored as dangling and reported via `OnError` |
