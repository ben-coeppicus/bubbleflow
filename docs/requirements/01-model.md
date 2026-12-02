# Batch 01 — Data model

**Status:** Agreed v1.0
**Area:** `MODEL`
**Depends on:** ADR-0003 (Lip Gloss in the model), ADR-0004 (node sizing), ADR-0005 (zoom model)

This batch defines every value type the library exposes: nodes, edges, handles,
markers, and the geometry primitives they use. Everything here is a plain value
type — no behaviour beyond constructors and small accessors — so that users can
build graphs with struct literals.

---

## 1. Geometry primitives

### REQ-MODEL-001 — Core geometry types

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall provide `Point`, `Dimensions`, `Rect` and `Origin` as comparable value types with float64 fields, plus `Extent` for bounds. |
| **Rationale** | Every coordinate in the system is a float in **cell units**. A single consistent set of primitives avoids conversion bugs and makes the public API learnable. |
| **Acceptance** | `Point{X, Y}`, `Dimensions{Width, Height}`, `Rect{X, Y, Width, Height}`, `Origin{X, Y}` exist and are comparable with `==`. `Extent{MinX, MinY, MaxX, MaxY}` exists. `Rect` provides `Contains`, `Intersects`, `Union`, `Center`, `Grow`, `Inset`. |
| **Edge cases** | `Rect` with zero or negative width/height is legal but `Contains` always returns false for it. `Union` of two empty rects returns the zero rect. |
| **Notes** | `Rect` deliberately mirrors `image.Rectangle`'s *shape* but uses float64 and an origin-relative layout rather than min/max corners. |

### REQ-MODEL-002 — Coordinate units are cells, not pixels

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | All public coordinates, sizes and distances shall be expressed in terminal **cells** (one cell ≈ one character column), never in pixels. |
| **Rationale** | The browser original is pixel-based. Carrying pixels into a terminal would require a global "pixels per cell" factor, which is terminal-dependent (cell aspect ratio ≈ 1:2.2) and would make geometry non-portable. |
| **Acceptance** | No public API accepts or returns a unit-bearing quantity. Distances that read as pixels in Svelte Flow (`connectionRadius`, `interactionWidth`, `nodeDragThreshold`) are documented as cells. |
| **Edge cases** | A cell is not square; vertical and horizontal distances are therefore not interchangeable. The library never assumes they are. |
| **Notes** | See ADR-0005 for how zoom interacts with these units. |

### REQ-MODEL-003 — Position and handle sides

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall define `Position` with the values `PositionTop`, `PositionRight`, `PositionBottom`, `PositionLeft`, and `HandleType` with `HandleSource` and `HandleTarget`. |
| **Rationale** | Svelte Flow's `Position` enum controls which side of a node a handle sits on, and therefore the direction an edge leaves from. It is load-bearing for edge geometry. |
| **Acceptance** | The enums exist with those names, are comparable, and have a `String()` method returning `"top"`, `"right"`, `"bottom"`, `"left"`, `"source"`, `"target"`. |
| **Edge cases** | `Position` values outside the four sides are invalid; the library shall reject them at construction time rather than defaulting silently. |
| **Notes** | Mirrors Svelte Flow's `Position` and `HandleType`. |

### REQ-MODEL-004 — Viewport

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall define `Viewport{X, Y, Zoom float64}` as the affine transform mapping flow space to screen space. |
| **Rationale** | The viewport is the single most-used value in the API: the host reads it, sets it, and observes changes to it. |
| **Acceptance** | `Viewport` exists with exported float64 fields. `Project(Point) Point` and `Unproject(Point) Point` are exact inverses. `Zoom` is clamped by the store, not by the type. |
| **Edge cases** | `Zoom <= 0` is invalid; `Unproject` with `Zoom == 0` shall return `Point{}` rather than dividing by zero. |
| **Notes** | `Transform` and `Viewport` are the same concept in Svelte Flow; we use only `Viewport` to avoid the confusion Svelte Flow's docs warn about. |

---

## 2. Nodes

