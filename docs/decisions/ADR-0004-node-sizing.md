# ADR-0004 — Node sizing: declared, with opt-in auto-measure

- **Status:** Accepted
- **Date:** 2026-11-30
- **Deciders:** ben-coeppicus

## Context

In a browser, Svelte Flow measures a node's DOM box and stores it in
`node.measured`. The library can therefore accept nodes without a size and
discover it at runtime.

A terminal cannot measure text. A node's size in cells must be known before it can
be drawn, hit-tested, or have its bounds computed.

## Decision

`model.Node.Width` / `model.Node.Height` are **authoritative** when non-zero, and
are expressed in cells.

A custom node renderer may additionally report a measured size
(`render.NodeRenderResult.Size`), which the store caches in `Node.Measured` and
uses as the fallback when `Width`/`Height` are unset. This "auto-measure" mode is
opt-in per renderer.

`InitialWidth`/`InitialHeight` preserve Svelte Flow's notion of a pre-measurement
size for layout algorithms that need it.

## Consequences

- Every node must either declare a size or have a renderer that reports one.
  `model` provides sensible defaults per built-in node type (e.g. derived from the
  label length) so the common case is friction-free.
- `Measured` remains meaningful, preserving the Svelte Flow mental model and
  keeping `updateNodeInternals` useful for renderer-driven sizes.
- Bounds and hit-testing all have a reliable size to work with.
- When a label is longer than the declared width it is **clipped**, not wrapped,
  because wrapping would change the node's height and thus its declared size.
