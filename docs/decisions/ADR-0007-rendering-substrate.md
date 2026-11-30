# ADR-0007 — Rendering substrate: Lip Gloss Canvas, Ultraviolet and x/ansi

- **Status:** Accepted
- **Date:** 2026-11-30
- **Deciders:** ben-coeppicus

## Context

`design/architecture.md` originally specified a hand-rolled cell canvas:

```go
type Cell struct {
    Rune  rune
    Style lipgloss.Style
}
type Canvas struct { cells []Cell; w, h int }
```

While surveying the Charm ecosystem we found that the ecosystem already provides
everything this needs, and better:

- `charm.land/lipgloss/v2` has `lipgloss.Canvas` — a cell buffer implementing
  `uv.Screen` and `uv.Drawable`, with `SetCell`, `CellAt`, `Clear`, `Resize`,
  `Compose`, `Draw` and `Render`.
- `charm.land/lipgloss/v2` has `lipgloss.Layer` (positioned, z-ordered content
  with an ID) and `lipgloss.Compositor` (flattens, sorts by z, draws, and
  **hit-tests** via `Compositor.Hit(x, y) LayerHit`).
- `charm.land/ultraviolet` provides `uv.Cell`, `uv.Style`, `uv.Link`,
  `uv.NewStyledString`, `uv.Border` (borders that draw directly into a screen) and
  a constraint-based `uv/layout` engine.
- `charm.land/x/ansi` provides ANSI-aware `Truncate`, `Cut`, `Wrap`, an `ansi.Style`
  builder and `ansi.Color`.
- `charm.land/x/cellbuf` provides a general-purpose cell buffer with cells, lines,
  wrapping and pens — a second implementation of the same idea.

Rolling our own would mean re-implementing wide-character handling, combining
runes, hyperlinks, ANSI-aware truncation and trailing-space trimming — all of
which are subtle and easy to get wrong.

## Decision

1. **The render target is `*lipgloss.Canvas`.** We do not define our own cell
   type. `render.Renderer.Render` fills a `lipgloss.Canvas` and returns it;
   `tea.Model.View` calls `Canvas.Render()` to produce the styled string.

2. **The graph layers (background, edges, nodes, overlays) are drawn by our own
   code, writing cells directly.** We do *not* create one `lipgloss.Layer` per
   node, because:
   - an edge is a polyline, not a rectangular block of text, and must be
     rasterised with direction-aware glyphs;
   - a `Layer`'s content is a pre-rendered string, so a per-node layer means
     parsing a styled string per node per frame;
   - we need flow-space, distance-based hit-testing for edges and handles anyway,
     so one geometric hit-test path is simpler than two.

3. **The chrome layers (controls, panels) use `lipgloss.Layer` and
   `lipgloss.Compositor`.** These *are* rectangular blocks of text at a fixed
   screen position, and `Compositor.Hit` gives us exactly the bounding-box
   hit-testing a button needs, with IDs.

4. **Styling flows through Lip Gloss.** Node and edge styles are
   `lipgloss.Style` (ADR-0003). Node frames are produced with
   `lipgloss.Style.Border(...)` and drawn via `uv.NewStyledString`. Glyphs we
   draw ourselves (edges, handles, markers) use `uv.Cell` with a `uv.Style`
   built from `ansi.Style`.

5. **Truncation and wrapping use `x/ansi`**, which is ANSI-aware.

### The one gap

There is no public `lipgloss.Style → uv.Style` converter. Plan:

- **Phase 1:** render styled blocks through `lipgloss.Style.Render()` +
  `uv.NewStyledString(...).Draw(canvas, area)`.
- **Optimisation (only if profiling demands it):** write a small converter for the
  style properties we support (fg, bg, bold, italic, underline, reverse).

## Consequences

- We drop our own `Cell`/`Canvas` types from the public API. `render.Renderer`
  exposes `*lipgloss.Canvas`.
- Wide characters, combining runes, OSC 8 hyperlinks and correct trailing-space
  trimming come for free.
- The `render` package gains dependencies on `lipgloss/v2`, `ultraviolet` and
  `x/ansi`. All three are pure Go and terminal-agnostic.
- We inherit Lip Gloss's `Canvas.Render()` behaviour of trimming trailing spaces,
  which we must account for when the background pattern is drawn (a styled
  background needs its padding preserved).
- Layer-based chrome means the controls and panels are positioned in *screen*
  space and never pan — which is what we want.
