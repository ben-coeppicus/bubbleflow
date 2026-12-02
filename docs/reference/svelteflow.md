# 02 — Svelte Flow feature inventory

**Status:** Agreed v1.0
**Reference:** <https://svelteflow.dev> (Svelte Flow v2, `@xyflow/svelte`).
**Upstream source:** <https://github.com/xyflow/xyflow/tree/main/packages/svelte> and
`packages/system` (the framework-agnostic core, `@xyflow/system`).

This document is the **reference inventory**: what Svelte Flow can do. It is written
before we decide what *we* do, so that scope decisions in `04` are made against a
complete picture rather than a partial one.

Each item is tagged with a **TUI translation** note and a difficulty rating:

- **E** — easy / direct analogue
- **M** — medium, needs a deliberate design
- **H** — hard, needs a novel approach or is fundamentally different in a terminal
- **—** — has no meaningful terminal analogue (we still decide explicitly)

---

## 1. Core data model

### 1.1 `Node`

Fields (from the API reference):

| Field | Type | TUI translation | Diff |
| --- | --- | --- | --- |
| `id` | `string` | `ID string` | E |
| `position` | `XYPosition {x,y}` | `Position Point` (flow-space cells) | E |
| `data` | arbitrary | `Data any` | E |
| `sourcePosition` | `Position` (top/right/bottom/left) | `SourcePosition Position` | E |
| `targetPosition` | `Position` | `TargetPosition Position` | E |
| `hidden` | `bool` | `Hidden bool` | E |
| `selected` | `bool` | `Selected bool` | E |
| `dragging` | `bool` | `Dragging bool` | E |
| `draggable` / `selectable` / `connectable` / `deletable` | `bool` | pointer-to-bool tri-state (`*bool` to allow "inherit default") | E |
| `dragHandle` | CSS class selector | `DragHandle string` (matched against content tokens) | M |
| `width` / `height` | `number` | `Width`/`Height float64` in cells — **now essential**, since terminals cannot measure | E |
| `initialWidth` / `initialHeight` | `number` | `InitialWidth`/`InitialHeight` (pre-measurement size) | E |
| `parentId` | `string` | `ParentID string` | E |
| `zIndex` | `number` | `ZIndex int` | E |
| `extent` | `CoordinateExtent \| "parent" \| nil` | `Extent *Extent` with a `ParentExtent` sentinel | E |
| `expandParent` | `bool` | `ExpandParent bool` | E |
| `ariaLabel` | `string` | dropped (no ARIA) | — |
| `origin` | `NodeOrigin` (`[0,0]` top-left … `[1,1]` centre) | `Origin NodeOrigin` | E |
| `handles` | `NodeHandle[]` (computed) | `Handles []Handle` (computed) | E |
| `measured` | `{width,height}` | `Measured *Dimensions` | E |
| `resizing` | `bool` | `Resizing bool` | E |
| `type` | `string` (registry key) | `Type string` | E |
| `class` | CSS classes | `Style lipgloss.Style` | E |
| `style` | inline CSS | `Style lipgloss.Style` | E |
| `focusable` | `bool` | `Focusable bool` | E |
| `ariaRole` | `AriaRole` | dropped | — |
| `domAttributes` | escape hatch | dropped (no DOM) | — |

**Key difference:** `measured` exists in Svelte Flow because the DOM reports its own
size. In bubbleflow, size is *declared* by the user (or by a renderer). `measured`
becomes "the resolved size we computed", used for bounds and hit-testing.

### 1.2 `Edge`

