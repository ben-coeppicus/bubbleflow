# Batch 03 — Viewport & transform

**Status:** Agreed v1.0
**Area:** `VIEW`
**Depends on:** ADR-0005 (continuous zoom + text threshold), batch 01 (geometry), batch 02 (store ownership)

The viewport is the camera. This batch specifies the transform between flow space
and screen space, and every operation that moves the camera.

---

## 1. The transform

### REQ-VIEW-001 — Project: flow space → screen space

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Viewport.Project(p Point) Point` shall return the screen-space position of the flow-space point `p`, using `screen = flow * zoom + viewport.(x,y)`. |
| **Rationale** | This is the browser's CSS transform `translate(x,y) scale(z)`, expressed in cells. It is the single most-used function in the renderer. |
| **Acceptance** | `Viewport{Zoom: 1, X: 10, Y: 20}.Project(Point{3, 4})` returns `Point{13, 24}`. `Viewport{Zoom: 2}.Project(Point{3, 4})` returns `Point{6, 8}`. |
| **Edge cases** | The result is a float; rounding to integer cells happens in the renderer, not here. |

### REQ-VIEW-002 — Unproject: screen space → flow space

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Viewport.Unproject(p Point) Point` shall return the flow-space position of the screen-space point `p`, using `flow = (screen - viewport.(x,y)) / zoom`. |
| **Rationale** | Every hit-test and every pointer-driven operation needs this. |
| **Acceptance** | `Unproject` is the exact inverse of `Project`: for any `p`, `Project(Unproject(p)) == p` within 1e-9. |
| **Edge cases** | With `Zoom == 0` the result is `Point{}`; the function shall not divide by zero. |

### REQ-VIEW-003 — Zoom clamping

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Every operation that sets a viewport shall clamp the resulting zoom into `[MinZoom, MaxZoom]`. |
| **Rationale** | A viewport with `Zoom <= 0` is degenerate; one with a huge zoom produces unusable text. The clamp is the library's guard. |
| **Acceptance** | `SetViewport(Viewport{Zoom: 100})` with `MaxZoom = 2` stores `Zoom: 2`. `SetViewport(Viewport{Zoom: 0.01})` with `MinZoom = 0.5` stores `Zoom: 0.5`. |
| **Edge cases** | If `MinZoom > MaxZoom`, the library shall treat `MinZoom` as authoritative and clamp to it. |

### REQ-VIEW-004 — Setting the viewport

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Store.SetViewport(v Viewport)` shall set the viewport, applying the zoom clamp, and shall emit a change set and an `OnMove` callback when the viewport actually changed. |
| **Rationale** | Svelte Flow's `viewport` prop and `useSvelteFlow().setViewport`. |
| **Acceptance** | Setting the viewport to its current value is a no-op: no change set, no callback. |
| **Edge cases** | The viewport's `X`/`Y` are not clamped by default; see REQ-VIEW-031 for `TranslateExtent`. |

### REQ-VIEW-005 — Reading the viewport

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Store.Viewport() Viewport` shall return the current viewport. |
| **Rationale** | The host needs it to render a status bar, to persist it, or to restore it. |
| **Acceptance** | The returned value is a copy; mutating it does not affect the store. |

### REQ-VIEW-006 — Initial viewport

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The store shall accept an initial viewport via `Options.InitialViewport`, defaulting to `Viewport{Zoom: 1, X: 0, Y: 0}`. |
| **Rationale** | Svelte Flow's `initialViewport` prop. |
| **Acceptance** | A new store's viewport is `{1, 0, 0}` unless configured otherwise. |
| **Edge cases** | The initial viewport's zoom is clamped to `[MinZoom, MaxZoom]`. |

---

## 2. Zooming

### REQ-VIEW-010 — Zoom anchoring is context-dependent

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A zoom operation shall keep a chosen screen point fixed. Wheel zoom shall anchor at the pointer position; keyboard- and button-initiated zoom shall anchor at the viewport centre. |
| **Rationale** | Anchoring at the pointer is what makes wheel zoom feel right — the content under the cursor stays under the cursor. Anchoring at the centre is right for keyboard users, who have no pointer. |
| **Acceptance** | After a wheel zoom at screen point `P`, `Unproject(P)` is unchanged (within 1e-9). After a `ZoomIn` key press, the flow point at the viewport centre is unchanged. |
| **Edge cases** | If no pointer position is known, wheel zoom falls back to the viewport centre. |

