# ADR-0010 — Scope decisions: minimap removed, standard panels shipped

- **Status:** Accepted
- **Date:** 2026-11-30
- **Deciders:** ben-coeppicus

## Context

While expanding the requirements batches to full depth, several scope questions
surfaced that the original plan had not settled:

1. Whether the minimap should be built at all.
2. Whether the library should ship standard panels (inspector, palette, help bar)
   or leave all chrome to the host.
3. What performance target to design against.
4. What the smallest supported terminal is.
5. Whether the library should be able to export a graph as plain text.
6. Whether SVG export is in scope.

## Decision

### 1. The minimap is removed

**Not implemented, ever** (for now). See REQ-OUT-011.

**Rationale.** ADR-0005 already established that zooming out degrades the canvas
into a schematic overview of the whole graph — frames, handles and node types
remain visible, only text disappears. A minimap is therefore a *second, smaller
copy of information the canvas already shows*, competing for screen space with the
graph itself. The background grid supplies the scale reference a minimap would
provide.

**Escape hatch.** The panel API (REQ-CHROME-020) is public, so a host that wants a
minimap can build one on top of the graph.

### 2. The library ships standard panels *and* an extension point

The library ships three standard panels — a **help bar** (generated from the
`KeyMap`, so it can never drift from the real bindings), a **node inspector**
(for the focused node) and a **node palette** (driven by the node-type registry) —
and every one can be replaced by the host (REQ-CHROME-022, REQ-CHROME-023).

**Rationale.** "Both" is the right answer: the standard panels cover the common
case out of the box, and the consumer must always be able to win. The palette
reads from the node registry and the help bar reads from the key map, so neither
can disagree with the system it describes.

### 3. Performance target

**500 nodes and 500 edges at 120×40 cells, p95 frame time under 16 ms**
(REQ-QUAL-010), with interaction latency under 1 ms (REQ-QUAL-011).

**Rationale.** 16 ms is a 60 fps frame. 500 nodes is well beyond what a typical
workflow graph contains, and it is achievable with culling and a pure renderer.
Going to 1000+ nodes would force incremental rendering and complicate the golden
test story (ADR-0008) for a case that has not been shown to matter.

### 4. Minimum terminal size

**40×10 cells**, fully usable (REQ-QUAL-040).

**Rationale.** Small terminals are common over SSH, which is a target we
explicitly support (Wish). Below that size the adapter shows a resize hint rather
than a broken canvas.

### 5. Plain-text export is in scope

`engine.WriteText` renders the graph as an indented text tree (REQ-QUAL-032).

**Rationale.** A terminal has no accessibility tree, so a text dump is the
closest equivalent — it is screen-reader readable, diffable and loggable. It is
also the cheapest possible "export" and it costs us almost nothing.

### 6. SVG export is out of scope

Recorded as REQ-OUT-002. We already compute SVG-compatible path geometry, so this
could be added later in roughly a day; it is a serialisation concern rather than a
graph concern.

## Consequences

- The feature set is smaller and each remaining feature is better funded.
- Batch 04's layer order, batch 07's contents and the design docs' chrome
  sections no longer mention a minimap.
- The renderer is deliberately *not* incremental (ADR-0008), which keeps golden
  testing deterministic. The 500-node target is what makes that affordable.
- The standard panels make the library more useful out of the box, at the cost of
  a larger public surface (`Options.Panels`) that must stay stable.