| Field | Type | TUI translation | Diff |
| --- | --- | --- | --- |
| `id` | `string` | `ID string` | E |
| `type` | `EdgeType` (registry key) | `Type string` | E |
| `source` / `target` | `string` (node ids) | same | E |
| `sourceHandle` / `targetHandle` | `string \| null` | `*string` | E |
| `animated` | `bool` | `Animated bool` — dashed/marching glyphs | M |
| `hidden` | `bool` | `Hidden bool` | E |
| `deletable` / `selectable` | `bool` | `*bool` | E |
| `data` | arbitrary | `Data any` | E |
| `selected` | `bool` | `Selected bool` | E |
| `markerStart` / `markerEnd` | `EdgeMarkerType` | `MarkerStart`/`MarkerEnd` `*Marker` | E |
| `zIndex` | `number` | `ZIndex int` | E |
| `ariaLabel` | `string` | dropped | — |
| `interactionWidth` | `number` (invisible hit path) | `InteractionWidth float64` (cells) | E |
| `label` | `string` | `Label string` | E |
| `labelStyle` | `string` | `LabelStyle lipgloss.Style` | E |
| `style` | `string` | `Style lipgloss.Style` | E |
| `class` | CSS classes | `Style lipgloss.Style` | E |
| `focusable` | `bool` | `Focusable bool` | E |
| `ariaRole` | `AriaRole` | dropped | — |
| `domAttributes` | escape hatch | dropped | — |

### 1.3 Other core types

- `XYPosition {x,y}`, `XYZPosition`, `Dimensions {width,height}`, `Rect {x,y,width,height}`,
  `Box {x,y,width,height}`, `Transform {x,y,zoom}`.
- `Viewport {x, y, zoom}` — the "where am I looking" transform.
- `Connection {source, target, sourceHandle, targetHandle}` — minimal edge description.
- `NodeConnection = Connection & {edgeId}`.
- `Position` enum: `top | right | bottom | left`.
- `NodeOrigin`: `[0..1, 0..1]` pair — where the node's *anchor* sits relative to its box.
- `CoordinateExtent`: `[[minX,minY],[maxX,maxY]]`.
- `ConnectionMode`: `strict` (source→target only) | `loose` (any→any).
- `ConnectionState`: discriminated union — `NoConnection` | `ConnectionInProgress`
  (`from`, `fromHandle`, `fromPosition`, `fromNode`, `to`, `toHandle`, `toPosition`,
  `toNode`, `pointer`, `isValid`).
- `SelectionMode`: `full` | `partial` (box selection containment rule).
- `ZIndexMode`: `auto` | `basic` | `manual`.
- `PanOnScrollMode`: `free` | `vertical` | `horizontal`.
- `SnapGrid`: `[number, number]`.
- `Padding`: number | `"5%"` | `{top,right,bottom,left,x,y}`.
- `NodeHandle`: `{id, type: 'source'|'target', x, y, width, height}` — the computed
  rectangle of a handle.
- `HandleType`: `source` | `target`.
- `AriaLabelConfig` — dropped.

---

## 2. Components

### 2.1 `<SvelteFlow />` — the root

**Props (grouped as in the docs):**

*Viewport props*
| Prop | Default | TUI translation | Diff |
| --- | --- | --- | --- |
| `viewport` | — | `Viewport *Viewport` (controlled) | E |
| `initialViewport` | `{zoom:1, x:0, y:0}` | `InitialViewport Viewport` | E |
| `fitView` | — | `FitView bool` | E |
| `fitViewOptions` | `{padding:'5%'}` | `FitViewOptions` | E |
| `minZoom` | `0.5` | `MinZoom float64` — **must be ≥ 0** | E |
| `maxZoom` | `2` | `MaxZoom float64` | E |
| `snapGrid` | — | `SnapGrid *Point` | E |
| `onlyRenderVisibleElements` | `false` | `OnlyRenderVisibleElements bool` (culling) | E |
| `translateExtent` | infinite | `TranslateExtent *Extent` | E |
| `preventScrolling` | `true` | dropped (terminals have no page scroll) | — |
| `attributionPosition` | `'bottom-right'` | dropped / replaced by our own attribution | — |

