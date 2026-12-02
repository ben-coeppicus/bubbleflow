# 07 — Rendering specification

**Status:** Agreed v1.0
**Substrate:** ADR-0007 — `*lipgloss.Canvas` over `charm.land/ultraviolet`, with
`charm.land/x/ansi` for ANSI-aware text operations.

## 1. The cell canvas

We do **not** define our own cell type. The render target is Lip Gloss's canvas
(ADR-0007):

```go
canvas := lipgloss.NewCanvas(width, height)
canvas.SetCell(x, y, cell)   // cell is a *uv.Cell
canvas.CellAt(x, y)
canvas.Clear()
canvas.Resize(w, h)
canvas.Compose(drawable)      // compose a uv.Drawable (e.g. a lipgloss.Layer)
str := canvas.Render()        // styled string, trailing spaces trimmed
```

`uv.Cell` carries `Content` (the grapheme), `Width` (1 or 2), `Style` (fg, bg,
underline, attribute bitmask) and `Link` (OSC 8). Lip Gloss's `Canvas` handles
wide characters, combining runes, hyperlinks and trailing-space trimming.

### 1.1 Writing styled text

Two paths, depending on whether the content is a styled block or a glyph we place
ourselves:

| Content | Mechanism |
| --- | --- |
| A node's box, a label, a panel | `lipgloss.Style.Render(text)` → `uv.NewStyledString(s).Draw(canvas, area)` |
| An edge glyph, a handle, a marker | `canvas.SetCell(x, y, uv.NewCell(...))` with a `uv.Style` built from `ansi.Style` |

### 1.2 Truncation and width

All width arithmetic uses `ansi.Method` consistently (`ansi.GraphemeWidth`), so
double-width runes and combining marks are handled correctly. Truncation uses
`ansi.Truncate(s, n, tail)`, which is ANSI-aware and will not cut an escape
sequence in half.

### 1.3 Why not just compose strings

| Problem | With strings | With a cell buffer |
| --- | --- | --- |
| Z-order | Fragile; needs careful ordering of concatenated blocks | Natural: later writes win per cell |
| Occlusion | A node must overwrite the edge beneath it | Trivial |
| Culling | Hard to know where a node landed | Trivial |
| Hit-testing rendered content | Impossible | Possible |
| Testing | String comparisons | Cell-level assertions + golden files |

### 1.4 Caveat: trailing-space trimming

`lipgloss.Canvas.Render()` trims trailing spaces. A background pattern with a
background colour must therefore be drawn such that its padding is preserved
(either by filling the row with a styled space cell, or by drawing the pattern
over an opaque fill). This is called out in the background requirements.

## 2. Coordinate spaces

```
flow space (float cells)  ──Viewport──▶  screen space (float cells)  ──round──▶  cells (int)
```

| Space | Unit | Used by |
| --- | --- | --- |
| Flow | cells (float) | model, geometry, edge paths, hit-testing |
| Screen | cells (float) | rendering maths (positions of node rects) |
| Cell | cells (int) | the canvas |

The transform is:

```
screen = flow * zoom + viewport.xy
flow   = (screen - viewport.xy) / zoom
```

### 2.1 Zoom and text

The terminal cannot scale glyphs. Therefore:

- Node **frames** scale with the zoom: a node of flow size `w×h` occupies a screen
  rect of `w*zoom × h*zoom`.
- Node **text** is only drawn when `zoom >= TextZoomThreshold` (default `0.6`), and
  is then drawn at 1× size, clipped to the node's screen rect.
- Below the threshold only the frame, the handles and the node type indicator are
  drawn. This gives a usable "zoomed out" overview of a large graph, analogous to
  a schematic overview of the whole graph — but in-place. (This is why a
  separate minimap is not needed; see REQ-OUT-011.)

Edge labels are subject to the same threshold.

### 2.2 Quantisation

Screen rects are computed in floats and rounded to integers at draw time:

```
x0 = round(nodeX * zoom + vx)
y0 = round(nodeY * zoom + vy)
w  = max(1, round(nodeW * zoom))
h  = max(1, round(nodeH * zoom))
```

Because `w`/`h` are rounded independently of `x0`/`y0`, a node may appear 1 cell
wider or narrower than the exact transform implies. This is accepted.

## 3. Layer order

