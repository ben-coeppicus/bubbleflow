# ADR-0001 — Package decomposition: core / render / tea

> **Superseded by [ADR-0019](ADR-0019-the-model-and-the-engine.md).** The
> decomposition stands — an engine that knows nothing about terminals, a
> renderer, and an adapter — but `core` was split into `model` and `engine`,
> and the panels became a package of their own.

- **Status:** Superseded by ADR-0019
- **Date:** 2026-11-30
- **Deciders:** ben-coeppicus

## Context

The engine has three separable concerns:

1. the graph model and the interaction state machine,
2. rasterising a graph into a terminal cell buffer,
3. translating a host terminal's events (Bubble Tea) into engine events.

Concern (3) is inherently tied to one TUI framework. Concern (1) is the part most
likely to contain subtle bugs and is the part we most want to unit-test without a
terminal. Concern (2) is the part most likely to be swapped (e.g. for an SVG
backend or a text dump).

## Decision

Three packages:

- `github.com/ben-coeppicus/bubbleflow/core` — model, store, geometry, interaction
  state machine. **No dependency on Bubble Tea.**
- `github.com/ben-coeppicus/bubbleflow/render` — cell canvas, rasterisers, themes.
- `github.com/ben-coeppicus/bubbleflow/tea` — the Bubble Tea adapter.

`core` **may** depend on `lipgloss/v2` (see ADR-0003) but not on `bubbletea/v2`.
`render` may depend on `core`. `tea` depends on both.

## Consequences

- The engine is testable headlessly: the entire interaction state machine can be
  driven by synthetic `core.PointerEvent` values in ordinary Go tests.
- A non-Bubble-Tea host (tview, tcell) only needs to reimplement the thin `tea`
  layer's job, which is input translation + view construction.
- Slightly more import ceremony for users: `core.NewStore`, `render.New`,
  `tea.New`.
- The `render` package can later grow alternative backends (SVG export, plain-text
  tree dump) without touching `core`.
