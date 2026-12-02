# 09 — Open questions

**Status:** Agreed v1.0

Decisions taken so far are listed in [§0](#0-decisions-taken) and, where
architecturally significant, recorded as ADRs in [`../decisions/`](../decisions/).

The questions below are still open. Each lists the options, a recommendation, and
what it affects. They are ordered by how much they block progress.

---

## 0. Decisions taken

| # | Question | Decision | Recorded in |
| --- | --- | --- | --- |
| Q-01 | Module path | `github.com/ben-coeppicus/bubbleflow` | `go.mod` |
| Q-02 | Package decomposition | `model` / `engine` / `render` / `tea` | ADR-0001, ADR-0019 |
| Q-03 | Lip Gloss in the model | Yes — `model` imports `lipgloss/v2` | ADR-0003 |
| Q-04 | State ownership | Uncontrolled store + fine-grained change stream | ADR-0002 |
| Q-05 | Node sizing | Declared `Width`/`Height`, opt-in renderer auto-measure | ADR-0004 |
| Q-06 | Zoom semantics | Continuous zoom, text drawn above a zoom threshold | ADR-0005 |
| Q-21 | Primary use case | Interactive workflow / pipeline editor | ADR-0006 |
| Q-22 | Rendering substrate | `lipgloss.Canvas` + `ultraviolet` + `x/ansi`; `Compositor` for chrome | ADR-0007 |
| Q-23 | Testing stack | `x/exp/golden` + `x/exp/teatest/v2` + `x/vt` | ADR-0008 |
| Q-24 | Charm stack boundaries | Wide adoption, bounded by package | ADR-0009 |
| Q-25 | Minimap | **Removed** from the feature set | ADR-0010 / REQ-OUT-011 |
| Q-26 | Standard panels | Ship help bar, inspector and palette; all replaceable | ADR-0010 |
| Q-27 | Performance target | 500 nodes / 500 edges, p95 < 16 ms at 120×40 | ADR-0010 |
| Q-28 | Minimum terminal | 40×10 cells | ADR-0010 |
| Q-29 | Text export | In scope — `engine.WriteText` | ADR-0010 |
| Q-30 | SVG export | Out of scope | REQ-OUT-002 |
| Q-31 | Zoom anchoring | Context-dependent (pointer for wheel, centre for keys) | REQ-VIEW-010 |
| Q-32 | FitView bounds | Node boxes + edge endpoints | REQ-VIEW-021 |
| Q-33 | Fit padding | Cells or percent-of-content | REQ-VIEW-022 |
| Q-34 | Zoom step | Multiplicative | REQ-VIEW-013 |
| Q-35 | FitView centring | Centre the content | REQ-VIEW-025 |
| Q-36 | Edge rasterisation | Box-drawing default, Braille optional | REQ-RENDER-039 |
| Q-37 | Edge conflicts | Z-index, then insertion order | REQ-RENDER-034 |
| Q-38 | Handle visibility | Only when relevant | REQ-RENDER-051 |
| Q-39 | Mouse buttons | Left acts; middle/right pan | REQ-INPUT-042 |
| Q-40 | Rubber band | Pan by default; box-select on modifier | REQ-INPUT-040 |
| Q-41 | Delete key | Both Delete and Backspace | REQ-KEYS-007 |
| Q-42 | Arrow movement | Whole selection; focused node if none | REQ-KEYS-006 |
| Q-43 | Callback payloads | Immutable snapshots | REQ-EVENT-002 |
| Q-44 | Before-delete | May veto *and* filter | REQ-EVENT-090 |
| Q-45 | Pointer enter/leave | Only on change | REQ-EVENT-023 |
| Q-46 | Before-connect | May modify *and* veto | REQ-EVENT-041 |
| Q-47 | Controls accessibility | Keyboard-reachable | REQ-CHROME-012 |
| Q-48 | Subflow coordinates | Relative to the parent's origin | REQ-SUB-001 |
| Q-49 | Group deletion | Deletes the children too | REQ-SUB-033 |
| Q-50 | Context menus | `OnSecondaryClick` | REQ-EVENT-071 |
| Q-51 | FitView with an empty node list | `nil` = all, empty = nothing | REQ-VIEW-023 |
| Q-52 | Group drag and selection | Moves the subtree; selection unchanged | REQ-SUB-031 |
| Q-53 | Self-connections | Permitted; the host's validator decides | REQ-INPUT-066 |
| Q-54 | Render result | `*render.Frame` wrapping the canvas | REQ-RENDER-006 |
| Q-55 | Standard panels package | A separate `panels` package | REQ-CHROME-023a |
| Q-56 | Panel override | Same position replaces | REQ-CHROME-023 |
| Q-57 | Background default | Off | REQ-CHROME-004 |
| Q-58 | Edge routing | Simple orthogonal, like Svelte Flow | `model/path.go` |
| — | Default edge type | Orthogonal, not bezier: a grid cannot draw a curve | REQ-RENDER-031a |
| Q-59 | `Options` shape | Nested sub-structs | ADR-0011 |
| Q-60 | Renderer input | Immutable `engine.Snapshot` | ADR-0011 |
| Q-61 | CLI | `demo`, `render`, `serve` | ADR-0011 |
| Q-62 | Multiple graphs | One `*Store` per flow | ADR-0011 |
| Q-63 | Terminal modes | The adapter requests them | ADR-0011 |
| Q-64 | Help bar placement | A panel inside the canvas | REQ-CHROME-042 |
| — | Glyph sets | ASCII / Unicode (default) / Nerd Font (opt-in) | REQ-RENDER-044 |
| — | Defaults sweep | Every batch's proposed defaults confirmed | batches 01–09 |
| Q-15 | Naming | Hybrid: Svelte Flow vocabulary, Go ergonomics | ADR-0012 / `design/naming.md` |
| Q-65 | Chrome focus | The chrome has its own focus, reached with `ctrl+g` | ADR-0015 / REQ-CHROME-012 |
| Q-66 | Chrome hit-testing | The chrome is composited; the frame answers `ChromeHit` | ADR-0015 / REQ-CHROME-040 |
| Q-67 | Group clipping | A child is clipped by erasing what falls outside its group | ADR-0016 / REQ-SUB-011 |
| Q-68 | Cyclic parents | Rejected at the mutation, with an error | ADR-0016 / REQ-SUB-003 |
| Q-69 | Unregistered types | Reported through an opt-in hook, not the log | REQ-RENDER-023 |
| Q-70 | Reconnect anchors | Two cells out from the handle, live only when the edge is hovered | REQ-INPUT-080 |

---

## 1. Still open

**None.** Every question raised during the research, requirements and design
phases has been answered. The remaining decisions are recorded in §0 and §1a.

The questions that came up while the requirements were being implemented —
the chrome's focus, the chrome's hit-testing, the group's clipping, the
cyclic parent, the unregistered types and the reconnect anchors — were
answered at the same time, and are recorded in §0 with the ADR that holds the
reasoning.

If a new question arises during implementation, it is added here with its
options, a recommendation, and the requirements it blocks.

---

## 1a. Resolved during requirement expansion

These were open questions in the previous revision; they are now settled and have
been folded into the batches.

| Question | Resolution | Folded into |
| --- | --- | --- |
| Q-07 | Braille optional, box-drawing default | REQ-RENDER-039 |
| Q-08 | Background pattern in screen space | REQ-CHROME-002 |
| Q-09 | Child positions relative to the parent's origin | REQ-SUB-001 |
| Q-11 | No context menus; `OnSecondaryClick` instead | REQ-EVENT-071 |
| Q-13 | Undo/redo still deferred; the change stream is the prerequisite | REQ-STORE-003 |
| Q-14 | Node-level `DragHandle` tokens; per-cell traits deferred | REQ-MODEL-021 |
| Q-22 | A `HandleMode` field on the node | REQ-MODEL-019 |
| Q-26 | `Label`/`Lines` plus a renderer registry | REQ-MODEL-017 |
| Q-15 | Hybrid naming; full identifier list published | ADR-0012, `design/naming.md` |
| Q-13 | Undo/redo left to the host; the change stream is the substrate | REQ-STORE-003 |
| Q-14 | Node-level `DragHandle` content tokens | REQ-MODEL-021, REQ-INPUT-025 |
| Q-22 | A `HandleMode` field on the node | REQ-MODEL-019 |
| Q-24 | Panels render a Bubbles component's `View()` as a layer | REQ-CHROME-022 |
| Q-26 | `Label` + `Lines` + a renderer registry | REQ-MODEL-017 |
| — | Change batching | Explicit `Store.Batch(func())` | REQ-STORE-004b |
| — | Listener removal | `OnChange`/`OnError` return an unsubscribe | REQ-STORE-004a |
| Q-31 | Zoom anchoring is context-dependent | REQ-VIEW-010 |
| Q-32 | Fit bounds = node boxes + edge endpoints | REQ-VIEW-021 |
| Q-33 | Padding in cells or percent-of-content | REQ-VIEW-022 |
| Q-34 | Multiplicative zoom step | REQ-VIEW-013 |
| Q-35 | FitView centres small content | REQ-VIEW-025 |
| Q-36 | Box-drawing default, Braille optional | REQ-RENDER-039 |
| Q-37 | Edge conflicts: z-index, then insertion order | REQ-RENDER-034 |
| Q-38 | Handles visible only when relevant | REQ-RENDER-051 |
| Q-39 | Left acts; middle/right pan | REQ-INPUT-042 |
| Q-40 | Pane drag pans; box-select on modifier | REQ-INPUT-040 |
| Q-41 | Both Delete and Backspace delete | REQ-KEYS-007 |
| Q-42 | Arrows move the selection, or the focused node | REQ-KEYS-006 |
| Q-43 | Handlers receive immutable snapshots | REQ-EVENT-002 |
| Q-44 | `OnBeforeDelete` may veto *and* filter | REQ-EVENT-090 |
| Q-45 | Pointer enter/leave fire only on change | REQ-EVENT-023 |
| Q-46 | `OnBeforeConnect` may modify *and* veto | REQ-EVENT-041 |
| Q-47 | Controls are keyboard-reachable | REQ-CHROME-012 |
| Q-48 | Child positions relative to the parent's origin | REQ-SUB-001 |
| Q-49 | Deleting a group deletes its children | REQ-SUB-033 |
| Q-50 | No context menus; `OnSecondaryClick` | REQ-EVENT-071 |
| Q-51 | `nil` = all nodes, empty slice = nothing | REQ-VIEW-023 |
| Q-52 | Dragging a group does not change the selection | REQ-SUB-031 |
| Q-53 | Self-connections permitted; the host decides | REQ-INPUT-066 |
| Q-54 | `Render` returns a `*render.Frame` wrapper | REQ-RENDER-006 |
| Q-55 | Standard panels live in a `panels` package | REQ-CHROME-023a |
| Q-56 | A host panel at the same position replaces the standard one | REQ-CHROME-023 |
| Q-57 | Background off by default | REQ-CHROME-004 |
| Q-58 | Simple orthogonal routing, like Svelte Flow | `model/path.go` |
| Q-59 | `Options` split into nested sub-structs | ADR-0011 |
| Q-60 | Renderers take an immutable `engine.Snapshot` | ADR-0011 |
| Q-61 | Ship a CLI: `demo`, `render`, `serve` | ADR-0011 |
| Q-62 | One `*Store` per flow | ADR-0011 |
| Q-63 | The adapter requests alt-screen and mouse modes | ADR-0011 |
| Q-64 | The help bar is a panel inside the canvas | REQ-CHROME-042 |
| — | Three glyph sets; Unicode default, Nerd Font opt-in | REQ-RENDER-044 |
| — | Default node size: content + 4 wide, + 2 tall, min 20×3 | REQ-MODEL-013 |
| — | Truncation tail is `…` | REQ-MODEL-020 |
| — | Zoom limits 0.2–5.0; steps ×1.2 / ×1.1; text threshold 0.6 | REQ-VIEW-014 |
| — | Fit padding 5 % of content | REQ-VIEW-022 |
| — | Culling on by default; handles hidden by default | REQ-RENDER-080, REQ-RENDER-051 |
| — | Hit radius and drag thresholds: 1 cell | REQ-INPUT-014, REQ-INPUT-023 |
| — | Nudge 1 / 5 cells; auto-pan 2 cells at 20 cells/s | REQ-KEYS-006, REQ-INPUT-140 |
| — | Coverage floor 80 %; frame budget 16 ms @ 500 nodes | REQ-QUAL-010, REQ-QUAL-025 |

---

## 2. Decision log

| Date | Question | Decision | ADR |
| --- | --- | --- | --- |
| 2026-11-30 | Q-01 | Module path `github.com/ben-coeppicus/bubbleflow` | — |
| 2026-11-30 | Q-02 | `core` / `render` / `tea` | ADR-0001 |
| 2026-12-02 | Q-02 | `core` split into `model` and `engine` | ADR-0019 |
| 2026-11-30 | Q-03 | `core` imports `lipgloss/v2` | ADR-0003 |
| 2026-12-02 | Q-03 | `model` imports `lipgloss/v2` | ADR-0019 |
| 2026-11-30 | Q-04 | Uncontrolled store + change stream | ADR-0002 |
| 2026-11-30 | Q-05 | Declared sizing + opt-in auto-measure | ADR-0004 |
| 2026-11-30 | Q-06 | Continuous zoom + text threshold | ADR-0005 |
| 2026-11-30 | Q-21 | Primary use case: interactive editor | ADR-0006 |
| 2026-11-30 | Q-22 | Rendering substrate: Lip Gloss Canvas + Ultraviolet + x/ansi | ADR-0007 |
| 2026-11-30 | Q-23 | Testing stack: golden + teatest + vt | ADR-0008 |
| 2026-11-30 | Q-24 | Charm stack boundaries by package | ADR-0009 |
| 2026-11-30 | Q-25…Q-30 | Scope decisions (ADR-0010) | ADR-0010 |
| 2026-11-30 | Q-31…Q-42 | Viewport, rendering and interaction semantics | batches 03–05 |
| 2026-11-30 | Q-43…Q-46 | Event payload and veto semantics | batch 06 |
| 2026-11-30 | Q-47…Q-50 | Chrome, subflow and context-menu semantics | batches 07–08 |
| 2026-11-30 | Q-51…Q-64 | Remaining open questions resolved during the defaults walkthrough | batches 01–09, ADR-0011 |
| 2026-11-30 | Q-15 | Naming conventions and the full API surface | ADR-0012, `design/naming.md` |
| 2026-11-30 | Q-13, Q-14, Q-22, Q-24, Q-26 | Final open questions answered | batches 01, 02, 07 |
