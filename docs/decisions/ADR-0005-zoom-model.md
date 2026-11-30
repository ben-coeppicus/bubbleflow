# ADR-0005 — Continuous zoom with a text-visibility threshold

- **Status:** Accepted
- **Date:** 2026-11-30
- **Deciders:** ben-coeppicus

## Context

The browser applies an SVG transform, so node frames *and* their text scale
together. A terminal can scale neither: a glyph is a glyph.

Two candidate models:

- **Discrete zoom levels** (0.5 / 0.75 / 1 / 1.5 / 2): text is always drawn,
  everything is crisp, but panning between levels is jumpy and `fitView` has to
  choose a level.
- **Continuous zoom**: the transform is a float, exactly as in Svelte Flow.

## Decision

**Continuous zoom**, with two adjustments:

1. Node and edge **geometry** scales with the zoom, quantised to whole cells.
2. Node **text** and edge labels are drawn only when
   `zoom >= TextZoomThreshold` (default `0.6`), and are then drawn at 1× size.

The result is that zooming out degrades gracefully into a "schematic" overview —
frames, handles and node types remain visible — which doubles as an in-place
overview of the whole graph. (This is also why a separate minimap is unnecessary:
see REQ-OUT-011.) It also mirrors the Svelte Flow behaviour where text becomes
unreadable when zoomed far out.

## Consequences

- `fitView` can produce fractional zoom levels; that is fine.
- At low zoom the user loses information; the keyboard and the background grid
  remain the way to navigate.
- The text threshold is configurable (`Options.TextZoomThreshold`), and setting it
  to `0` disables the behaviour entirely (text always drawn, clipped).
- Geometry quantisation means a node may be one cell wider or narrower than the
  exact transform implies; documented as accepted behaviour.
