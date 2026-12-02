# 01 — Vision and scope

**Status:** Agreed v1.0

## 1. Problem statement

Node-based UIs (workflow builders, pipeline editors, state-machine editors, graph
explorers, node-based IDEs) are overwhelmingly built as web applications. The
existing library ecosystem is JavaScript/TypeScript-first (React Flow, Svelte Flow,
Vue Flow, Angular Flow — all from the xyflow project) and pixel/DOM-oriented.

There is no comparable, reusable library for the terminal. Developers who want a
terminal workflow editor end up re-implementing, from scratch:

- a coordinate system with pan/zoom,
- a scene graph with nodes, edges and handles,
- hit-testing and multi-selection,
- edge routing/geometry,
- a background grid, controls and overlays,
- and a pile of gesture handling that is easy to get subtly wrong.

## 2. What `bubbleflow` is

A **Go library** that provides the node-graph engine — model, geometry, interaction
and rendering — for terminal user interfaces, with a first-class **Bubble Tea**
integration.

Think of it as *xyflow for the terminal*: the same mental model, the same concepts
(nodes, handles, edges, viewport, fit-view, selection, subflows), re-expressed in
idiomatic Go and rendered into a character-cell terminal canvas.

### Non-negotiable design principles

1. **Terminal-native, not terminal-emulated.** No ANSI-canvas pixel tricks, no
   Kitty graphics protocol requirement, no sixel. It must work in `xterm-256color`
   over SSH. Rendering quality is achieved with typography and glyph selection, not
   with true vector graphics.
2. **Built on Charm, not around it.** The Charm ecosystem already has a
   cell-canvas (`lipgloss.Canvas`), a layer compositor with hit-testing
   (`lipgloss.Compositor`), a styling system, a golden-file test harness and a
   test-driving harness. We use them rather than writing our own. See
   [`reference/charm-ecosystem.md`](reference/charm-ecosystem.md) for the full
   survey and what we use each library for.
3. **Bubble Tea first-class, but not Bubble Tea only.** The core engine must be
   usable (and unit-testable) without a running terminal or without Bubble Tea.
   The Bubble Tea adapter is one layer on top.
4. **Concept parity with Svelte Flow.** The names, the semantics and the feature
   vocabulary should be recognisable to anyone who knows Svelte Flow, so that
   documentation and mental models transfer. Where Go idiom differs, Go idiom wins
   for *ergonomics* (constructors, options, errors) but not for *semantics*.
5. **Headless-capable.** The engine must be able to compute layout, geometry and
   bounds without drawing, so it can be used for tests, servers, and non-TUI tools.
6. **Predictable performance.** A 1000-node graph must stay interactive in a
   terminal. Virtualisation, culling and dirty-rectangle style rendering are part
   of the design, not afterthoughts.

## 3. Goals

| ID | Goal |
| --- | --- |
| G-1 | Provide a reusable node-graph engine for Go TUIs covering ≥ 90 % of Svelte Flow's feature surface (see `02`). |
| G-2 | Feel native in a terminal: crisp text, no flicker, sub-100 ms input latency at 200 nodes. |
| G-3 | Be embeddable in any Bubble Tea application without fighting the Elm architecture. |
| G-4 | Be usable as a library by other Go TUI stacks (tview, tcell) via a thin adapter. |
| G-5 | Be correct and predictable: documented coordinate semantics, deterministic geometry, no hidden global state. |
| G-6 | Be pleasant to write demo apps against: 30 lines to a first interactive graph. |

## 4. Non-goals

- **Not a layout engine.** Svelte Flow does not ship one (users plug in dagre/ELK).
  We will expose a `Layout` interface and may ship one simple layered layout as a
  convenience, but auto-layout is not the core product.
- **Not a pixel-accurate clone.** A terminal cell is ~1:2.2 (width:height). We keep
  the *semantics* of Svelte Flow and adapt the *geometry* to cells.
- **Not a general vector-graphics terminal renderer.** If someone wants that, they
  want a different library.
- **Not a web-view-in-the-terminal** (no headless Chromium / VNC).
- **Not multi-user collaborative editing** in v1 (the change model leaves room for it).

## 5. The terminal-vs-browser translation

This is the heart of the project. The table below is the canonical translation
table; more detail lives in `02` and `07`.