**Implementation note.** The anchoring is: given the anchor screen point `P` and the
old zoom `z₀` and new zoom `z₁`:

```
flowP = (P - v.xy) / z₀
v.xy  = P - flowP * z₁
```

### REQ-VIEW-011 — Zooming in and out

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Store.ZoomIn(opts)` and `Store.ZoomOut(opts)` shall multiply the zoom by `ZoomStep` (or its reciprocal) and re-anchor as per REQ-VIEW-010. |
| **Rationale** | Svelte Flow's `zoomIn`/`zoomOut`. A multiplicative step is perceptually uniform at every zoom level. |
| **Acceptance** | With `ZoomStep = 1.2` and `Zoom = 1`, `ZoomIn` yields `Zoom ≈ 1.2`; `ZoomOut` yields `Zoom ≈ 0.8333`. |
| **Edge cases** | The result is clamped to `[MinZoom, MaxZoom]`. At the limit the operation is a no-op and emits no change set. |

### REQ-VIEW-012 — Zooming to a level

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Store.ZoomTo(z float64, opts)` shall set the zoom to `z`, clamped, and re-anchor as per REQ-VIEW-010. |
| **Rationale** | Svelte Flow's `zoomTo`. |
| **Acceptance** | `ZoomTo(2)` from `Zoom = 1` yields `Zoom: 2`, with the anchor point unchanged. |
| **Edge cases** | `ZoomTo` with a value outside the limits clamps rather than erroring. |

### REQ-VIEW-013 — The zoom step is multiplicative

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The zoom step shall be expressed as a multiplier greater than 1, not as an additive increment. |
| **Rationale** | An additive step of 0.1 is imperceptible at zoom 5 and enormous at zoom 0.2. A multiplier is uniform. |
| **Acceptance** | `Options.ZoomStep` is a `float64` > 1. A value ≤ 1 is rejected at store construction with an error. |
| **Edge cases** | The wheel uses a smaller multiplier than the discrete buttons; see the confirmed defaults. |

### REQ-VIEW-014 — Zoom limits

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Options.MinZoom` and `Options.MaxZoom` shall bound the zoom, defaulting to `0.2` and `5.0`. |
| **Rationale** | Svelte Flow defaults to `0.5`/`2`. A terminal has far less room than a browser, so a wider range is more useful — but the default max must not be so high that text is meaningless. |
| **Acceptance** | Zoom shall never exceed the configured limits through any operation, including `FitView`. |
| **Edge cases** | The defaults are a *proposal* — see the defaults table at the end of this batch. |

### REQ-VIEW-015 — Getting the zoom

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Store.GetZoom() float64` shall return the current zoom. |
| **Rationale** | Convenience; the host displays it in a status bar. |
| **Acceptance** | Matches `Viewport().Zoom`. |

### REQ-VIEW-016 — Text visibility threshold

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall expose `Options.TextZoomThreshold` (default `0.6`); the renderer shall suppress node text and edge labels when the effective zoom is below it. |
| **Rationale** | ADR-0005: the terminal cannot scale glyphs, so zoomed-out views degrade to frames only. |
| **Acceptance** | At `Zoom = 0.5` a node renders its frame and handles but not its title. At `Zoom = 0.6` and above the title is rendered. |
| **Edge cases** | Setting the threshold to `0` disables the behaviour entirely. The threshold never affects the *geometry* of anything. |
| **Notes** | The exact rendering behaviour is specified in batch 04 (REQ-RENDER-060…064). |

---

## 3. Fitting