Bottom → top:

| # | Layer | Pan/zoom | Notes |
| --- | --- | --- | --- |
| 1 | Background | pans & zooms | Dot/line/cross pattern |
| 2 | Edges | pans & zooms | Below nodes, as in Svelte Flow |
| 3 | Node frames | pans & zooms | Frames + content |
| 4 | Node/edge toolbars | pans & zooms | Anchored to element, clipped |
| 5 | Selection rectangle | pans & zooms | Rubber band |
| 6 | Connection line | pans & zooms | Live drag preview |
| 7 | Handles | pans & zooms | Only on hovered/selected/connecting nodes |
| 8 | Chrome | fixed | Controls and panels, composited |

Chrome layers are drawn last and never occlude by accident: they are composited
into the same buffer after the panned layers, and they carry an opaque
background (REQ-CHROME-041).

The node frames are drawn in the order of the parent tree: a parent comes
before its children, whatever their z-index, because a group is a container
(REQ-SUB-012). The handles are a separate layer, so that the rubber band and
the connection preview do not cover them.

### 3.1 Background pattern

The background is drawn into empty cells only (cells not yet written). Patterns:

- `dots` — every `gap` cells, place `·` (or `•` when `size` is large).
- `lines` — vertical `│` every `gap` columns, horizontal `─` every `gap` rows.
- `cross` — `┼`-like at the intersections.

`gap` is in *screen* cells (so the pattern appears to grow as you zoom in — this
mirrors the SVG behaviour where the pattern is in flow space and scales).

**Open question:** should the background pattern be defined in flow space (scales
with zoom, as in Svelte Flow) or in screen space (fixed density)? See Q-08.

## 4. Drawing nodes

### 4.1 Default node rendering

A node of screen size `w × h` is drawn as:

```
╭──────────────╮
│ Node Title   │
│ body line 1  │
╰──────────────╯
```

- Border: rounded corners (`╭╮╰╯`) for the default type; square (`┌┐└┘`) for
  `group`.