| Svelte Flow / browser concept | Terminal equivalent | Notes |
| --- | --- | --- |
| Pixel coordinates | **Cell coordinates** (float, 1 unit ≈ 1 character cell width) | Flow-space units are cells, not px. |
| SVG `<path>` for edges | Polyline sampled from the same curve maths, rasterised to box-drawing glyphs | Same curve maths ⇒ same shapes. |
| CSS transform `translate(x,y) scale(z)` | Identical affine transform, applied to cell coords | `screen = flow*zoom + viewport.xy`. |
| CSS sub-pixel anti-aliasing | Unicode glyph selection (`─│┌┐└┘├┤┬┴┼`) + optional Braille sub-cell mode | Braille gives 2×4 resolution. |
| DOM node element | Node = rectangle in the cell grid, rendered with a border + content lines | Content is user-supplied. |
| `<Handle>` DOM element | Handle = a point on the node's border with a type and id | Hit radius measured in cells. |
| DOM events (`pointerdown`, `mousemove`) | Bubble Tea `tea.MouseClickMsg` / `tea.MouseMotionMsg` / `tea.MouseWheelMsg` | Motion events need `MouseCellMotion`. |
| `ResizeObserver` node measurement | Explicit `Width`/`Height` on the node, or `Measured` set by a renderer | Terminal nodes cannot self-measure reliably. |
| CSS `class` on node | `lipgloss.Style` per node / per type | Styling via Lip Gloss. |
| `requestAnimationFrame` transitions | Bubble Tea `tea.Tick` + interpolation, or Lip Gloss/`harmonica` | Viewport animations are optional. |
| `window.getBoundingClientRect` | `Viewport` → flow-space inverse transform | Straightforward. |
| MiniMap as an SVG overlay | *(not implemented — see REQ-OUT-011)* | Zooming out already degrades the canvas into a schematic overview. |
| Background dots/lines as SVG | Background as a cell-grid pattern | Same variants: `dots`, `lines`, `cross`. |
| Panels / Controls as absolutely-positioned HTML | `lipgloss.Layer` + `lipgloss.Compositor` | Fixed positions around the canvas. |
| ARIA roles & screen-reader descriptions | Not applicable; documented keyboard model instead | We provide a full keyboard alternative. |
| The browser's implicit DOM cell buffer | `lipgloss.Canvas` over `ultraviolet` | Wide chars, combining runes, hyperlinks and trimming handled. |

### Consequences of the translation

These are the places where a literal port is impossible and we must choose:

- **Node size must be known.** Browsers measure the DOM; terminals cannot. A node
  therefore declares `Width`/`Height` (in cells) or is rendered by a user-supplied
  renderer that reports its own size.
- **Zoom cannot scale text.** SVG scales glyphs; terminals cannot. Below a threshold
  zoom we render node *frames only* and drop text. This is the single most visible
  difference from Svelte Flow.
- **Sub-cell geometry is lossy.** Two edges may want the same cell. We resolve
  conflicts with a documented priority order (see `07`).
- **Handles need a hit radius.** `connectionRadius` (20 px in Svelte Flow) becomes a
  cell count (default 1 cell).
- **Click targets are tiny.** One cell is one cell. We mitigate with keyboard
  navigation and generous hit radii.

## 6. Glossary

| Term | Meaning |
| --- | --- |
| **Flow space** | The coordinate system of the graph. Origin at top-left of the content. Units are cells. |
| **Screen space** | Integer cell coordinates of the terminal canvas. |
| **Viewport** | The affine transform `{x, y, zoom}` mapping flow space → screen space. |
| **Node** | A rectangular, positionable element with an id, optional handles, and user data. |
| **Handle** | A typed anchor point on a node's border (`source` / `target`). |
| **Edge** | A connection between two handles, rendered as a routed path. |
| **Subflow** | A node that contains other nodes (via `ParentID`). |
| **Selection** | The set of currently selected node and/or edge ids. |
| **Change** | A mutation instruction (add / remove / move / select / resize) applied to the store. |
| **Renderer** | A function that turns a node into cell-grid content. |
| **Canvas** | The cell buffer the graph is rasterised into. |
| **Culling** | Skipping nodes/edges whose screen rect lies outside the canvas. |
| **Layout** | An external algorithm that assigns positions to nodes. |

## 7. Success criteria for v1.0

- A demo app in `examples/` that builds a workflow editor with draggable nodes,
  connectable handles, live edges, selection, deletion and background.
- All requirements in every **Must** requirement in `requirements/` implemented and tested.
- Benchmark: 500 nodes / 500 edges, p95 frame time < 16 ms at 120×40 cells.
- Public API documented with Go doc comments; `go vet` and `staticcheck` clean.