### REQ-VIEW-020 — FitView

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Store.FitView(opts FitViewOptions)` shall compute a viewport that frames the graph's content within the canvas, and set it. |
| **Rationale** | Svelte Flow's `fitView` prop and `useSvelteFlow().fitView`. It is the most-used viewport operation in practice. |
| **Acceptance** | After `FitView`, every visible node's screen rect lies within the canvas rect (allowing for padding). |
| **Edge cases** | On an empty graph, `FitView` is a no-op that leaves the viewport unchanged. |

### REQ-VIEW-021 — Fit bounds content

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The bounds used by `FitView` shall be the union of the screen-projected boxes of all visible nodes **and** the projected endpoints of all visible edges. |
| **Rationale** | Framing node boxes alone can clip the last few cells of an edge that runs off the graph. Including edge *endpoints* (not full curves) captures that without letting one wide bezier zoom everything out. |
| **Acceptance** | An edge whose endpoint lies outside all node boxes still contributes to the bounds. An edge whose *curve* bulges outside the bounds does not. |
| **Edge cases** | Edges to hidden nodes, and edges whose endpoints are hidden, are excluded. Dangling edges are excluded. |

### REQ-VIEW-022 — Fit padding

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `FitViewOptions.Padding` shall be either an absolute number of cells or a fraction of the content bounds' size. |
| **Rationale** | A percentage of the *content* (rather than of the canvas) keeps the margin visually proportional to the graph, which is what a reader expects. Svelte Flow's percentage is relative to the canvas. |
| **Acceptance** | `Padding{Cells: 2}` adds 2 cells on every side. `Padding{Fraction: 0.1}` adds 10 % of the content's width and height on every side. |
| **Edge cases** | A negative padding is treated as zero. A fraction above 1 is allowed but nonsensical; it is clamped to 1. |
| **Notes** | The exact type is proposed in §6 below. |

### REQ-VIEW-023 — Fitting a subset

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `FitViewOptions.Nodes []string` shall restrict the fit to the given node ids and the edges between them. |
| **Rationale** | "Zoom to this part of the graph" is a common operation, and Svelte Flow supports it via `fitViewOptions.nodes`. |
| **Acceptance** | `FitView(FitViewOptions{Nodes: []string{"a"}})` frames only node `a` and its edges. |
| **Edge cases** | Unknown ids are ignored. A `nil` `Nodes` slice means "fit everything". An empty but non-nil `Nodes` slice means "fit nothing", which leaves the viewport unchanged. |

### REQ-VIEW-024 — Hidden nodes

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `FitViewOptions.IncludeHiddenNodes bool` shall, when true, include hidden nodes in the computed bounds. |
| **Rationale** | Svelte Flow's `fitViewOptions.includeHiddenNodes`. |
| **Acceptance** | By default hidden nodes are excluded. |
| **Edge cases** | A hidden node's edges are excluded even when the node is included, unless the other endpoint is visible. |

### REQ-VIEW-025 — Fit centring

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | When the content is smaller than the canvas at the maximum allowed zoom, `FitView` shall centre the content in the canvas. |
| **Rationale** | Centring looks intentional; anchoring to a corner looks like an accident. |
| **Acceptance** | With one small node in a 120×40 canvas, `FitView` puts the node in the middle. |
| **Edge cases** | The content is never scaled *up* beyond `MaxZoom` to fill the canvas. |

### REQ-VIEW-026 — FitBounds

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Store.FitBounds(r Rect, opts FitBoundsOptions)` shall set the viewport to frame an arbitrary flow-space rectangle. |
| **Rationale** | Svelte Flow's `fitBounds`. Useful for focusing on a region the library does not know about. |
| **Acceptance** | The rectangle's screen projection lies within the canvas (allowing for padding). |
| **Edge cases** | A zero-area rectangle is centred at its origin. |

