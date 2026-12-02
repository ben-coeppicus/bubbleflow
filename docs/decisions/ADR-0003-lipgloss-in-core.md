# ADR-0003 — `core` depends on Lip Gloss for styling

> **Amended by [ADR-0019](ADR-0019-the-model-and-the-engine.md).** The decision
> stands and the package that holds the styles is now `model`: `Node.Style` and
> `Edge.Style` are still `lipgloss.Style` values.

- **Status:** Accepted
- **Date:** 2026-11-30
- **Deciders:** ben-coeppicus

## Context

Nodes and edges need per-element styling (border colour, fill, title style) and
the library needs a theming mechanism (default/input/output/group node types,
selected states, controls and panels).

Three options were considered:

- A. `core` stores `lipgloss.Style` values directly.
- B. `core` defines its own minimal `Style` interface; `render` adapts it.
- C. Styles live only in the `render` layer, keyed by node type and state.

## Decision

**Option A.** `core` imports `charm.land/lipgloss/v2` and stores
`lipgloss.Style` on `Node` and `Edge`.

Rationale: Lip Gloss is pure Go, has no Bubble Tea dependency, is the de-facto
styling standard in the Charm ecosystem, handles true-colour degradation
automatically, and users will expect to be able to write
`node.Style = lipgloss.NewStyle().Border(lipgloss.RoundedBorder())`.

Option B costs boilerplate and a conversion layer for no benefit (Lip Gloss is
already the only styling implementation we intend to support).
Option C makes per-node styling impossible without inventing a parallel mechanism.

## Consequences

- `core` gains a dependency on `lipgloss/v2` but *not* on `bubbletea/v2`; the
  "core is headless and framework-free" rule from ADR-0001 is preserved.
- Styles are values and are trivially copyable and comparable by behaviour.
- A user who wants a different styling backend must implement a small adapter;
  acceptable for v1.