- Title: first line of content, styled with `Theme.NodeTitle`.
- Body: remaining lines, styled with `Theme.NodeBody`.
- Content that does not fit is clipped, not wrapped (wrapping would change the
  node's height, which is declared).

### 4.2 Node types

| Type | Rendering |
| --- | --- |
| `default` | Rounded box, title + body, one implicit source handle on the right, one implicit target handle on the left. |
| `input` | Box + a single **target** handle on the left. |
| `output` | Box + a single **source** handle on the right. |
| `group` | Square, dashed or faint border, title only, acts as a container. |

### 4.3 Custom node renderers

```go
type NodeRenderer func(ctx NodeRenderContext) []string
```

The renderer returns the *content lines* of the node (without the border); the
framework draws the border and clips. A richer variant may return a full
`NodeRenderResult{ Lines []string; Border bool; Size *Dimensions }`.

Registration:

```go
r := render.New(render.RendererOptions{})
r.RegisterNodeType("service", func(ctx render.NodeRenderContext) []string {
    return []string{
        lipgloss.NewStyle().Bold(true).Render(ctx.Node.Data.(Service).Name),
        ctx.Node.Data.(Service).Status,
    }
})
```

### 4.4 Handles

A handle is a point on the node's border, drawn as a glyph:

| State | Glyph |
| --- | --- |
| source | `●` |
| target | `○` |
| hovered / connectable-pending | `◉` |
| invalid target | `×` |

Handles are drawn on the border cell of the node. A handle on the *right* edge of a
node at offset `0.5` is drawn at the cell whose column is `nodeRight`, row
`nodeTop + round(h*0.5)`.

Handles are only drawn when they are *relevant*:
- the node is hovered or selected or focused, or
- a connection is in progress, or
- `AlwaysShowHandles` is enabled.

This keeps the canvas readable — the main visual difference from Svelte Flow.

### 4.5 Selection styling

| Element | Selected appearance |
| --- | --- |
| Node | Border colour from `Theme.NodeSelected`, and elevation (z-index bump) if `ElevateNodesOnSelect` |
| Edge | Colour from `Theme.EdgeSelected`, and raised above other edges |
| Focused (keyboard) | Distinct title/label style, e.g. `Theme.Focus` |

## 5. Drawing edges

### 5.1 Path computation

The path is computed in **flow space** using the same algorithms as
`@xyflow/system`:

- `Step` — orthogonal: out from the source, along, into the target. This is the
  **default**, and it is the only routing that a cell grid can draw faithfully.
- `SmoothStep` — orthogonal with rounded corners (`borderRadius`).
- `Straight` — a line.
- `Bezier` — cubic bezier; control points depend on the source/target handle
  sides and the `curvature` factor.

Each returns a polyline plus the label position (the midpoint of the path).

Two of xyflow's constants are measured in SVG units, where a node is much wider
than it is here, so they are scaled down to cells: the edge `offset` is 2 cells
rather than 20, and the `borderRadius` is 1 cell rather than 5. An offset of 20
cells would push the bend a whole node-width away from the handle.

> **Why the default is orthogonal, and not a bezier.** A terminal is a grid of
> cells. A bezier is a smooth curve, and the only way to draw a curve on a grid
> is to approximate it with diagonal cells — which comes out as a staircase of
> `╲` and `╱` glyphs, and reads as a zig-zag rather than a line. An orthogonal
> route is made of the same box-drawing characters the grid is built from, and
> the corners join seamlessly. This is the one deliberate divergence from
> Svelte Flow, whose default is a bezier; the bezier is still available by
> naming the type `"bezier"`.

### 5.2 Rasterisation

The polyline is transformed to screen space, then walked cell by cell. For each
cell the renderer chooses the box-drawing glyph that best matches the local
direction:

| Direction | Glyph |
| --- | --- |
| → | `─` |
| ↓ | `│` |
| ↘ | `╲` |
| ↗ | `╱` |
| corner down-right | `┌` |
| corner down-left | `┐` |
| corner up-right | `└` |
| corner up-left | `┘` |
| tee | `├` `┤` `┬` `┴` |
| cross | `┼` |

Implementation: a standard *line rasteriser* that, for each cell, records the set
of directions entering/leaving and maps it to a glyph via a lookup table. This is
the same technique used by terminal drawing libraries.

At joints (where two segments meet) the renderer resolves the glyph by combining
direction masks, preferring the "heavier" glyph (e.g. `┼` over `─`).

The diagonal glyphs are the exception rather than the rule: an orthogonal edge
never produces one. Only an explicitly-typed bezier draws a run of diagonals,
and a smoothstep edge draws one at each rounded corner.

### 5.3 Conflicts

Two edges wanting the same cell is common. Resolution order (first wins):

1. The edge whose z-index is higher.
2. The edge closer to the pointer (only meaningful for the hovered edge).
3. The edge added later.

Node frames always win over edges (they are drawn later).

### 5.4 Markers

A marker is drawn at the path endpoint, occupying a `w×h` cell region:

| Marker | Glyph |
| --- | --- |
| `Arrow` | `>` |
| `ArrowClosed` | `▶` |
| `Circle` | `○` |
| `Square` | `□` |
| `Diamond` | `◆` |

Markers are clipped to the canvas. When the edge endpoint is on a node border, the
marker is drawn *outside* the node (the node is drawn later and would cover it) —
so markers are drawn after nodes when they would be occluded. **Decision:** draw
markers in a separate pass after nodes, positioned so they do not overlap the
target node's border.

### 5.5 Edge labels

The label is drawn at the path's label position, centred, with an optional
background (a filled rect in the background colour) so it stays legible over the
edge. If the label does not fit in the remaining space at that position, it is
skipped.

### 5.6 Animated edges

An animated edge is drawn with a dashed pattern: cells along the path are drawn
only where `floor(pathIndex / dashLength) % 2 == 0`, or with a "marching ants"
effect where the dash offset advances with time (requires a redraw tick).

### 5.7 Optional Braille mode

A Braille renderer uses the Unicode Braille patterns (U+2800–U+28FF), which encode
a 2×4 dot matrix per cell. This gives sub-cell resolution for bezier edges at the
cost of not being able to draw text on the same cell.

**Decision:** Braille is an *alternative edge renderer*, selectable per edge type
or globally; the default remains box-drawing. See Q-07.

## 6. Controls and panels

> The minimap was removed from the feature set — see
> [requirements/10-out-of-scope.md](../requirements/10-out-of-scope.md) REQ-OUT-011.

### 6.1 Controls

The controls are a vertical or horizontal stack of buttons in a corner. Each button
is a glyph:

| Button | Unicode | ASCII | Nerd Font |
| --- | --- | --- | --- |
| Zoom in | `⊕` | `+` | `fa-plus-circle` |
| Zoom out | `⊖` | `-` | `fa-minus-circle` |
| Fit view | `⤢` | `F` | `⤢` |
| Lock (toggle interactivity) | `▣` / `▢` | `L` / `U` | `fa-lock` / `fa-unlock` |

Every glyph is one cell wide, so that every button of the stack is the same
size. The width of a button is derived from its glyphs rather than hardcoded,
so a glyph set that uses a wider glyph still produces a button that contains
it (REQ-CHROME-016).

Buttons are hoverable (highlighted), clickable, and reachable by keyboard focus
(REQ-CHROME-012). When the lock is engaged, all graph-mutating gestures are
disabled — panning and zooming still work.

### 6.2 Panels

A panel is a rectangular region at one of the nine `PanelPosition`s with a
padding, drawn as an opaque rounded box. The host supplies its content as
pre-rendered lines.

The library ships three standard panels — a **help bar** generated from the
`KeyMap`, a **node inspector** for the focused node, and a **node palette** listing
the registered node types — and every one of them can be replaced by the host
(REQ-CHROME-022, REQ-CHROME-023).

A panel's position is part of its content, so a host that wants a standard
panel somewhere else wraps it and changes the position. The demo shows the
help bar, whose own position is along the bottom of the canvas: the demo
frames the whole graph, and a panel in the middle of an edge would be on top
of the node nearest to it.

Two panels on the same cells are unreadable, so the renderer draws one of
them: a panel that would land on a panel that is already drawn is not drawn
(REQ-CHROME-017). The panels are considered in the order the host gave them,
so the first one wins. On a canvas too small for every panel, the chrome
chooses — and the ones it drops are the ones the host put last.

### 6.3 Chrome hit-testing

Chrome is composited with `lipgloss.Layer` and `lipgloss.Compositor`, whose
`Hit(x, y)` returns the top-most chrome layer with a non-empty id at a point.
This is what makes a control button clickable without the graph layer needing to
know about chrome.

## 7. The chrome in one place

The controls and the panels are the same kind of thing: a block of content at a
fixed screen position, with an id, and a hit region.

| | Controls | Panels |
| --- | --- | --- |
| Content | a stack of buttons | whatever the host supplies |
| Id | `control:zoom-in`, `control:zoom-out`, `control:fit-view`, `control:lock` | the panel's own id |
| Position | one of the nine `PanelPosition`s | one of the nine `PanelPosition`s |
| Hit region | the button's cells | the panel's box |

The controls' ids are the *same* ids the engine uses for its chrome focus, so
that the keyboard and the pointer can never disagree about what a button is.

## 8. Frames and performance

Rendering is synchronous and runs on the Bubble Tea update loop. To avoid
re-rendering when nothing changed, the adapter caches the last rendered
`(storeRevision, width, height, theme)` tuple and skips the render if unchanged.

For very large graphs the renderer uses:

- **Culling** — elements whose screen rect does not intersect the canvas rect are
  skipped (default on).
- **Edge path caching** — the sampled polyline is cached per edge and invalidated
  when the viewport or the endpoints change.
- **Budgeted drawing** — if the number of visible elements exceeds a threshold,
  the renderer switches to a "dots only" mode for edges and simple frames for
  nodes, and says so in the status bar.

## 9. Theme

```go
type Theme struct { /* see api.md §6.2 */ }
```

Two themes ship by default (`DefaultDarkTheme`, `DefaultLightTheme`). A theme
holds Lip Gloss styles; `lipgloss` handles ANSI colour degradation automatically.

Node-type-specific styles live in `Theme.NodeTypes map[string]NodeTheme`.

## 10. Golden-file tests

Each rendering test writes the canvas to a `.golden` file containing the raw text
and (optionally) the ANSI styling. The test compares byte-for-byte. Reviewers
regenerate goldens with:

```sh
go test ./render/... -update
```

Golden files cover: each built-in node type, each edge type, markers, labels,
animated edges, the controls, panels, the background patterns, the
selection rectangle, and the connection line in valid/invalid states.