*Node props*
| Prop | Default | TUI translation | Diff |
| --- | --- | --- | --- |
| `nodeOrigin` | `[0,0]` | `NodeOrigin Origin` | E |
| `nodesDraggable` | `true` | `NodesDraggable bool` | E |
| `nodesConnectable` | `true` | `NodesConnectable bool` | E |
| `nodesFocusable` | `true` | `NodesFocusable bool` | E |
| `nodeDragThreshold` | `1` | `NodeDragThreshold float64` (cells) | E |
| `nodeExtent` | infinite | `NodeExtent *Extent` | E |
| `elevateNodesOnSelect` | `true` | `ElevateNodesOnSelect bool` | E |

*Edge props*
| Prop | Default | TUI translation | Diff |
| --- | --- | --- | --- |
| `edgesFocusable` | `true` | `EdgesFocusable bool` | E |
| `elevateEdgesOnSelect` | `true` | `ElevateEdgesOnSelect bool` | E |
| `defaultMarkerColor` | — | `DefaultMarkerColor *color.Color` | E |
| `defaultEdgeOptions` | — | `DefaultEdgeOptions Edge` | E |

*Event handlers* — see §4.

*Connection-line props*
| Prop | Default | TUI translation | Diff |
| --- | --- | --- | --- |
| `connectionRadius` | `20` | `ConnectionRadius float64` (cells) | E |
| `connectionLineComponent` | — | `ConnectionLineStyle` / `ConnectionLineRenderer` | M |
| `connectionLineType` | `default` | `ConnectionLineType` | E |
| `connectionLineStyle` | — | `ConnectionLineStyle lipgloss.Style` | E |
| `connectionLineContainerStyle` | — | merged into the above | E |

*Interaction props*
| Prop | Default | TUI translation | Diff |
| --- | --- | --- | --- |
| `elementsSelectable` | `true` | `ElementsSelectable bool` | E |
| `autoPanOnConnect` | `true` | `AutoPanOnConnect bool` | E |
| `autoPanOnNodeDrag` | `true` | `AutoPanOnNodeDrag bool` | E |
| `autoPanOnSelection` | `true` | `AutoPanOnSelection bool` | E |
| `selectNodesOnDrag` | — | `SelectNodesOnDrag bool` | E |
| `panOnDrag` | `true` (or button array) | `PanOnDrag bool` / `PanOnDragButtons []MouseButton` | E |
| `selectionOnDrag` | `false` | `SelectionOnDrag bool` | E |
| `selectionMode` | `'full'` | `SelectionMode` | E |
| `panOnScroll` | `false` | `PanOnScroll bool` | E |
| `panOnScrollMode` | `"free"` | `PanOnScrollMode` | E |
| `zoomOnScroll` | `true` | `ZoomOnScroll bool` | E |
| `zoomOnPinch` | `true` | dropped (no pinch in a terminal) | — |
| `zoomOnDoubleClick` | `true` | `ZoomOnDoubleClick bool` | E |
| `connectionMode` | `'strict'` | `ConnectionMode` | E |
| `paneDragThreshold` | `1` | `PaneDragThreshold float64` | E |
| `zIndexMode` | `'basic'` | `ZIndexMode` | E |

*Keyboard props*
| Prop | Default | TUI translation | Diff |
| --- | --- | --- | --- |
| `deleteKey` | `'Backspace'` | `DeleteKey []string` | E |
| `selectionKey` | `'Shift'` | `SelectionKey []string` | E |
| `multiSelectionKey` | Meta / Ctrl | `MultiSelectionKey []string` | E |
| `zoomActivationKey` | Meta / Ctrl | `ZoomActivationKey []string` | E |
| `panActivationKey` | `'Space'` | `PanActivationKey []string` | E |
| `disableKeyboardA11y` | `false` | `DisableKeyboardA11y bool` | E |

*Style props* — `noPanClass`, `noDragClass`, `noWheelClass`. In a terminal there are
no CSS classes to inspect, so these become **content-token rules** on the node
renderer (e.g. a node may declare "this region is not draggable"). M/H — needs a
content model that can express regions.

