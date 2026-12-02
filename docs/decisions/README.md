# Architecture Decision Records

Each ADR records a decision that is expensive to reverse.

Format:

```md
# ADR-NNNN — Title

- **Status:** Proposed | Accepted | Superseded by ADR-NNNN
- **Date:** YYYY-MM-DD
- **Deciders:** …

## Context
What forced the decision.

## Decision
What we decided.

## Consequences
What becomes easier, what becomes harder, what we must now do.
```

## Index

| ADR | Title | Status |
| --- | --- | --- |
| [ADR-0001](ADR-0001-package-decomposition.md) | Package decomposition: core / render / tea | Superseded by ADR-0019 |
| [ADR-0002](ADR-0002-store-ownership.md) | Uncontrolled store with a fine-grained change stream | Accepted |
| [ADR-0003](ADR-0003-lipgloss-in-core.md) | `core` depends on Lip Gloss for styling | Accepted |
| [ADR-0004](ADR-0004-node-sizing.md) | Node sizing: declared, with opt-in auto-measure | Accepted |
| [ADR-0005](ADR-0005-zoom-model.md) | Continuous zoom with a text-visibility threshold | Accepted |
| [ADR-0006](ADR-0006-primary-use-case.md) | Primary use case: interactive workflow / pipeline editor | Accepted |
| [ADR-0007](ADR-0007-rendering-substrate.md) | Rendering substrate: Lip Gloss Canvas, Ultraviolet, x/ansi | Accepted |
| [ADR-0008](ADR-0008-testing-stack.md) | Testing stack: x/exp/golden, x/exp/teatest/v2, x/vt | Accepted |
| [ADR-0009](ADR-0009-charm-stack.md) | Charm stack selection and dependency boundaries | Accepted |
| [ADR-0010](ADR-0010-scope-decisions.md) | Scope decisions: minimap removed, standard panels shipped | Accepted |
| [ADR-0011](ADR-0011-api-shape.md) | API shape: nested options, snapshots, Frame wrapper, panels package | Accepted |
| [ADR-0012](ADR-0012-naming.md) | Naming conventions | Accepted |
| [ADR-0013](ADR-0013-drawing-into-cells.md) | Drawing into cells: Lip Gloss for boxes, Ultraviolet for glyphs | Accepted |
| [ADR-0014](ADR-0014-recording-and-visual-regression.md) | Recording and visual regression strategy | Accepted |
| [ADR-0015](ADR-0015-the-chrome.md) | The chrome: controls, chrome focus and composited hit-testing | Accepted |
| [ADR-0016](ADR-0016-the-subflow-model.md) | The subflow model: relative positions and clipping | Accepted |
| [ADR-0017](ADR-0017-dangling-edges.md) | Dangling edges are kept and reported | Accepted |
| [ADR-0018](ADR-0018-viewport-animation.md) | Viewport animation: duration and easing, driven by the adapter | Accepted |
| [ADR-0019](ADR-0019-the-model-and-the-engine.md) | The engine is split into `model` and `engine` | Accepted |
| [ADR-0020](ADR-0020-chrome-button-sizing.md) | The chrome's buttons are sized from their glyphs | Accepted |

## Themes

The twenty ADRs cluster into four themes:

1. **Separation** (0001, 0002, 0009, 0019) — the engine is framework-free and
   owns its state; the host owns everything else. The model is separated from
   the engine, so that describing a graph does not mean importing the state
   machine that mutates it.
2. **Terminal honesty** (0004, 0005, 0016, 0020) — we do not pretend the
   terminal is a browser. Sizes are declared, text does not scale, a group is a
   container and clips its children, a button is as wide as its glyph, and the
   differences are documented.
3. **Borrow, don't rebuild** (0003, 0007, 0008, 0013) — the Charm ecosystem
   already has cells, canvases, layers, hit-testing, golden files and a test
   harness. We use them rather than writing our own.
4. **The keyboard comes first** (0015) — every action the pointer can perform
   is reachable from the keyboard, and the chrome has its own focus so that it
   does not take `Tab` away from the host.

ADR-0011 and ADR-0012 together settle the *shape* of the public API: how options
are grouped, what renderers receive, and how every exported identifier is named.
The full identifier list is in [`../design/naming.md`](../design/naming.md).

ADR-0017 and ADR-0018 settle two things the requirements left open: what the
library does with an edge whose endpoints are missing, and how an animated
viewport is driven without putting a clock inside the engine.

ADR-0011 and ADR-0012 together settle the *shape* of the public API: how options
are grouped, what renderers receive, and how every exported identifier is named.
The full identifier list is in [`../design/naming.md`](../design/naming.md).