### REQ-VIEW-027 — SetCenter

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Store.SetCenter(x, y float64, opts SetCenterOptions)` shall centre the viewport on the flow-space point `(x, y)`, optionally setting a zoom. |
| **Rationale** | Svelte Flow's `setCenter`. |
| **Acceptance** | After `SetCenter(100, 50)`, the flow point `(100, 50)` projects to the canvas centre. `SetCenterOptions.Zoom`, when set, is applied and clamped. |
| **Edge cases** | Without an explicit zoom, the current zoom is kept. |

---

## 4. Panning

### REQ-VIEW-030 — PanBy

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `Store.PanBy(dx, dy float64)` shall translate the viewport by the given flow-space delta, clamped by `TranslateExtent` if configured. |
| **Rationale** | Svelte Flow's `panBy`. |
| **Acceptance** | `PanBy(10, 0)` moves the viewport's `X` by `10` (in flow units, before zoom). |
| **Edge cases** | A delta of zero is a no-op. |

### REQ-VIEW-031 — Translate extent

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | `Options.TranslateExtent *Extent` shall bound the region of flow space the viewport may show. When set, panning is clamped so the viewport's visible rect always intersects the extent. |
| **Rationale** | Svelte Flow's `translateExtent`, which bounds panning. |
| **Acceptance** | With an extent of `[[0,0],[100,100]]`, panning far to the right is clamped so the viewport's left edge stops at `x = 100`. |
| **Edge cases** | When the extent is smaller than the canvas, the extent wins and the content may not fill the viewport. |

### REQ-VIEW-032 — Panning does not change zoom

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A pan shall never alter the zoom level. |
| **Rationale** | Mixing pan and zoom makes the transform unpredictable. |
| **Acceptance** | `PanBy` leaves `Zoom` unchanged. |

---

## 5. Zoom and pan from input

### REQ-VIEW-040 — Wheel zoom

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | When `Options.ZoomOnScroll` is true, a wheel event over the canvas shall zoom the viewport by the wheel multiplier, anchored at the pointer. |
| **Rationale** | Svelte Flow's `zoomOnScroll` (default true). |
| **Acceptance** | One wheel notch up multiplies the zoom by the wheel step and keeps the flow point under the cursor fixed. |
| **Edge cases** | Wheel events over chrome (controls, panels) are handled by the chrome, not the graph. |

### REQ-VIEW-041 — Wheel pan

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | When `Options.PanOnScroll` is true and `ZoomOnScroll` is false, a wheel event shall pan the viewport instead. |
| **Rationale** | Svelte Flow's `panOnScroll`. Trackpad users often prefer pan-to-scroll. |
| **Acceptance** | The pan delta is scaled by the zoom so the content tracks the pointer at the same speed regardless of zoom. |
| **Edge cases** | If both `ZoomOnScroll` and `PanOnScroll` are true, zoom wins and a warning is logged once. |

### REQ-VIEW-042 — Pan-on-scroll direction

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | `Options.PanOnScrollMode` shall restrict wheel panning to `PanScrollFree`, `PanScrollVertical` or `PanScrollHorizontal`. |
| **Rationale** | Svelte Flow's `panOnScrollMode`. |
| **Acceptance** | In `PanScrollVertical`, horizontal wheel deltas are ignored. |
| **Edge cases** | `PanScrollFree` is the default. |

### REQ-VIEW-043 — Zoom activation key

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | While `Options.ZoomActivationKey` is held, a wheel event shall zoom even if `ZoomOnScroll` is false. Setting the key list to empty disables the behaviour. |
| **Rationale** | Svelte Flow's `zoomActivationKey`. Gives users a way to zoom when scroll-pan is preferred. |
| **Acceptance** | Holding Ctrl and scrolling with `ZoomOnScroll: false, PanOnScroll: true` zooms instead of panning. |

### REQ-VIEW-044 — Double-click zoom

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | When `Options.ZoomOnDoubleClick` is true, a double click on empty canvas shall zoom in by one step, anchored at the click position. |
| **Rationale** | Svelte Flow's `zoomOnDoubleClick` (default true). |
| **Acceptance** | A double click on a *node* does not zoom; it selects the node. |
| **Edge cases** | A double click is detected from the adapter's click-count, not from timing heuristics in the engine. |

---

## 6. Snapping

### REQ-VIEW-050 — Snap grid

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | `Options.SnapGrid *Point` shall define a grid in flow-space cells to which node positions snap when dragged. |
| **Rationale** | Svelte Flow's `snapGrid`. Snapping makes hand-placed graphs tidy, which matters more in a terminal where precise dragging is impossible. |
| **Acceptance** | With `SnapGrid = {X: 4, Y: 2}`, a node dropped at `x = 7` lands at `x = 8`, `y = 5` lands at `y = 6`. |
| **Edge cases** | A snap grid with a zero component disables snapping on that axis. |

### REQ-VIEW-051 — Snapping applies to dragging

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | Snapping shall be applied to a node's position at the end of each drag step, after extent clamping. |
| **Rationale** | Snapping during the drag makes the node visibly jump; snapping at each step is smoother but sticky. |
| **Acceptance** | The node's committed position is always on the grid. |
| **Edge cases** | Snapping never moves a node *out* of its extent; the extent clamp is applied after the snap. |

### REQ-VIEW-052 — Alt suppresses snapping

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | Holding `Alt` shall suspend snapping and auto-pan for the duration of a gesture. |
| **Rationale** | The escape hatch for precise placement. |
| **Acceptance** | With `Alt` held, a node follows the pointer exactly. |

---

## 7. Animation

### REQ-VIEW-060 — Viewport animation is optional

| | |
| --- | --- |
| **Level** | Could |
| **Statement** | The library shall support animating the viewport towards a target over a duration, with an easing function. |
| **Rationale** | Svelte Flow's `duration`/`ease` options. A smooth `fitView` is a real quality difference. |
| **Acceptance** | `FitView(FitViewOptions{Duration: 200})` animates over 200 ms, emitting an `OnMove` per frame. |
| **Edge cases** | Animation requires a redraw tick; the `tea` adapter provides it. The `engine` package exposes the target viewport and the animation parameters, and the adapter drives the ticks. |

### REQ-VIEW-061 — Easing

| | |
| --- | --- |
| **Level** | Could |
| **Statement** | The animation shall accept an easing function `func(t float64) float64` mapping `[0,1] → [0,1]`, defaulting to a smooth ease-in-out. |
| **Rationale** | Svelte Flow's `ease` option. |
| **Acceptance** | The default easing is `t => t*t*(3-2*t)` (smoothstep). |

### REQ-VIEW-062 — User input cancels an animation

| | |
| --- | --- |
| **Level** | Could |
| **Statement** | A pointer or key event that moves the viewport shall cancel any in-progress viewport animation immediately. |
| **Rationale** | An animation that fights the user is worse than no animation. |
| **Acceptance** | Pressing a pan key during an animated `fitView` stops the animation at the current viewport. |

### REQ-VIEW-063 — Animation is out of the engine

| | |
| --- | --- |
| **Level** | Could |
| **Statement** | The `engine` package shall not implement a timing loop; it shall expose the target and the parameters, and the `tea` adapter shall drive the interpolation using Harmonica or a tick. |
| **Rationale** | Keeps the engine free of timers, which would make it untestable and non-deterministic. |
| **Acceptance** | The `engine` import graph contains no `time.Ticker` usage in the viewport path. |

---

## 8. Proposed types

```go
// Padding is the margin used when fitting content into the viewport.
type Padding struct {
    // Fraction is a fraction of the content bounds' size, e.g. 0.1 for 10%.
    // Ignored when Absolute is set.
    Fraction float64
    // Absolute is a number of cells.
    Absolute float64
}