### 2.2 `<SvelteFlowProvider />`
Context provider so a flow can be used across component boundaries. In Go there is
no component tree, so this becomes a plain pointer to a shared `*Store` that you can
pass around. **E** (trivially satisfied by Go).

### 2.3 Node components
- `DefaultNode` — a rounded box with the `data.label`.
- `InputNode` — box + a single target handle on the left.
- `OutputNode` — box + a single source handle on the right.
- `GroupNode` — a container frame, no label.
- Custom node types — arbitrary Svelte components.

**TUI:** built-in `default`, `input`, `output`, `group` renderers plus a registry
`map[string]NodeRenderer`. A `NodeRenderer` renders a node into a cell buffer and
reports its size. **E/M**.

### 2.4 `<Handle />`
Props: `type` (`source`/`target`), `position` (`top|right|bottom|left`), `id`,
`style`, `isConnectable`, `isConnectableStart`/`End`, `connectionMode`.

**TUI:** handles are declared on the node (`Node.Handles`) or auto-derived from
`sourcePosition`/`targetPosition` (like `input`/`output` nodes). Each has an id, a
type, a position side, and an offset along that side. Rendered as a small glyph
(`●`/`○`/`◆`). Hit-test radius = `connectionRadius`. **E**.

### 2.5 Edge components
- `BaseEdge` — the shared SVG path + optional label + markers.
- `BezierEdge` (default) — cubic bezier between handles.
- `StraightEdge` — straight line.
- `StepEdge` — orthogonal with a single mid-point bend.
- `SmoothStepEdge` — orthogonal with rounded corners.
- Custom edge types.

**TUI:** path maths is portable verbatim (`@xyflow/system` computes the same
control points). Only the *rasterisation* differs. **M** — see `07`.

> **One divergence.** Svelte Flow's default edge is a bezier; ours is the
> orthogonal `StepEdge`, because a terminal is a grid of cells and a curve can
> only be drawn on a grid as a staircase of diagonal glyphs. The bezier is
> still available by naming the type `"bezier"`. See REQ-RENDER-031a.

### 2.6 `<EdgeLabel />`
A positioned label. In Svelte Flow the label is rendered at the edge's midpoint with
an optional background pill.

**TUI:** text drawn at the edge midpoint, with an optional background style.
**E**.

### 2.7 `<EdgeReconnectAnchor />`
A draggable anchor at an edge endpoint that lets the user re-attach the edge.

**TUI:** an interactive glyph at the edge endpoint; dragging it starts a reconnect
gesture. **M**.

### 2.8 `<NodeResizer />` / `<NodeResizeControl />`
Props: `isVisible`, `minWidth`, `minHeight`, `color`, `handleStyle`, `lineStyle`,
`keepAspectRatio`, `shouldResize`, `onResizeStart/End`. Variants: `control` (dots),
`line` (lines), `variant`.

**TUI:** resize handles are corner cells of the node; dragging them resizes in whole
cells (optionally with a modifier for fine steps). **M**.

### 2.9 `<NodeToolbar />` / `<EdgeToolbar />`
Floating toolbars that appear above a selected node/edge, positioned relative to it
and flipped to stay on screen.

**TUI:** an overlay region anchored to the node, clipped to the canvas.
**E/M**.

### 2.10 `<MiniMap />`

> **Excluded from bubbleflow.** See REQ-OUT-011 in
> [`requirements/10-out-of-scope.md`](../requirements/10-out-of-scope.md). The
> inventory below is kept for reference and for the porting guide.

Props: `nodeColor`, `nodeStrokeColor`, `nodeStrokeWidth`, `nodeBorderRadius`,
`maskColor`, `pannable`, `zoomable`, `position`, `width`, `height`, `offsetScale`,
`inversePan`.

**TUI:** a small rectangle in a corner; node rects drawn scaled to fit; viewport
rect drawn as an outline; click/drag to move the viewport.
**M** (the *inverse* viewport mapping needs care) — but **not implemented**.