### REQ-MODEL-010 — Node identity and kind

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A `Node` shall have an `ID string` that is unique within its store, and a `Type string` that selects a registered renderer, with the empty string and `"default"` both meaning the built-in default renderer. |
| **Rationale** | Svelte Flow uses `type` as a registry key into `nodeTypes`. We keep the same idea so custom node rendering is a natural extension. |
| **Acceptance** | `model.Node{ID: "a", Type: "input"}` is valid. `NewNode(id, pos, label)` returns a node with `Type == ""`. Registering a renderer under `"input"` changes how that node draws. |
| **Edge cases** | A node whose `Type` has no registered renderer shall render with the default renderer and log a warning once per type (not once per node). |

### REQ-MODEL-011 — Node position and origin

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A `Node` shall carry a `Position Point` in flow space and an `Origin Origin` in `[0,1]²` giving the anchor point of the node relative to its box. |
| **Rationale** | Svelte Flow's `nodeOrigin`/`origin` distinguishes "position is the top-left corner" from "position is the centre". Both are useful; the default is top-left. |
| **Acceptance** | `Origin{0,0}` means `Position` is the top-left of the node's box. `Origin{0.5,0.5}` means `Position` is its centre. The library provides `func (n Node) Bounds() Rect` computing the box in flow space. |
| **Edge cases** | `Origin` components outside `[0,1]` are clamped to the range. A node with `Origin{0.5,0.5}` and a parent uses the parent's origin for the relative offset (see REQ-SUB-001). |
| **Notes** | Default `Origin` is `{0,0}`, matching Svelte Flow's `nodeOrigin` default. |

### REQ-MODEL-012 — Node size

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A `Node` shall carry `Width` and `Height` in cells; when both are zero the effective size shall be derived from the node's content and type. |
| **Rationale** | Terminals cannot measure content (ADR-0004), so size must be declared or derived by a renderer. |
| **Acceptance** | `Node{Width: 20, Height: 5}` occupies exactly 20×5 cells. `Node{}` with `Label: "Deploy"` and the default type occupies a size derived from the label (see REQ-MODEL-013). A node with `Width` set but `Height` zero derives only the height. |
| **Edge cases** | A negative width or height is clamped to zero. A width smaller than the border (2) is clamped to 2. |
| **Notes** | ADR-0004 fixes "declared size wins; renderer-reported size is the fallback". |

### REQ-MODEL-013 — Default size derivation

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | Where a node does not declare its size, the library shall derive a default from its type and content: width = longest content line + 2 (borders) + 2 (one space of padding on each side); height = number of content lines + 2 (borders); with a minimum of 20 × 3. |
| **Rationale** | Makes `NewNode("a", pos, "Deploy")` render sensibly with no extra work, which is the difference between a library that is pleasant and one that is not. |
| **Acceptance** | A default-type node labelled `"Deploy to production"` (20 characters) is 24 × 3 cells. A node labelled `"Deploy"` (6 characters) is 20 × 3 cells — the 20-cell minimum applies. A node labelled `"x"` is also 20 × 3. |
| **Edge cases** | Content lines longer than the node's width are truncated with `…` (see REQ-MODEL-020). Multi-line content increases height, never width: a node with a title and two body lines is 5 cells tall. A declared width or height overrides only that dimension. |
| **Notes** | Confirmed 2026-11-30. The minimum of 20 cells keeps a graph of short labels from looking like a scatter of tiny boxes. |

### REQ-MODEL-014 — Node data payload

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A `Node` shall carry an opaque `Data any` payload that the library never inspects, never copies and never mutates. |
| **Rationale** | Svelte Flow's `data` is the user's domain object. Keeping it opaque is what lets the library be a general tool rather than an opinionated editor. |
| **Acceptance** | `Node{Data: myStruct}` stores and returns the same value. `Data` is never type-asserted by the library except inside a user-supplied renderer. |
| **Edge cases** | `Data` may be `nil`. A renderer that type-asserts `Data` must handle the failure itself. |

