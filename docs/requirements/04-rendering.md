# Batch 04 — Rendering

**Status:** Agreed v1.0
**Area:** `RENDER`
**Depends on:** ADR-0007 (Lip Gloss Canvas substrate), ADR-0005 (zoom model), batch 01 (model), batch 03 (viewport)

How a graph becomes cells. This batch covers the render target, layer order, node
and edge appearance, handles, selection styling, and the performance strategy.

---

## 1. The render target

### REQ-RENDER-001 — The render target is a Lip Gloss canvas

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `render.Renderer.Render(snapshot engine.Snapshot, w, h int) *render.Frame` shall render into a `*lipgloss.Canvas` of exactly `w × h` cells and return it wrapped in a `*render.Frame`. |
| **Rationale** | ADR-0007. Lip Gloss's canvas gives correct wide-character handling, combining runes, hyperlinks and trailing-space trimming for free. |
| **Acceptance** | The returned frame's `Width()`/`Height()` equal `w`/`h`. `Frame.Canvas()` returns the underlying `*lipgloss.Canvas`. |
| **Edge cases** | `w` or `h` of zero yields an empty frame. Negative dimensions are treated as zero. |

### REQ-RENDER-002 — Rendering is a pure function

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Rendering shall depend only on the store snapshot, the canvas dimensions and the theme. It shall not read the wall clock, use randomness, or mutate the store. |
| **Rationale** | ADR-0008: purity is what makes golden tests possible and deterministic. |
| **Acceptance** | Rendering the same snapshot twice yields byte-identical output. |
| **Edge cases** | Animated edges take their animation phase as an explicit parameter, not from the clock. |