### 2.11 `<Background />`
Variants: `dots`, `lines`, `cross`. Props: `gap`, `size`, `color`, `offset`,
`bgColor`, `variant`, `patternColor`.

**TUI:** fill the empty cells with a pattern. `dots` → `·`, `lines` → `│`/`─`,
`cross` → `┼`-ish. **E**.

### 2.12 `<Controls />`
Buttons: zoom-in, zoom-out, fit-view, lock (toggle interactivity). Props:
`showZoom`, `showFitView`, `showInteractive`, `position`, `orientation`.

**TUI:** a row of button glyphs in a corner; clickable with the mouse, and
keyboard-reachable. **E**.

### 2.13 `<Panel />`
A positioned overlay region: `top-left`, `top-center`, `top-right`, `bottom-left`,
`bottom-center`, `bottom-right`, `center-left`, `center-right`.

**TUI:** same nine positions, realised as cell-grid overlays. **E**.

### 2.14 `<ViewportPortal />`
Renders children inside the viewport transform, so they pan/zoom with the graph.

**TUI:** an overlay layer that is transformed with the viewport. **E**.

### 2.15 `<Attribution />`
The "React Flow" badge. Dropped or replaced.

### 2.16 `<A11yDescriptions />`
Screen-reader descriptions. Dropped.

---

## 3. Hooks

| Hook | Purpose | TUI analogue | Diff |
| --- | --- | --- | --- |
| `useSvelteFlow()` | imperative API: `addEdge`, `fitView`, `setCenter`, `setViewport`, `zoomIn`, `zoomOut`, `getZoom`, `getViewport`, `panBy`, `fitBounds`, `updateNodeInternals`, `setMinZoom`, `setMaxZoom`, `setTranslateExtent`, `unselectNodesAndEdges`, `addSelectedNodes`, `addSelectedEdges`, `handleNodeSelection`, `handleEdgeSelection`, `moveSelectedNodes` | `*Store` methods | E |
| `useSvelteFlowStore()` | the raw reactive store | `*Store` | E |
| `useNodes()` / `useEdges()` | current collections | `Store.Nodes()` / `Store.Edges()` | E |
| `useNode(id)` / `useEdge(id)` | one element | `Store.Node(id)` / `Store.Edge(id)` | E |
| `useNodesData()` | just the `data` payloads | `Store.NodeData()` | E |
| `useNodeConnections()` | per-node connect/disconnect events | `OnConnect` / `OnDisconnect` callbacks | E |
| `useConnection()` | live connection-in-progress state | `Store.ConnectionState()` | E |
| `useInternalNode()` | a node with computed internals | `Store.InternalNode(id)` | E |
| `useNodesInitialized()` | all nodes measured? | `Store.NodesInitialized()` | E |
| `useUpdateNodeInternals()` | force re-measure | `Store.UpdateNodeInternals(ids)` | E |
| `useOnSelectionChange()` | selection change subscription | `OnSelectionChange` callback | E |

---

## 4. Event system

### General
- `oninit()` — flow finished initialising.
- `onflowerror(id, message)` — internal error surfaced instead of throwing.
- `ondelete({nodes, edges})` — user deleted elements.
- `onbeforedelete({nodes, edges})` — may abort / filter the deletion.

### Nodes
- `onnodeschange(changes)` — called *before* nodes are updated; can modify changes.
- `onnodeclick({node, event})`
- `onnodedragstart({node, event})`, `onnodedrag`, `onnodedragstop`
- `onnodepointerenter/move/leave({node, event})`
- `onnodecontextmenu({node, event})`

### Edges
- `onedgeschange(changes)`
- `onedgeclick({edge, event})`, `onedgecontextmenu`
- `onedgepointerenter/leave`
- `onreconnect(oldEdge, newConnection)`, `onreconnectstart`, `onreconnectend`,
  `onbeforereconnect(oldEdge, newConnection)`

### Selection
- `onselectionchange({nodes, edges})`
- `onselectionclick({nodes, event})`, `onselectioncontextmenu`
- `onselectiondragstart/drag/dragstop({nodes, event})`
- `onselectionstart(event)`, `onselectionend(event)`

