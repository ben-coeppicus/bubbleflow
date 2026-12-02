# 08 — Roadmap

**Status:** Agreed v1.0

The roadmap is expressed in terms of *observable capability*, not tasks, so that
each phase ends in something demonstrable.

## Cross-cutting — recordings and regression

**Every phase that ships a user-visible feature must also ship a tape.**

Each feature area gets:

- a `.tape` under `tapes/`, listed in `tapes/manifest.md`,
- a committed GIF in `docs/assets/`, embedded in the documentation,
- a committed `.ascii` transcript in `testdata/tapes/`, diffed in CI,
- at least one `x/vttest` cell-level snapshot test.

The tape is not a separate task bolted on at the end — it is written alongside
the feature, because writing it is how you discover that the feature is hard to
explain. See [batch 11](../requirements/11-recording-and-visual-testing.md) and
[ADR-0013](../decisions/ADR-0014-recording-and-visual-regression.md).

The tooling itself lands in **Phase 0**, so that the very first feature already
has a tape.

## Phase 0 — Foundations *(current)*

**Outcome:** the engine's skeleton exists and is documented; nothing is user-visible
yet.

- [x] Research the Svelte Flow feature surface (`02`).
- [x] Vision, scope, architecture, requirements, API, interaction and rendering specs.
- [x] Requirements expanded to full depth across eleven batches, all defaults
      confirmed, no open questions.
- [x] Naming conventions and the full public API surface fixed (ADR-0012).
- [x] Set up the recording pipeline: `tapes/_base.tape`, `tapes/manifest.md`,
      the `task tapes` and `task check-tapes` targets, and the CI workflow.
- [x] Choose the module path and repository layout.

**Exit criteria:** every "Must" question in `09` is answered and the docs are marked
*Agreed*.

## Phase 1 — Core model & geometry

**Outcome:** a headless engine that can hold a graph and answer geometric queries.

- [x] `model` package: `Node`, `Edge`, `Handle`, `Marker`, `Viewport`, `Extent`, `Origin`.
- [x] `Store` with node/edge CRUD, selection, focus, viewport accessors.
- [x] Geometry: `Project`/`Unproject`, `GetNodesBounds`, `GetViewportForBounds`,
  `GetIncomers`/`GetOutgoers`/`GetConnectedEdges`, `AddEdge`.
- [x] Edge path maths ported from `@xyflow/system`: orthogonal (the default),
  straight, smoothstep, bezier — in `model/path.go`.
- [x] Change model: `Change`, `ChangeSet`, `OnChange`, explicit `Batch`,
  unsubscribe functions.
- [x] Options, `KeyMap`, `EventHandlers`, pointer and key event types.
- [x] Tests: unit tests for all of the above + invariants.
- [x] Interaction state machine: hit-testing, drag, connect, reconnect, resize,
  rubber-band selection, keyboard navigation.

**Exit criteria:** `REQ-MODEL-*`, `REQ-STORE-*`, `REQ-VIEW-*` implemented and tested.

## Phase 2 — Rendering core

**Outcome:** you can print a static graph to the terminal.

- [x] `render` package built on `lipgloss.Canvas` (ADR-0007): cell writes, styled
  string drawing, `uv.Cell` glyph placement.
- [x] Box-drawing glyph selection and the line rasteriser.
- [x] Background patterns.
- [x] Built-in node renderers (default, input, output, group) and the node registry.
- [x] Built-in edge renderers and the edge registry.
- [x] Theme + default dark/light themes.
- [x] Golden-file test harness (`x/exp/golden`, ADR-0008).

**Exit criteria:** batch 04 implemented; goldens exist for every built-in node
type, edge type, theme, background and controls.

## Phase 3 — Bubble Tea adapter & interaction

**Outcome:** an interactive graph in a terminal.

- [x] `tea` package: the adapter, the key and mouse translation, the
      double-click detection.
- [x] `panels` package: the help bar, the inspector and the palette.
- [x] Pointer and keyboard gestures: drag, connect, reconnect, resize,
      rubber-band selection, keyboard navigation.
- [x] Keyboard-driven connect, reconnect and resize modes, so that every
      gesture the pointer can start has a keyboard equivalent.