type FitViewOptions struct {
    Padding            Padding
    Nodes              []string
    IncludeHiddenNodes bool
    MinZoom, MaxZoom   float64 // override the store's limits for this call
    Duration           int     // ms; 0 == instant
    Ease               func(float64) float64
}

type FitBoundsOptions struct {
    Padding  Padding
    Duration int
    Ease     func(float64) float64
}

type SetCenterOptions struct {
    Zoom     float64 // 0 == keep current
    Duration int
    Ease     func(float64) float64
}
```

---

## 9. Traceability

| Requirement | Svelte Flow equivalent |
| --- | --- |
| REQ-VIEW-001/002 | `Viewport` + the SVG transform |
| REQ-VIEW-003 | `minZoom`, `maxZoom` |
| REQ-VIEW-004 | `viewport` prop, `setViewport` |
| REQ-VIEW-005 | `getViewport` |
| REQ-VIEW-006 | `initialViewport` |
| REQ-VIEW-010 | d3-zoom's `scaleExtent`/`translateExtent` anchoring |
| REQ-VIEW-011 | `zoomIn`, `zoomOut` |
| REQ-VIEW-012 | `zoomTo` |
| REQ-VIEW-013 | (new — uniform stepping) |
| REQ-VIEW-014 | `minZoom`, `maxZoom` (different defaults) |
| REQ-VIEW-015 | `getZoom` |
| REQ-VIEW-016 | (new — ADR-0005) |
| REQ-VIEW-020 | `fitView`, `fitView` prop |
| REQ-VIEW-021 | (new — includes edge endpoints) |
| REQ-VIEW-022 | `fitViewOptions.padding` (different basis) |
| REQ-VIEW-023 | `fitViewOptions.nodes` |
| REQ-VIEW-024 | `fitViewOptions.includeHiddenNodes` |
| REQ-VIEW-025 | (new — centring) |
| REQ-VIEW-026 | `fitBounds` |
| REQ-VIEW-027 | `setCenter` |
| REQ-VIEW-030 | `panBy` |
| REQ-VIEW-031 | `translateExtent` |
| REQ-VIEW-032 | (implicit) |
| REQ-VIEW-040 | `zoomOnScroll` |
| REQ-VIEW-041 | `panOnScroll` |
| REQ-VIEW-042 | `panOnScrollMode` |
| REQ-VIEW-043 | `zoomActivationKey` |
| REQ-VIEW-044 | `zoomOnDoubleClick` |
| REQ-VIEW-050 | `snapGrid` |
| REQ-VIEW-051 | (implicit in Svelte Flow) |
| REQ-VIEW-052 | (new) |
| REQ-VIEW-060/061 | `duration`, `ease` |
| REQ-VIEW-062 | (new) |
| REQ-VIEW-063 | (new — architecture) |

---

## 10. Confirmed defaults

Confirmed 2026-11-30.

| Item | Value | Note |
| --- | --- | --- |
| `MinZoom` | `0.2` | A terminal can usefully go smaller than Svelte Flow's 0.5. |
| `MaxZoom` | `5.0` | Higher than Svelte Flow's 2; useful for reading small node text. |
| `ZoomStep` (buttons/keys) | `1.2` | Multiplicative. |
| `WheelZoomStep` | `1.1` | One wheel notch is a gentler jump than a button press. |
| `TextZoomThreshold` | `0.6` | Below this, node text and edge labels are hidden. |
| Default `Padding` | `{Fraction: 0.05}` | 5 % of the content bounds, echoing Svelte Flow's `'5%'`. |
| `TranslateExtent` behaviour | viewport rect must *intersect* the extent | Not "be contained within". |
| `FitView` subset semantics | `nil` = all nodes; empty non-nil slice = **nothing** | The literal Go reading of nil vs empty. |
| Zoom anchoring | pointer for wheel, viewport centre for keys/buttons | Context-dependent. |
| Fit bounds content | node boxes + edge endpoints | Not full edge curves. |
| FitView centring | content is centred when smaller than the canvas | |

## 11. Open questions still blocking this batch

None. Every question that touched this batch has been answered (Q-07, Q-13,
Q-51).

## 12. Revision log

| Version | Date | Change |
| --- | --- | --- |
| v0.1 | 2026-11-30 | Initial batch. Answers incorporated: context-dependent zoom anchoring; fit bounds include edge endpoints; padding is cells or percent-of-content; multiplicative zoom step; fit centres small content. |
| v0.2 | 2026-11-30 | Defaults confirmed. `FitView` subset semantics clarified. |
| v1.0 | 2026-12-01 | The viewport fires its move events, and the auto-pan is driven by the adapter's tick. |
| v1.1 | 2026-12-02 | The viewport animation is implemented: timed and eased, with the adapter driving the clock (REQ-VIEW-060…063). See ADR-0018. |
