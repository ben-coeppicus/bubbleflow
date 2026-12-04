# ADR-0011 — API shape: nested options, immutable snapshots, a Frame wrapper, a panels package

> **Amended by [ADR-0019](ADR-0019-the-model-and-the-engine.md).** The decision
> stands — nested options, an immutable snapshot, a `Frame` wrapper and a panels
> package — but `core.Snapshot` is `engine.Snapshot`, and the package graph now
> reads `model` → `engine` → `render` → `panels` → `tea`.

- **Status:** Accepted
- **Date:** 2026-11-30
- **Deciders:** ben-coeppicus

## Context

With the requirements written, the public API's shape became the last thing
standing between the documents and an implementation. Eight questions were open:
how `Options` is structured, what renderers receive, what `Render` returns, where
the standard panels live, how host panels interact with standard ones, whether a
CLI ships, whether one application can host several graphs, and who owns the
terminal modes.

## Decision

### 1. `Options` is grouped into sub-structs

```go
type Options struct {
    Viewport    ViewportOptions
    Nodes       NodeOptions
    Edges       EdgeOptions
    Interaction InteractionOptions
    Chrome      ChromeOptions
    Rendering   RenderingOptions
    Events      EventHandlers
}
```

**Rationale.** A flat struct would have grown past sixty fields, which is hard to
scan and impossible to extend without merge conflicts. Nested groups let each
concern evolve on its own, and `Options{Interaction: InteractionOptions{…}}`
still reads clearly.

**Consequence.** `Options` is no longer comparable with `==` in a useful way and
must be built field by field. That is already true of any struct containing a
`KeyMap`.

### 2. Renderers receive an immutable `core.Snapshot`

```go
func (r *Renderer) Render(snapshot core.Snapshot, w, h int) *Frame
```

**Rationale.** Purity (REQ-RENDER-002) is much easier to *guarantee* than to
*convention*. A snapshot cannot be mutated, so a renderer cannot accidentally
change the model. It also makes rendering testable without constructing a store.

**Consequence.** `core` must provide a `Snapshot` type — a read-only view of the
nodes, edges, selection, focus, viewport and options, valid only for the
duration of a render.

### 3. `Render` returns a `*render.Frame`, not a bare canvas

```go
type Frame struct{ canvas *lipgloss.Canvas }
func (f *Frame) String() string
func (f *Frame) Width() int
func (f *Frame) Height() int
func (f *Frame) CellAt(x, y int) rune
func (f *Frame) Canvas() *lipgloss.Canvas
```

**Rationale.** ADR-0007 makes `lipgloss.Canvas` the substrate, but exposing it
directly would put a Charm type in our headline API and make the substrate
impossible to swap. The wrapper is a few lines and keeps the door open.

**Consequence.** Hosts that want the raw canvas can still get it via
`Frame.Canvas()`.

### 4. The standard panels live in a `panels` package

```
core/  →  render/  →  panels/
```

**Rationale.** The help bar, inspector and palette are a distinct concern with
their own tests. Keeping them out of `render` stops that package from growing,
and the one-way dependency keeps the graph engine free of UI-panel concerns.

**Consequence.** `render` must not import `panels`. The `tea` adapter wires the
standard panels in by default (opt-in via options), which means `tea` depends on
`panels`.

### 5. A host panel at the same position replaces the standard one

**Rationale.** The simplest rule to explain and to implement: "put your panel
where ours is and it takes over." A host that wants the standard panel back
must remove theirs, which is a deliberate act.

### 6. The library ships a CLI: `demo`, `render`, `serve`

**Rationale.** The CLI is the fastest demonstration of the library, and `serve`
(Wish) gives the SSH-hosted editor a home. It also proves the library works
over a slow, mouse-less, possibly monochrome link.

### 7. One `*Store` per flow

**Rationale.** Go's composition handles multiple graphs; a single store with
named graph sets would complicate every operation for a rare need.

### 8. The adapter requests the terminal modes

**Rationale.** The `tea` adapter asks for alt-screen and `MouseModeCellMotion`,
and the host can still override the returned `tea.View`. Requesting them
centralises the decision so most hosts do not have to think about it.

## Consequences

- `core` gains a `Snapshot` type and a `HandleMode` enum.
- `render` gains a `Frame` type and a `GlyphSet` enum with three values
  (ASCII, Unicode, Nerd Font), per REQ-RENDER-044.
- The theme moves out of `core.Options` (it was a layering error in the first
  draft: `render` depends on `core`, so `core` cannot reference `render.Theme`).
- The package graph becomes `core ← render ← panels ← tea`, plus `cmd/bubbleflow`
  and `examples/` at the leaves.
- `charm.land/x/nerdfont` becomes a dependency of `render` for the Nerd Font
  glyph set. It is not runtime-detectable, so it is opt-in via
  `Options.GlyphSet`.