- [x] Event handlers: the whole callback surface.
- [x] End-to-end tests that run the examples in a virtual terminal.

**Exit criteria:** the examples run and are drivable with the keyboard alone.

## Phase 4 — Chrome & polish

**Outcome:** it looks and feels like a product.

- [x] Background (screen-space patterns).
- [x] Controls (zoom in / out / fit view / lock), keyboard-reachable.
- [x] The panel API, plus the standard help bar, inspector and palette in the
      `panels` package.
- [x] Node/edge toolbars.
- [x] Edge labels, markers, animated edges.
- [x] Culling and edge path caching.
- [x] Text-zoom threshold behaviour.
- [x] Three glyph sets: ASCII, Unicode (default), Nerd Font (opt-in).

**Exit criteria:** batch 07 implemented.

## Phase 5 — Subflows

**Outcome:** nested graphs.

- [x] `ParentID` semantics, relative positioning, clipping, `ExpandParent`, nesting.
- [x] The parent is drawn beneath its children, whatever the z-index.
- [x] A hidden group hides its subtree; a deleted group takes its subtree with it.
- [x] The store resolves the parent chain once (ADR-0016).

**Exit criteria:** `REQ-SUB-*` implemented.

## Phase 6 — Examples, CLI & documentation

**Outcome:** people can use it.

- [x] `examples/basic` — the 30-line graph.
- [x] `examples/workflow` — a full editor (drag, connect, select, delete).
- [x] `examples/subflow` — nested groups.
- [x] `examples/custom-nodes` — a registry with custom renderers.
- [x] `examples/markdown-node` — Glamour-rendered node content.
- [x] `examples/inspector` — the standard panels.
- [x] `examples/showcase` — the seventeen demonstration scenes the tapes record.
- [x] `examples/headless` — the engine without a terminal.
- [x] `examples/ssh` — a flow editor served over SSH via Wish.
- [x] `cmd/bubbleflow` — a Fang-powered CLI: `demo`, `render <file>`, `serve --addr`.
- [x] `cmd/bubbleflow serve` — the editor over SSH (Q-61 / ADR-0011).
- [x] README, godoc examples, a "porting from Svelte Flow" guide.
- [x] The tape suite: one per feature area, with a GIF and a transcript.

## Phase 7 — v1.0 hardening

- [x] Performance benchmark at 500/500 nodes & edges.
- [x] Race detector clean.
- [x] `staticcheck` clean.
- [x] Undo/redo: decided and deferred to the host (Q-13, `REQ-STORE-003`).
      The change stream is the substrate a host builds undo/redo on.
- [x] API stability commitment: [`../design/api-stability.md`](../design/api-stability.md),
      with a CI gate (`internal/apidiff`).

## Beyond v1.0

| Idea | Notes |
| --- | --- |
| Braille sub-cell edge rendering | Done — `render.NewBrailleEdgeRenderer()` (`REQ-RENDER-039`) |
| Viewport animations | Done — `FitViewOptions.Duration` and `.Ease` (`REQ-VIEW-060`…`063`) |
| A layered (Sugiyama-style) layout | optional convenience |
| SVG export of the graph | `REQ-OUT-002` revisited |
| A minmap | `REQ-OUT-011` — the feature set has no minimap |
| A `tview`/`tcell` adapter | `G-4` |
| Terminal-side "flow file" format (JSON/YAML) | Done — `internal/flowfile` |
| Undo/redo as a first-class feature | Deferred to the host — the change stream is the substrate (`REQ-STORE-003`, Q-13) |

## Risks

| Risk | Impact | Mitigation |
| --- | --- | --- |
| Text cannot scale with zoom | Medium | Text threshold; document the difference |
| One cell ≈ one hit target | Medium | Keyboard-first design, generous radii, `DragHandle` |
| Edge rasterisation looks messy at low zoom | Medium | Box-drawing glyph selection; optional Braille mode |
| Scope creep toward a full Svelte Flow clone | High | `01` non-goals; `REQ-OUT-*` list |
| Terminals without true colour | Low | Lip Gloss handles degradation |
| Mouse reporting varies across terminals | Medium | Keyboard model is complete on its own; test in several terminals |
| Performance on very large graphs | Medium | Culling, caching, budgeted drawing mode |
