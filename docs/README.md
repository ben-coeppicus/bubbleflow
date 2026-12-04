# bubbleflow — documentation

`bubbleflow` is a Go library for building **node-based editors, workflow editors and
diagrams inside the terminal**, modelled on [Svelte Flow](https://svelteflow.dev)
(the Svelte port of React Flow / xyflow), and built on the
[Charm](https://charm.sh) ecosystem (Bubble Tea, Lip Gloss, Ultraviolet, Bubbles,
and friends).

This directory is the source of truth for what we are building. It is written
iteratively: research → requirements → spec → implementation → feedback → next spec.

---

## Structure

```
docs/
├── README.md              ← you are here
├── vision.md              ← why we exist, goals, non-goals, the browser→terminal map
├── porting-from-svelteflow.md   ← coming from Svelte Flow? the map between the two
├── recordings.md          ← every feature area, with its recording and transcript
├── assets/                ← the recordings, as GIFs
├── reference/             ← what we build on
│   └── charm-ecosystem.md    every Charm library, its capabilities, and our use
├── design/                ← how it works
│   ├── architecture.md       packages, the data model, the state model, pipelines
│   ├── naming.md             the naming conventions and the full API surface
│   ├── rendering.md          the cell canvas and how pixels become glyphs
│   ├── recording.md          VHS tapes, docs GIFs, visual regression
│   ├── development.md        the hot reload: air, the terminal, the editor
│   ├── interaction.md        mouse and keyboard semantics
│   ├── api.md                the public Go API surface
│   └── api-stability.md      what may change, and what may not
├── requirements/          ← what it shall do, batch by batch
│   ├── README.md             conventions, ID scheme, traceability
│   ├── 01-model.md           data model                (full depth)
│   ├── 02-store.md           store & state             (full depth)
│   ├── 03-viewport.md        viewport & transform      (full depth)
│   ├── 04-rendering.md       rendering                 (full depth)
│   ├── 05-interaction.md     pointer & keyboard        (full depth)
│   ├── 06-events.md          events & callbacks        (full depth)
│   ├── 07-chrome.md          background/controls/panels/toolbars (full depth)
│   ├── 08-subflows.md        grouping & nesting        (full depth)
│   ├── 09-quality.md         performance, testing, a11y (full depth)
│   ├── 10-out-of-scope.md    explicit non-goals        (full depth)
│   ├── 11-recording-and-visual-testing.md  tapes + regression (full depth)
│   └── map.md                which file answers which requirement (generated)
├── decisions/             ← Architecture Decision Records
```

## Reading order

| If you want to… | Read |
| --- | --- |
| Understand the ambition in 5 minutes | `vision.md` |
| Port an existing Svelte Flow app | `porting-from-svelteflow.md` |
| See what the editor looks like | `recordings.md` |
| Know exactly what we build on | `reference/charm-ecosystem.md` |
| Know what the library shall do | `requirements/` |
| Know how it works | `design/` |
| Know what is decided and why | `decisions/` |
| Know how the editor is run while you change it | `design/development.md` |
| Know which file answers which requirement | `requirements/map.md` |

## Decisions

| ADR | Title |
| --- | --- |
| [0001](decisions/ADR-0001-package-decomposition.md) | Package decomposition: `core` / `render` / `tea` |
| [0002](decisions/ADR-0002-store-ownership.md) | Uncontrolled store with a fine-grained change stream |
| [0003](decisions/ADR-0003-lipgloss-in-core.md) | `core` depends on Lip Gloss for styling |
| [0004](decisions/ADR-0004-node-sizing.md) | Node sizing: declared, with opt-in auto-measure |
| [0005](decisions/ADR-0005-zoom-model.md) | Continuous zoom with a text-visibility threshold |
| [0006](decisions/ADR-0006-primary-use-case.md) | Primary use case: interactive workflow / pipeline editor |
| [0007](decisions/ADR-0007-rendering-substrate.md) | Rendering substrate: Lip Gloss Canvas, Ultraviolet, x/ansi |
| [0008](decisions/ADR-0008-testing-stack.md) | Testing stack: x/exp/golden, x/exp/teatest/v2, x/vt |
| [0009](decisions/ADR-0009-charm-stack.md) | Charm stack selection and dependency boundaries |
| [0010](decisions/ADR-0010-scope-decisions.md) | Scope decisions: minimap removed, standard panels shipped |
| [0011](decisions/ADR-0011-api-shape.md) | API shape: nested options, snapshots, Frame wrapper, panels package |
| [0012](decisions/ADR-0012-naming.md) | Naming conventions |
| [0013](decisions/ADR-0013-drawing-into-cells.md) | Drawing into cells: Lip Gloss for boxes, Ultraviolet for glyphs |
| [0014](decisions/ADR-0014-recording-and-visual-regression.md) | Recording and visual regression strategy |
| [0015](decisions/ADR-0015-the-chrome.md) | The chrome: controls, chrome focus and composited hit-testing |
| [0016](decisions/ADR-0016-the-subflow-model.md) | The subflow model: relative positions and clipping |
| [0017](decisions/ADR-0017-dangling-edges.md) | Dangling edges are kept and reported |
| [0018](decisions/ADR-0018-viewport-animation.md) | Viewport animation: duration and easing, driven by the adapter |
| [0019](decisions/ADR-0019-the-model-and-the-engine.md) | The engine is split into `model` and `engine` |
| [0020](decisions/ADR-0020-chrome-button-sizing.md) | The chrome's buttons are sized from their glyphs |

Module path: `github.com/ben-coeppicus/bubbleflow`.

## Conventions

- **Requirement IDs** are `REQ-<AREA>-<n>` (e.g. `REQ-VIEW-004`). IDs are stable;
  retired requirements are marked *withdrawn* rather than deleted.
- **Decision IDs** are `Q-nn`, and they are recorded in the decision log of
  the requirement batches; the decisions that were expensive to reverse are
  recorded as `ADR-nnnn` in `decisions/`.
- Anything marked **[BLOCKED: Q-nn]** in a spec is waiting on that question.
- Status legend: `Draft` — written but not agreed. `Agreed` — reviewed and binding.
  `Superseded` — replaced, kept for history.