### Pane
- `onpaneclick({event})`, `onpanecontextmenu`
- `onmovestart/onmove/onmoveend(viewport)`

### Connections
- `onconnect(connection)`, `onconnectstart(event, params)`, `onconnectend(event, state)`
- `onbeforeconnect(connection)` — modify the newly created edge.
- `isvalidconnection(edge|connection) -> bool`

### TUI translation notes
- `event` (a DOM `MouseEvent`) has no terminal analogue. We replace it with a
  `PointerInfo` struct: `{Button, X, Y, Modifiers, ClickCount, ScreenX, ScreenY}`.
  Context-menu events have no terminal analogue at all; we drop them unless we
  define a "secondary click" convention.
- `onnodeschange` / `onedgeschange` are the trickiest. Svelte Flow's model is
  *controlled*: the parent owns `nodes`/`edges` and applies changes. In Go we
  prefer the opposite (the store owns the state) but we still want the *change
  stream* for observability and for undo/redo. Design decision in `03`/`09`.

---

## 5. Utilities

| Utility | Purpose | TUI analogue | Diff |
| --- | --- | --- | --- |
| `addEdge(connection, edges)` | append an edge, generating an id if needed | same, in Go with `Edge.ID` generation | E |
| `getBezierPath({sourceX,sourceY,sourcePosition,targetX,targetY,targetPosition,curvature})` | path + label coordinates | same | E |
| `getSmoothStepPath({...borderRadius,offset})` | path + label coordinates | same | E |
| `getStraightPath({...})` | path + label coordinates | same | E |
| `getEdgeCenter` / `getBezierEdgeCenter` | midpoint of an edge | same | E |
| `getNodesBounds(nodes)` | bounding box of nodes | same | E |
| `getViewportForBounds(bounds, width, height, minZoom, maxZoom)` | viewport that frames bounds | same | E |
| `getIncomers(nodeId, edges)` | nodes with edges into `nodeId` | same | E |
| `getOutgoers(nodeId, edges)` | nodes with edges out of `nodeId` | same | E |
| `getConnectedEdges(nodeId, edges)` | edges touching `nodeId` | same | E |
| `isNode` / `isEdge` | type guards | Go: no-op / removed (compile-time safety) | E |

---

## 6. Advanced features present in Svelte Flow

| Feature | Description | TUI translation | Diff |
| --- | --- | --- | --- |
| **Subflows** | Nodes with `parentId`; children are positioned relative to the parent; parent frames resize to fit (`expandParent`); nested subflows supported. | Same semantics, but the parent frame must be explicitly sized or auto-sized to children. | M |
| **Selection box** | Rubber-band selection with `full`/`partial` containment; separate `SelectionMode` per axis in some versions. | Same; containment tested against node rects. | E |
| **Multi-selection** | Ctrl/Cmd-click to toggle, Shift-click to extend. | Same, with configurable modifier keys. | E |
| **Keyboard node movement** | Arrow keys nudge the focused node (Svelte Flow: `moveSelectedNodes`). | Same, with a configurable step and modifier for larger steps. | E |
| **Focus cycling** | Tab cycles node focus, Enter selects. | Same; needs a focus ring rendered on the canvas. | E |
| **Drag-and-drop creation** | Drop a node from an external palette onto the canvas. | Not directly applicable (no OS drag-drop), but "add node at cursor" is. | M |
| **Drop edge on node** | Dropping an edge onto a node creates a connection. | Same, as a gesture. | M |
| **Auto-layout** | Users plug in dagre / ELK.js. | `Layout` interface; optional built-in layered layout. | M |
| **Contextual zoom** | "Zoom in on selection" / "zoom to fit". | Same (`focus`, `fitView`). | E |
| **Pan on drag / scroll** | Multiple pan triggers. | Same, mapped to mouse buttons and wheel. | E |
| **Proximity connect** | Connect by dragging near a node. | Same, via `connectionRadius`. | E |
| **Easy connect** | Click handle → click handle. | Same (`clickConnect`). | E |
| **Connection limit** | Cap connections per handle. | Same (validation callback). | E |
| **Delete-middle-node** | Deleting a node can also remove/reconnect its edges. | Same (deletion policy). | E |
| **Node collision** | Layout engines push overlapping nodes apart. | Out of scope (layout). | — |
| **Freehand / lasso / eraser (whiteboard)** | Whiteboard-style drawing tools in the examples. | Not a core Svelte Flow feature; out of scope. | — |
| **Download image** | `toPng`/`toSvg` export. | Out of scope; maybe a text/SVG export later. | — |
| **Node position animation** | Animate nodes to new positions. | Possible via interpolation ticks. | M |
| **Transitions** | Svelte transition directives on nodes/edges. | Could be done with per-frame rendering. | M |

