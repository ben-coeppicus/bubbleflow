# ADR-0012 — Naming conventions

> **Amended by [ADR-0019](ADR-0019-the-model-and-the-engine.md).** The
> conventions stand, and the identifier list in
> [`../design/naming.md`](../design/naming.md) is the current one. The names it
> gives for the engine package are stale: `core` is now `model` and `engine`.

- **Status:** Accepted
- **Date:** 2026-11-30
- **Deciders:** ben-coeppicus

## Context

The last open question before implementation was naming. It touches every
exported identifier, so getting it wrong means renaming across the codebase, the
tests and every document. The two candidate philosophies were:

- **maximum Svelte Flow parity** — `Node.Position`, `Edge.SourceHandle`,
  `OnNodesChange`, `nodeOrigin`. Easiest to port documentation from, but it
  imports JavaScript naming conventions into Go.
- **maximum Go idiom** — `Node.Pos`, `Edge.SourceHandleID`, `SetViewport`. Clean,
  but the connection to Svelte Flow's documentation is lost.

A hybrid was also available, and it is the one that preserves both properties:
Svelte Flow's *domain vocabulary* with Go's *API ergonomics*.

## Decision

### The eight rules

1. **Svelte Flow's domain vocabulary, Go's ergonomics.** `Node`, `Edge`,
   `Handle`, `Viewport`, `Selection`, `Position`, `Marker` are the concept names.
   `SetViewport`, `NewNode`, `ID`, `UpdateNode(id, fn)` are the Go shapes.
2. **The package name scopes the type.** `core.Node`, not `core.FlowNode`.
3. **Type-prefixed constants.** `PositionTop`, `HandleSource`, `SelectionFull` —
   a constant's name alone tells you its type.
4. **`ID`, and ids are strings.** `ID string` everywhere; `Id` is not Go.
5. **Accessors omit `Get`.** `store.Viewport()`, not `store.GetViewport()`.
6. **Setters are `SetX`; mutators are verbs.** `SetViewport` replaces a value;
   `UpdateNode(id, fn)` mutates in place.
7. **No interface prefixes.** `Layout`, `NodeRenderer`, `Panel` — never `ILayout`.
8. **Errors are sentinels** prefixed `bubbleflow:`, matched with `errors.Is`.

### Also decided

| Question | Decision |
| --- | --- |
| Engine package name | `core` (unchanged from ADR-0001) |
| Host ergonomics | Subpackages only; no root convenience package |
| Type prefixes | None — `core.Node`, not `core.FlowNode` |
| Callback fields | `OnXxx` — `Events.OnNodeClick`, `Events.OnConnect` |
| Edge handle references | `Edge.SourceHandleID *string` / `Edge.TargetHandleID *string` |
| Enum constants | Type-prefixed: `PositionTop`, `HandleSource`, `SelectionFull` |

The full identifier list is in [`../design/naming.md`](../design/naming.md).

## Consequences

- A host writes `core.Node`, `core.Store`, `render.Renderer`, `tea.Model`.
  Four import paths, no root package, one canonical name per type.
- Documentation written for Svelte Flow transfers conceptually; the *names* are
  predictable to a Go reader.
- `Events` groups every handler in one struct, so `Options` stays navigable
  (ADR-0011) and the handler list is discoverable in one place.
- `UpdateNode(id, func(*Node))` rather than `SetNode(Node)` is the only
  mutation form, so a caller cannot clobber a concurrent change.
- The tri-state capability flags are `*bool` fields, with `core.Bool(b)` as the
  ergonomic constructor (REQ-MODEL-015).
- Naming is now settled enough to write `core` without further churn.