### REQ-MODEL-015 — Node capability flags are tri-state

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Draggable`, `Selectable`, `Connectable`, `Deletable` and `Focusable` shall be `*bool`; `nil` means "inherit the flow-level default". |
| **Rationale** | Go has no `undefined`. A plain `bool` cannot distinguish "explicitly false" from "not specified", which Svelte Flow relies on. |
| **Acceptance** | `Node{Draggable: nil}` is draggable when `Options.NodesDraggable` is true. `Node{Draggable: ptr(false)}` is never draggable. `Node{Draggable: ptr(true)}` is draggable even when the flow default is false. |
| **Edge cases** | `ptr(true)` on a node whose flow default is false must survive round-tripping through the store unchanged (i.e. the store must not normalise `true` to `nil`). |
| **Notes** | Provide `func Bool(b bool) *bool` as a convenience. |

### REQ-MODEL-016 — Node visual state

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A `Node` shall carry `Hidden`, `Selected`, `Dragging`, `Resizing bool` and `ZIndex int`. |
| **Rationale** | These are the mutable states the engine maintains and the host reads. `Hidden` and `ZIndex` are user-settable; `Selected`, `Dragging` and `Resizing` are engine-managed but host-readable. |
| **Acceptance** | Setting `Selected` on a node makes it render as selected and appear in `Store.Selection()`. Setting `Hidden` removes it from rendering but keeps it in the graph. |
| **Edge cases** | `ZIndex` ties are broken by insertion order, so ordering is deterministic. `Hidden` nodes are excluded from `fitView` unless `includeHiddenNodes` is set. |

### REQ-MODEL-017 — Node styling and content

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A `Node` shall carry a `Style lipgloss.Style` applied to its rendered content, a `Label string` used as the title line, and an optional `Lines []string` used as the body lines. |
| **Rationale** | ADR-0003 fixes Lip Gloss as the styling mechanism. The `Label`/`Lines` convenience covers the common case without a custom renderer. |
| **Acceptance** | `Node{Label: "Deploy", Style: lipgloss.NewStyle().Foreground(lipgloss.Color("1"))}` renders red text. `Label` is the first content line; `Lines` are the remaining lines. |
| **Edge cases** | A node with neither `Label` nor `Lines` renders an empty titled box of the default size. |
| **Notes** | Confirmed 2026-11-30 (Q-26): content is `Label` + `Lines`; anything richer goes through the type-keyed renderer registry (REQ-RENDER-023). A node carries no content *function*, so nodes stay comparable values that can be copied freely. |

### REQ-MODEL-018 — Node handles

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A `Node` shall carry `Handles []Handle`, where `Handle` has `ID string`, `Type HandleType`, `Side Position`, `Offset float64`, `Width`, `Height float64` and `Connectable *bool`. |
| **Rationale** | Handles are the connection points. `Offset` places a handle along its side (0 = start of the side, 1 = end), which is how Svelte Flow positions handles via CSS. |
| **Acceptance** | `Handle{ID: "in", Type: HandleTarget, Side: PositionLeft, Offset: 0.5}` places the handle at the vertical centre of the node's left edge. |
| **Edge cases** | `Offset` is clamped to `[0,1]`. A handle with an empty `ID` gets the implicit id `""`, which addresses the *default* handle of its type (see REQ-MODEL-019). Duplicate handle ids within a node are rejected. |
| **Notes** | Svelte Flow computes handles from the DOM; we declare them. |

### REQ-MODEL-019 — Derived (implicit) handles

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A node shall carry a `HandleMode HandleMode` with the values `HandleModeAuto`, `HandleModeSource`, `HandleModeTarget` and `HandleModeNone`. A node with no explicit `Handles` shall derive its handles from `HandleMode` and from `SourcePosition`/`TargetPosition`. |
| **Rationale** | Svelte Flow's built-in node *types* (`input`, `output`) differ in which handles they have, but tying handle topology to the renderer registry is confusing. An explicit field states the intent directly. |
| **Acceptance** | `HandleModeAuto` derives a source handle at `SourcePosition` and a target handle at `TargetPosition`. A node built with `NewNode` gets `SourcePosition: PositionRight` and `TargetPosition: PositionLeft`; a node built from a struct literal keeps the zero value, `PositionTop`. |
| **Edge cases** | If the node declares *any* explicit handle, no handles are derived. The `input`-style node (target only) is `HandleModeTarget`. |
| **Notes** | Confirmed 2026-11-30 (Q-22). |

### REQ-MODEL-020 — Node content truncation

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Node content that does not fit the node's box shall be truncated with `…` and never wrapped, unless the node's renderer explicitly opts into wrapping. |
| **Rationale** | Wrapping changes the number of content lines, which changes the node's height, which contradicts the declared size (ADR-0004). Truncation is the only lossless-to-geometry option. |
| **Acceptance** | A node 10 cells wide with the label `"Deploy to production"` renders `"Deploy to …"` occupying exactly 10 columns. Truncation shall be ANSI-aware. |
| **Edge cases** | A width of 2 (borders only) shows no content. Wide (double-width) runes must not be split. |
| **Notes** | Confirmed 2026-11-30: the tail is `…`. `ansi.Truncate` supports a custom tail, so a renderer may override it. |

### REQ-MODEL-021 — Node drag handle regions

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A `Node` shall carry a `DragHandle string` naming a content token that, when present in the node's rendered content, makes that region start a drag. |
| **Rationale** | Svelte Flow's `dragHandle` lets a button inside a node be interactive without dragging the node. Terminals need the same escape hatch for a node's own action region. |
| **Acceptance** | `Node{DragHandle: "grip"}` where the rendered content contains the token `grip` starts a drag when the pointer is on that token, and does not start one elsewhere on the node. |
| **Edge cases** | If the token is absent, the whole node is draggable. If the token appears more than once, all occurrences are drag regions. |
| **Notes** | Confirmed 2026-11-30 (Q-14): node-level tokens only. Per-line or per-cell traits are deferred — the renderer would have to resolve content into per-cell metadata, which is more machinery than the common case needs. |

### REQ-MODEL-022 — Node parent reference

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A `Node` shall carry a `ParentID string` naming its parent node, empty for a root node, and an `ExpandParent bool`. |
| **Rationale** | The basis of subflows. See [08-subflows.md](08-subflows.md). |
| **Acceptance** | A node with `ParentID: "group-1"` is rendered inside `group-1` and its position is relative to the parent. |
| **Edge cases** | A `ParentID` referring to a non-existent node is treated as a root node and reported via `OnError`. A mutation that would create a cycle in the parent chain is **rejected** with an error, and the store is left unchanged (REQ-SUB-003). |
| **Notes** | See ADR for subflow semantics (Q-09). |

### REQ-MODEL-023 — Node extent

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A `Node` shall carry an `Extent *Extent` constraining the region of flow space it may be dragged within; `nil` means unconstrained. A separate sentinel shall express "constrained to the parent's bounds". |
| **Rationale** | Svelte Flow's `extent` supports `"parent"` as a special value in addition to explicit coordinate ranges. |
| **Acceptance** | Dragging a node with an extent clamps its position so its box stays inside the extent. A node with the parent-extent sentinel is clamped to its parent's box. |
| **Edge cases** | An extent smaller than the node's size clamps the node to the extent's origin (the node cannot fit). |

---

## 3. Edges

### REQ-MODEL-030 — Edge identity and endpoints

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | An `Edge` shall have an `ID string` unique within its store, `Source` and `Target` node ids, and optional `SourceHandleID` and `TargetHandleID` handle ids. |
| **Rationale** | An edge is fully described by its endpoints. `SourceHandleID`/`TargetHandleID` are needed only when a node has several handles. |
| **Acceptance** | `Edge{ID: "e1", Source: "a", Target: "b"}` is valid. `SourceHandleID: nil` addresses the node's default handle of the appropriate type. |
| **Edge cases** | An edge referencing an unknown node or handle is *dangling*: it is retained in the store, excluded from rendering, and reported through `OnError` once. |

### REQ-MODEL-031 — Edge type

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | An `Edge` shall carry a `Type string` selecting a registered edge renderer, with `""` and `"default"` meaning the built-in default renderer: orthogonal routing with sharp ninety-degree corners. |
| **Rationale** | Svelte Flow's `edgeTypes` registry. The built-in types are `default` (orthogonal), `straight`, `step`, `smoothstep` and `bezier`. |
| **Acceptance** | `Edge{Type: "smoothstep"}` renders with the smoothstep geometry. `Edge{Type: "bezier"}` renders with the bezier geometry. An unregistered type falls back to the default and warns once per type. |
| **Edge cases** | See REQ-MODEL-010 for the shared fallback rule. |
| **Notes** | The default is orthogonal rather than a bezier, unlike Svelte Flow: a terminal is a grid of cells, and a curve can only be drawn on a grid as a staircase of diagonal glyphs. See REQ-RENDER-031a. |

### REQ-MODEL-032 — Edge visual state and capabilities

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | An `Edge` shall carry `Hidden`, `Selected`, `Animated bool`, `ZIndex int`, `Deletable *bool`, `Selectable *bool`, and `Data any`. |
| **Rationale** | Mirrors the node's state model so the two collections behave consistently. |
| **Acceptance** | `Edge{Selected: true}` renders as selected and appears in `Store.Selection()`. |
| **Edge cases** | `Animated` requires a redraw tick; see REQ-RENDER-020 (batch 04). |

### REQ-MODEL-033 — Edge label

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | An `Edge` shall carry a `Label string` and a `LabelStyle lipgloss.Style`. |
| **Rationale** | Edge labels are a first-class Svelte Flow feature (`<EdgeLabel/>`). |
| **Acceptance** | `Edge{Label: "yes"}` draws `yes` at the edge's midpoint. |
| **Edge cases** | A label is hidden when the effective zoom is below the text threshold (ADR-0005). A label that does not fit is skipped rather than moved. |

### REQ-MODEL-034 — Edge markers

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | An `Edge` shall carry optional `MarkerStart *Marker` and `MarkerEnd *Marker`, where `Marker` has `Type MarkerType`, `Color color.Color`, `Width` and `Height float64`. |
| **Rationale** | Arrowheads are how direction is communicated in a graph; in a terminal they are essential, not decorative. |
| **Acceptance** | `Edge{MarkerEnd: &Marker{Type: MarkerArrowClosed}}` draws a filled arrowhead at the target end. |
| **Edge cases** | A marker is clipped at the canvas edge. A marker at the target end is drawn *outside* the target node so the node's border does not cover it. |
| **Notes** | Svelte Flow's `MarkerType` values are `marker`, `arrow`, `arrowclosed`, `circle`, `square`, `diamond`, `none`. Ours are Go-idiomatic constants. The marker's colour is a `color.Color` rather than a `*color.Color`: an interface is already nilable, and a pointer to an interface would have to be dereferenced to be used. |

### REQ-MODEL-035 — Edge interaction width

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | An `Edge` shall carry an `InteractionWidth float64` in cells, defining the hit radius around its path; a value of zero shall mean the default (1 cell). |
| **Rationale** | Svelte Flow draws an invisible wide path so edges are easy to click. In a terminal the equivalent is a hit radius. |
| **Acceptance** | An edge with `InteractionWidth: 2` can be selected when the pointer is up to 2 cells from its path. |
| **Edge cases** | A hit radius of 0 selects only cells exactly on the path. The radius is measured in screen cells, not flow cells, so it does not change with zoom. |

---

## 4. Invariants

### REQ-MODEL-040 — Structural invariants

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall maintain these invariants at all times, and shall never panic when they cannot be satisfied — it shall report the violation and reject the mutation. |
| **Rationale** | A graph library that can corrupt its own state is unusable in a long-running application. |
| **Acceptance** | 1. Node ids are unique. 2. Edge ids are unique. 3. Handle ids are unique within a node. 4. Every edge's `Source`/`Target` names an existing node, **or the edge is dangling and reported through `OnError`**. 5. The parent chain is acyclic. 6. Selection contains only existing ids. |
| **Edge cases** | A mutation that would violate an invariant is rejected with an `error` and leaves the store unchanged. |
| **Notes** | Invariant 4 was amended on 2026-12-02: it said every edge's endpoints must exist, which contradicted `REQ-STORE-014` (a dangling edge is kept and reported). See [ADR-0017](../decisions/ADR-0017-dangling-edges.md). |

### REQ-MODEL-041 — Zero-value usability

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | `model.Node{}` and `model.Edge{}` shall be valid values that can be stored without special-casing, and shall render as an empty default node / a dangling edge respectively. |
| **Rationale** | Go users expect the zero value to work. Requiring a constructor would be surprising. |
| **Acceptance** | `store.AddNode(model.Node{ID: "x"})` succeeds and renders an empty titled box. `store.AddEdge(model.Edge{ID: "y"})` succeeds and is reported as dangling. |

---

## 5. Traceability

| Requirement | Svelte Flow equivalent |
| --- | --- |
| REQ-MODEL-001 | `XYPosition`, `Dimensions`, `Rect`, `NodeOrigin` |
| REQ-MODEL-002 | (new — cells instead of pixels) |
| REQ-MODEL-003 | `Position`, `HandleType` |
| REQ-MODEL-004 | `Viewport` |
| REQ-MODEL-010 | `Node.type`, `NodeTypes` registry |
| REQ-MODEL-011 | `Node.origin`, `nodeOrigin` |
| REQ-MODEL-012 | `Node.width`, `Node.height`, `Node.measured` |
| REQ-MODEL-013 | (new — Svelte Flow measures the DOM) |
| REQ-MODEL-014 | `Node.data` |
| REQ-MODEL-015 | `Node.draggable`, `selectable`, `connectable`, `deletable` |
| REQ-MODEL-016 | `Node.hidden`, `selected`, `dragging`, `zIndex` |
| REQ-MODEL-017 | `Node.class`, `Node.style`, `Node.data.label` |
| REQ-MODEL-018 | `NodeHandle` (computed in Svelte Flow) |
| REQ-MODEL-019 | implicit handles on `default`/`input`/`output` nodes |
| REQ-MODEL-020 | (new — Svelte Flow wraps freely) |
| REQ-MODEL-021 | `Node.dragHandle` |
| REQ-MODEL-022 | `Node.parentId`, `Node.expandParent` |
| REQ-MODEL-023 | `Node.extent` |
| REQ-MODEL-030 | `Edge.id`, `source`, `target`, `sourceHandle`, `targetHandle` |
| REQ-MODEL-031 | `Edge.type`, `EdgeTypes` registry |
| REQ-MODEL-032 | `Edge.hidden`, `selected`, `animated`, `zIndex`, `deletable`, `selectable`, `data` |
| REQ-MODEL-033 | `Edge.label`, `Edge.labelStyle`, `<EdgeLabel/>` |
| REQ-MODEL-034 | `Edge.markerStart`, `Edge.markerEnd`, `MarkerType` |
| REQ-MODEL-035 | `Edge.interactionWidth` |

---

## 6. Confirmed defaults

Confirmed 2026-11-30.

| Item | Value |
| --- | --- |
| Default node width | longest content line + 4 (2 borders + 2 padding), minimum 20 |
| Default node height | content lines + 2 (borders), minimum 3 |
| Truncation tail | `…` |
| Node origin default | `{0, 0}` (top-left) |
| Handle offset default | `0.5` (centre of the side) |
| Source position default | `PositionRight` |
| Target position default | `PositionLeft` |
| Handle width / height | `1` cell each |

## 7. Open questions blocking this batch

None. Every question that touched this batch has been answered (Q-15, Q-21,
Q-22, Q-26, Q-14).

## 8. Revision log

| Version | Date | Change |
| --- | --- | --- |
| v0.1 | 2026-11-30 | Initial batch. |
| v0.2 | 2026-11-30 | Defaults confirmed: size formula, `…` truncation tail. |
| v0.3 | 2026-11-30 | Q-22, Q-26 and Q-14 resolved: `HandleMode`, `Label`+`Lines`, `DragHandle` tokens. |
| v0.4 | 2026-11-30 | The default edge type is now the built-in orthogonal renderer rather than the bezier; the bezier is selected by name (REQ-MODEL-031). |
| v1.0 | 2026-12-01 | A cyclic parent is rejected rather than treated as a root, so that the store never holds a graph it was not given (REQ-SUB-003). |
| v1.1 | 2026-12-02 | Invariant 4 amended: a dangling edge is kept and reported, not rejected (REQ-MODEL-040). See ADR-0017. |