---

## 7. Conceptual differences that need explicit decisions

1. **Measurement.** Browser measures; terminal declares. *Decision:* node size is
   declared by the user (`Width`, `Height`) or reported by a custom renderer.
2. **Text scaling.** Browser scales text with the SVG transform; terminals cannot.
   *Decision:* node text is rendered at 1× only; below `zoomTextThreshold` only the
   frame is drawn.
3. **Sub-pixel geometry.** Browser has sub-pixel paths; terminal cells are 1 unit.
   *Decision:* geometry is computed in float cells, rasterised to integer cells, and
   conflicts resolved by a documented priority.
4. **Controlled vs. uncontrolled state.** React/Svelte components are controlled from
   above. Go has no such constraint.
   *Decision:* the store owns the state; the host app mutates through it and
   observes via callbacks.
5. **Change events.** Svelte Flow emits fine-grained changesets. Go's idioms favour
   coarse "here is the new state" notifications, but the changeset stream is valuable
   for undo/redo and for diffing.
   *Decision:* expose *both* — a coarse `OnChange` and a fine-grained changeset
   stream.
6. **Mouse precision.** One cell ≈ 8–9 px wide but ~17 px tall. Drag precision is
   poor. *Decision:* keyboard nudging, snap-to-grid and generous hit radii mitigate.
7. **Focus and modality.** Browsers have real focus/tab order; terminals have a
   single cursor and app-defined focus. *Decision:* bubbleflow owns a focus model
   (focused node id) and exposes it, but the host app owns terminal-wide modality.
8. **No ARIA / no DOM.** Accessibility is delivered as a complete keyboard model and
   documented behaviour instead.

---

## 8. Parity summary table

| Area | Svelte Flow surface | Verdict for bubbleflow |
| --- | --- | --- |
| Data model | Node, Edge, handles, viewport, extents | Full parity, adjusted for cells |
| Viewport | pan, zoom, fitView, setCenter, setViewport, zoomIn/Out, translateExtent, min/max zoom | Full parity |
| Node interaction | drag, multi-select, delete, focus, keyboard nudge, resize, connect | Full parity, keyboard-first |
| Edge interaction | connect by drag, connect by click, reconnect, select, delete | Full parity |
| Selection | rubber band, full/partial, multi-select | Full parity |
| Built-in node types | default, input, output, group | Full parity |
| Built-in edge types | bezier, straight, step, smoothstep | Full parity (different raster; the default is `step`, not `bezier`) |
| Overlays | Background, Controls, Panel, Node/EdgeToolbar | Full parity (MiniMap **excluded** — REQ-OUT-011) |
| Resize | NodeResizer | Parity (integer cells) |
| Subflows | parentId, expandParent, nesting | Parity with explicit sizing |
| Layout | external (dagre/elk) | Interface only |
| Export | PNG/SVG | Out of scope v1 |
| Whiteboard extras | freehand, lasso, eraser | Out of scope |
| Accessibility | ARIA, focus management | Keyboard model instead |
| Styling | CSS, utility classes, themes | Lip Gloss styles + themes |