### REQ-RENDER-003 — Output

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Frame.String()` shall return the styled string form of the canvas, ready to be passed to `tea.NewView`. |
| **Rationale** | The adapter needs a string; `lipgloss.Canvas.Render()` provides it. |
| **Acceptance** | `Frame.String()` equals `Frame.Canvas().Render()`. |
| **Edge cases** | Trailing spaces are trimmed by Lip Gloss; see REQ-RENDER-012 for the background implication. |

### REQ-RENDER-004 — Clipping

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Every draw operation shall be clipped to the canvas bounds; no write shall panic or corrupt memory outside the canvas. |
| **Rationale** | A node dragged half off-screen must not crash the renderer. |
| **Acceptance** | A node whose rect extends 100 cells beyond the canvas renders its visible portion only. |
| **Edge cases** | A glyph exactly at `(w-1, h-1)` is drawn; `(w, h)` is not. |

### REQ-RENDER-005 — Resize

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The renderer shall accept a changed canvas size and produce a frame of exactly that size, discarding nothing that is still valid. |
| **Rationale** | Terminals resize. |
| **Acceptance** | After a resize, the canvas has the new dimensions and the content is re-rendered from the snapshot. |

### REQ-RENDER-006 — Frame abstraction

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | The renderer shall return a `*render.Frame` wrapper rather than a bare `*lipgloss.Canvas`, exposing `String()`, `Width()`, `Height()`, `CellAt(x, y) rune` and `Canvas()`. |
| **Rationale** | Keeps a Charm type out of our headline API, so the substrate can be swapped later without a breaking change. |
| **Acceptance** | `Frame.CellAt` returns the rune at a screen position, which is useful for hit-testing assertions in tests. |
| **Notes** | Whether to expose the canvas directly is open question **Q-23**. |

---

## 2. Layers and z-order

### REQ-RENDER-010 — Layer order

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The renderer shall draw, from bottom to top: background pattern, edges, nodes, node/edge toolbars, selection rectangle, connection line, handles, then chrome (controls, panels). |
| **Rationale** | Svelte Flow draws edges beneath nodes. Chrome must never be covered by graph content. |
| **Acceptance** | A node fully covers the edge passing beneath it. The controls are never covered by a node. |
| **Edge cases** | The background pattern is drawn only into cells not already written by an earlier layer — but it is the first layer, so it fills first. |

### REQ-RENDER-011 — Nodes occlude edges

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Node frames and their content shall fully overwrite any edge glyph beneath them, including the node's border cells. |
| **Rationale** | An edge crossing a node must not be visible through it. |
| **Acceptance** | A node drawn over an edge leaves no trace of the edge in its cells. |

### REQ-RENDER-012 — Background and trailing spaces

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A background pattern with a background colour shall be drawn such that its padding survives Lip Gloss's trailing-space trimming. |
| **Rationale** | `Canvas.Render()` trims trailing spaces; a themed background would lose its right-hand padding. |
| **Acceptance** | A background with a background colour fills the full canvas width. |
| **Edge cases** | A background with no background colour (pattern only) may be trimmed normally. |

### REQ-RENDER-013 — Chrome does not pan

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The controls and panels shall be positioned in screen space and shall not move when the viewport changes. |
| **Rationale** | They are chrome, not graph content. |
| **Acceptance** | Panning the viewport leaves the controls in the same screen position. |

---

## 3. Nodes

### REQ-RENDER-020 — The node frame

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A node shall be rendered as a rectangle of its effective size, with a border drawn using the node's border style. |
| **Rationale** | The frame is what makes a node recognisable and what carries the selection state. |
| **Acceptance** | A 20×5 node occupies exactly 20 columns and 5 rows, border included. |
| **Edge cases** | A node smaller than 2×2 cannot show a border; it degrades to its content. |

### REQ-RENDER-021 — Border styles per node type

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The built-in node types shall use these frames: `default` — rounded corners; `input` — rounded; `output` — rounded; `group` — square corners and a visually lighter border. |
| **Rationale** | Svelte Flow's default/input/output/group nodes. Rounded corners read as "a thing"; square corners read as "a container". |
| **Acceptance** | A group node's corners are `┌┐└┘`; a default node's are `╭╮╰╯`. |
| **Edge cases** | A node whose type is registered with a custom renderer may draw any frame it likes. |

### REQ-RENDER-022 — Node content

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A node's content shall consist of a title line followed by body lines, drawn inside the border. |
| **Rationale** | Svelte Flow's node is a box with a label; bodies are the natural extension. |
| **Acceptance** | `Label` is the first content line; `Lines` follow. Content is clipped to the interior of the frame. |
| **Edge cases** | More content lines than fit are dropped from the bottom. |

### REQ-RENDER-023 — Custom node renderers

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The renderer shall support a registry mapping a node type to a `NodeRenderer`, invoked with the node, its screen rect and the theme. |
| **Rationale** | Svelte Flow's `nodeTypes`. Custom nodes are how a host adds domain-specific appearance. |
| **Acceptance** | `RegisterNodeType("service", fn)` makes every node with `Type: "service"` render via `fn`. |
| **Edge cases** | An unregistered type falls back to the default renderer and is reported **once per type** through the renderer's warning hook. The hook is opt-in: `render.Options.Warn` is nil by default, because a library that writes to the host's log unbidden is rude. |

### REQ-RENDER-024 — Renderer output shape

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | A `NodeRenderer` shall return the content lines of the node, and may optionally report a measured size and say that the frame should not be drawn. |
| **Rationale** | Most custom nodes want "content inside the standard frame"; some want "I drew everything". |
| **Acceptance** | `func(ctx NodeRenderContext) NodeRenderResult` where `NodeRenderResult{Lines []string, Size *Dimensions, NoFrame bool}`. The frame is drawn unless the renderer sets `NoFrame`, so a renderer that returns only its lines gets the standard frame. |
| **Notes** | REQ-MODEL-012's auto-measure uses `Size` when the node declares no size. |

### REQ-RENDER-025 — Per-type theming

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The theme shall support per-node-type styles, and a node's own `Style` shall take precedence over the type's style. |
| **Rationale** | Svelte Flow's `nodeTypes` each carry their own class. |
| **Acceptance** | `Theme.NodeTypes["input"].Border` applies to input nodes; a node's own `Style` overrides it. |
| **Edge cases** | A type with no theme entry uses the default node style. |

### REQ-RENDER-026 — Selected and focused nodes

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A selected node shall be drawn with `Theme.NodeSelected` in place of `Theme.NodeBorder`; a focused node shall additionally carry a distinct focus indicator. |
| **Rationale** | Selection and focus are different states and must be distinguishable. |
| **Acceptance** | The focused node in a keyboard navigation session is visibly distinct from a merely selected node. |
| **Edge cases** | A node that is both selected and focused shows both indicators. |

### REQ-RENDER-027 — Elevation

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | When `Options.ElevateNodesOnSelect` is true, a selected node shall be drawn above unselected nodes. |
| **Rationale** | Svelte Flow's `elevateNodesOnSelect`. |
| **Acceptance** | A selected node overlapping an unselected one is drawn on top. |
| **Edge cases** | The default is `true`. |

---

## 4. Edges

### REQ-RENDER-030 — Path sampling

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Each edge's geometry shall be computed in flow space by the path package (orthogonal, straight, smoothstep or bezier), then transformed to screen space and sampled into a polyline of cell positions. |
| **Rationale** | Svelte Flow computes SVG path data; we compute the same curves and rasterise them. Same maths ⇒ the same shapes. |
| **Acceptance** | The rendered polyline passes through the source handle's screen position and the target handle's screen position. |
| **Edge cases** | A degenerate edge (source == target) produces an empty or single-point polyline and is skipped. |

### REQ-RENDER-031 — Glyph selection

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Each cell of a rasterised edge shall be drawn with the box-drawing glyph that matches the local direction of travel. |
| **Rationale** | Box-drawing glyphs join seamlessly and read as a continuous line. |
| **Acceptance** | A horizontal run draws `─`, a vertical run `│`, a corner `┌`/`┐`/`└`/`┘`, a tee `├`/`┤`/`┬`/`┴`, and a crossing `┼`. |
| **Edge cases** | A diagonal segment draws `╲` or `╱` when the direction is close to 45°. The default routing never produces one — see REQ-RENDER-031a. |

### REQ-RENDER-031a — The default edge routing is orthogonal

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | An edge with no type, or the type `"default"`, shall be routed orthogonally: the path shall consist of horizontal and vertical segments joined by ninety-degree corners, with no diagonal segment. |
| **Rationale** | A terminal is a grid of cells, and a curve cannot be drawn on a grid. A bezier rasterised into cells becomes a staircase of `╲` and `╱` glyphs, which reads as a zig-zag rather than a line. An orthogonal route is drawn with the box-drawing glyphs the grid is made of, and joins seamlessly. |
| **Acceptance** | An edge from a source on a node's right to a target on another node's left is drawn as a horizontal run, one or more vertical runs, and a horizontal run into the target, joined by `┌`, `┐`, `└` and `┘` corners. No cell on the path holds a `╲` or `╱` glyph. |
| **Edge cases** | A bezier is still available by naming the type `"bezier"`, and is the only built-in type that draws diagonals. The `"smoothstep"` type draws one diagonal glyph per rounded corner. |
| **Notes** | This is the one place where we deliberately diverge from Svelte Flow, whose default is a bezier. See REQ-MODEL-031. |

### REQ-RENDER-032 — Joints

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Where two segments meet, the glyph shall combine the incoming and outgoing directions. |
| **Rationale** | Without this, corners break into disconnected strokes. |
| **Acceptance** | A path that goes right then down draws `┌` at the corner cell. |
| **Edge cases** | A cell touched by three directions draws the tee glyph; four directions draw `┼`. |

### REQ-RENDER-033 — Direction mask resolution

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The renderer shall track, per cell, the set of directions in which the path enters and leaves, and select the glyph from a lookup table keyed by that mask. |
| **Rationale** | A mask-driven table is the only way to get corners and tees right in general. |
| **Acceptance** | The mask is a bitmask of `N, E, S, W`. The table has one entry per non-empty mask. |
| **Edge cases** | A mask with a single direction draws a straight segment. |

### REQ-RENDER-034 — Conflict resolution

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | When two edges claim the same cell, the edge with the higher `ZIndex` shall win; ties shall be broken by insertion order, with the later edge winning. |
| **Rationale** | Deterministic, and consistent with the node z-order model. |
| **Acceptance** | Given two edges with equal z-index, the one added later is drawn over the other. |
| **Edge cases** | The conflict is resolved per cell, so one edge may be visible over another at one cell and beneath it at another. |

### REQ-RENDER-035 — Edge styling

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Edges shall be drawn with `Theme.Edge`, or `Theme.EdgeSelected` when selected, and an edge's own `Style` shall take precedence. |
| **Rationale** | Consistent with node styling. |
| **Acceptance** | A selected edge is visually distinct. |

### REQ-RENDER-036 — Markers

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | An edge's `MarkerStart`/`MarkerEnd` shall be drawn at the corresponding end of the path, using a glyph per marker type. |
| **Rationale** | Direction is essential information in a graph. |
| **Acceptance** | `MarkerArrow` draws `>`, `MarkerArrowClosed` draws `▶`, `MarkerCircle` `○`, `MarkerSquare` `□`, `MarkerDiamond` `◆`. |
| **Edge cases** | A marker is clipped at the canvas edge. A target-end marker is drawn outside the target node's border so the node does not cover it. |
| **Notes** | An arrow points the way the edge travels, so it has a glyph per direction: `▶◀▼▲` for the closed arrow, `> < v ^` for the open one. The marker sits one cell outside the node it points at, so the node's border does not cover it. |

### REQ-RENDER-037 — Edge labels

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | An edge's `Label` shall be drawn centred on the edge's label position, in `Theme.EdgeLabel`, optionally over an opaque background. |
| **Rationale** | Svelte Flow's `<EdgeLabel/>`. |
| **Acceptance** | The label is centred on the path's midpoint. |
| **Edge cases** | A label that would not fit at its position is skipped rather than moved. |
| **Notes** | The label sits on top of the path, so the path is cleared under it: the text has to be readable, not sit on a line. |

### REQ-RENDER-038 — Animated edges

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | An edge with `Animated: true` shall be drawn with a dashed pattern along its path. |
| **Rationale** | Svelte Flow's animated edges communicate flow direction. |
| **Acceptance** | The path is drawn with alternating drawn and omitted cells. |
| **Edge cases** | The dash phase is a render parameter, so animation is deterministic under test. |
| **Notes** | The phase is a parameter of `RenderFrame`, and the adapter advances it on a tick. The pattern is measured along the path, not along the screen, so a curve is dashed evenly. |

### REQ-RENDER-039 — Braille edge renderer

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | The renderer shall provide an optional Braille (U+2800–U+28FF) edge renderer giving 2×4 sub-cell resolution, selectable per edge type or globally. |
| **Rationale** | Smoother curves for users whose terminal renders braille well. |
| **Acceptance** | `r.RegisterBrailleEdgeType("braille", render.NewBrailleEdgeRenderer())` makes those edges render as braille dots. |
| **Edge cases** | Braille edges cannot share a cell with text; the renderer shall treat the edge as occupying the whole cell. |

### REQ-RENDER-040 — Custom edge renderers

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The renderer shall support a registry mapping an edge type to an `EdgeRenderer`, invoked with the edge, its computed path and the theme. |
| **Rationale** | Svelte Flow's `edgeTypes`. |
| **Acceptance** | `RegisterEdgeType("dashed", fn)` makes every edge with `Type: "dashed"` render via `fn`. |
| **Edge cases** | An unregistered type falls back to the default and warns once per type. |

---

## 5. Handles

### REQ-RENDER-050 — Handle glyphs

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A handle shall be drawn as a glyph on the node's border: `●` for a source, `○` for a target, `◉` when hovered or connectable-pending, `×` when it is an invalid target. |
| **Rationale** | The handle is the affordance for connecting; it must be unmistakable. |
| **Acceptance** | A source handle renders `●` in the theme's handle colour. |
| **Edge cases** | A handle on a node with zero effective size is not drawn. |

### REQ-RENDER-051 — Handle visibility

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Handles shall be drawn only when they are relevant: the node is hovered, selected or focused, or a connection is in progress. An `AlwaysShowHandles` option shall force them always on. |
| **Rationale** | Handles on every node make a large graph unreadable. Showing them on demand keeps the canvas clean while remaining discoverable. |
| **Acceptance** | A graph of 50 nodes at rest shows no handles; hovering one shows its handles. |
| **Edge cases** | During a connection, the source handle and all candidate target handles are shown. |

### REQ-RENDER-052 — Handle position

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A handle shall be drawn on the cell of the node's border at the position determined by its side and offset. |
| **Rationale** | The handle must be exactly where the edge attaches. |
| **Acceptance** | A handle on the left side at offset 0.5 is drawn at the cell at the vertical centre of the node's left edge. |
| **Edge cases** | An offset of 0 or 1 places the handle at the corner cell. |

### REQ-RENDER-053 — Handle style

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Handles shall be drawn with `Theme.Handle` (source) and `Theme.HandleTarget` (target), and an invalid target with `Theme.ConnectionInvalid`. |
| **Rationale** | Source and target must be distinguishable at a glance. |

---

## 6. Selection and connection overlays

### REQ-RENDER-060 — The selection rectangle

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | During a rubber-band selection, the selection rectangle shall be drawn with `Theme.SelectionRect`, filled or outlined as the theme specifies. |
| **Rationale** | The user needs to see the selection area. |
| **Acceptance** | The rectangle tracks the pointer from the press point to the current point. |
| **Edge cases** | The rectangle is clipped to the canvas. |

### REQ-RENDER-061 — The connection line

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | While a connection is in progress, a line shall be drawn from the source handle to the current pointer position, using `Theme.ConnectionLine`, `Theme.ConnectionValid` or `Theme.ConnectionInvalid` according to the current target's validity. |
| **Rationale** | The live preview is the core feedback of the connect gesture. |
| **Acceptance** | The line's colour changes when the pointer enters a valid or an invalid target. |
| **Edge cases** | The line uses the same geometry as a real edge of the connection's type. |

### REQ-RENDER-062 — Edge toolbars and node toolbars

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | Node and edge toolbars shall be drawn anchored to their element, flipped so they stay within the canvas. |
| **Rationale** | Svelte Flow's `<NodeToolbar/>` and `<EdgeToolbar/>`. |
| **Acceptance** | A toolbar on a node near the right edge is flipped to the node's left. |
| **Edge cases** | A toolbar larger than the canvas is clipped. |
| **Notes** | The renderer draws whatever a `ToolbarProvider` returns, so the library decides nothing about *when* a toolbar appears: that is the host's business, and Svelte Flow's is the selection. A node toolbar is drawn above its node and centred on it; an edge toolbar is drawn on the edge's label position. |

---

## 7. Zoom degradation

### REQ-RENDER-070 — The text threshold

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | When the effective zoom is below `Options.TextZoomThreshold`, node titles, node body text and edge labels shall not be drawn. |
| **Rationale** | ADR-0005. Terminals cannot scale glyphs; unreadable text is worse than no text. |
| **Acceptance** | At `Zoom = 0.5` only frames, handles and markers are drawn. |
| **Edge cases** | A threshold of 0 disables the behaviour. |

### REQ-RENDER-071 — Degraded mode still shows structure

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | In degraded mode, the node frame, the edge paths and the markers shall still be drawn. |
| **Rationale** | Zoomed out, the graph's *shape* is the information; the labels are not. |
| **Acceptance** | A zoomed-out graph is still recognisable as a graph. |

### REQ-RENDER-072 — The threshold applies to the effective zoom

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The comparison shall use the viewport's zoom, not the node's screen size. |
| **Rationale** | A per-node comparison would make a large node show text while a small one does not, which is incoherent. |
| **Acceptance** | All nodes in a frame are either all-text or all-no-text. |

---

## 8. Performance

### REQ-RENDER-080 — Culling

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The renderer shall skip any node or edge whose screen rect does not intersect the canvas rect, unless `OnlyRenderVisibleElements` is explicitly disabled. |
| **Rationale** | Culling is what keeps a large graph interactive. |
| **Acceptance** | A graph of 1000 nodes with 10 visible renders in the time of a graph of 10 nodes. |
| **Edge cases** | Culling is enabled by default — the opposite of Svelte Flow, where it is opt-in. |
| **Notes** | The option name is kept for familiarity, but its default is inverted relative to Svelte Flow. This is a deliberate divergence and should be documented as such. |

### REQ-RENDER-081 — Path caching

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | The renderer shall cache the sampled polyline for each edge, invalidating when the edge, its endpoints or the viewport changes. |
| **Rationale** | Re-sampling a bezier on every frame during a pan is wasteful. |
| **Acceptance** | Panning without zooming does not re-sample edge paths. |

### REQ-RENDER-082 — Budgeted drawing

| | |
| --- | --- |
| **Level** | Could |
| **Statement** | When the number of visible elements exceeds a configured threshold, the renderer shall switch to a reduced-detail mode (simplified node frames, dotted edges) and indicate this. |
| **Rationale** | A graceful degradation is better than a stalled UI. |
| **Acceptance** | The reduced mode is used above the threshold and the renderer reports which mode it used. |

### REQ-RENDER-083 — Frame skipping

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | The adapter shall skip re-rendering when the store revision, the canvas size and the theme are all unchanged. |
| **Rationale** | Many Bubble Tea messages (ticks, unrelated key presses) do not change the graph. |
| **Acceptance** | A tick that changes nothing does not cause a re-render. |

### REQ-RENDER-044 — Glyph sets

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall provide three interchangeable glyph sets — `GlyphSetASCII`, `GlyphSetUnicode` and `GlyphSetNerdFont` — selected via `Options.GlyphSet`, with `GlyphSetUnicode` as the default. |
| **Rationale** | Terminal font support varies. Nerd Fonts are not detectable at runtime, so they cannot be selected automatically; they must be opt-in. Unicode box-drawing is the safe default; ASCII is the escape hatch for terminals that mangle Unicode. |
| **Acceptance** | `Options.GlyphSet = GlyphSetNerdFont` renders node corners, handles, markers and edge joints with Nerd Font glyphs. `GlyphSetASCII` renders `+`, `-`, `|`, `/` instead. |
| **Edge cases** | The edge-joint glyph table and the node corner set are both defined per glyph set; every set must be able to express every direction. |
| **Notes** | Confirmed 2026-11-30. Nerd Font glyphs come from `charm.land/x/nerdfont`. The default is Unicode because a Nerd Font cannot be detected. |

### REQ-RENDER-045 — The Unicode glyph vocabulary

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The Unicode glyph set shall use: rounded corners `╭╮╰╯` for default/input/output nodes and square corners `┌┐└┘` for groups; edge glyphs `─│┌┐└┘├┤┬┴┼` plus `╲╱` for diagonals; handles `●` (source), `○` (target), `◉` (hovered), `×` (invalid); markers `>` (arrow), `▶` (arrow closed), `○`, `□`, `◆`; controls `+`, `-`, `⤢`. |
| **Rationale** | One consistent vocabulary across the whole library, so a user learns it once. |
| **Acceptance** | The vocabulary is defined once in a single table and used by every renderer. |

---

## 9. Traceability

| Requirement | Svelte Flow equivalent |
| --- | --- |
| REQ-RENDER-001…006 | (new — the cell canvas) |
| REQ-RENDER-010…013 | SVG layer order, `zIndexMode` |
| REQ-RENDER-020…027 | `<DefaultNode/>`, `<InputNode/>`, `<OutputNode/>`, `<GroupNode/>`, `nodeTypes`, `elevateNodesOnSelect` |
| REQ-RENDER-030…034 | `<BaseEdge/>`, `<BezierEdge/>`, `<StepEdge/>`, `<SmoothStepEdge/>`, `<StraightEdge/>`, `edgeTypes` |
| REQ-RENDER-031a | (new — the default is `<StepEdge/>`, not `<BezierEdge/>`) |
| REQ-RENDER-035 | `Edge.class`, `Edge.style` |
| REQ-RENDER-036 | `markerStart`, `markerEnd`, `MarkerType` |
| REQ-RENDER-037 | `<EdgeLabel/>`, `Edge.label` |
| REQ-RENDER-038 | `Edge.animated` |
| REQ-RENDER-039 | (new) |
| REQ-RENDER-040 | `edgeTypes` |
| REQ-RENDER-050…053 | `<Handle/>` |
| REQ-RENDER-060 | selection rectangle |
| REQ-RENDER-061 | `<ConnectionLine/>`, `connectionLineType`, `connectionLineStyle` |
| REQ-RENDER-062 | `<NodeToolbar/>`, `<EdgeToolbar/>` |
| REQ-RENDER-070…072 | (new — ADR-0005) |
| REQ-RENDER-080 | `onlyRenderVisibleElements` (default inverted) |
| REQ-RENDER-081 | (new) |
| REQ-RENDER-082 | (new) |
| REQ-RENDER-083 | (new) |

---

## 10. Confirmed defaults

Confirmed 2026-11-30.

| Item | Value | Note |
| --- | --- | --- |
| `OnlyRenderVisibleElements` default | `true` | Inverted relative to Svelte Flow; culling is close to free. |
| `AlwaysShowHandles` default | `false` | Handles appear on hover/selection/focus. |
| `Options.GlyphSet` default | `GlyphSetUnicode` | Nerd Font is opt-in (not runtime-detectable); ASCII is the fallback. |
| Default edge routing | orthogonal, sharp 90° corners | Inverted relative to Svelte Flow, whose default is a bezier; a grid cannot draw a curve. |
| Default edge offset | 2 cells | xyflow's 20 is in SVG units, where a node is far wider than it is here. |
| Default corner radius | 1 cell | The smallest radius that still reads as a corner. |
| Corner glyphs | `╭╮╰╯` for default/input/output, `┌┐└┘` for group | |
| Handle glyphs | `●` source, `○` target, `◉` hovered, `×` invalid | |
| Marker glyphs | `>` / `▶` / `○` / `□` / `◆` | |
| Selection rectangle | outlined, dashed | |
| Node minimum size | 3×2 (border plus one content cell) | |
| Budgeted-mode threshold | 300 visible elements | |

## 11. Open questions still blocking this batch

None. Every question that touched this batch has been answered (Q-07, Q-08,
Q-23, Q-26, Q-54).

## 12. Revision log

| Version | Date | Change |
| --- | --- | --- |
| v0.1 | 2026-11-30 | Initial batch. Answers incorporated: box-drawing default with optional Braille; conflicts resolved by z-index then insertion order; handles visible only when relevant. |
| v0.3 | 2026-11-30 | Defaults confirmed. Three glyph sets added (REQ-RENDER-044/045), with Nerd Font opt-in. |
| v0.4 | 2026-11-30 | Markers, animated edges and toolbars implemented. The arrow vocabulary, the label background and the toolbar anchoring are recorded as notes. |
| v0.5 | 2026-11-30 | The default edge routing is now orthogonal with sharp ninety-degree corners, rather than a bezier (REQ-RENDER-031a). The edge offset and corner radius are scaled to cells. |
| v1.0 | 2026-12-01 | Implemented in full: culling, the draw order, the text threshold, the reduced-detail mode, the Braille edge renderer, the edge labels and the theme's opaque chrome. |
