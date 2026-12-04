# ADR-0009 — Charm stack selection and dependency boundaries

> **Amended by [ADR-0019](ADR-0019-the-model-and-the-engine.md).** The decision
> stands — the Charm stack is adopted widely, and each package is bounded — but
> the package that depends on Lip Gloss is now `model` rather than `core`.

- **Status:** Accepted
- **Date:** 2026-11-30
- **Deciders:** ben-coeppicus

## Context

The brief is to use the Charm ecosystem as widely as possible. Taken literally that
would mean depending on everything — Wish, Glamour, Huh, Fang, Bubbles — in the
library itself. That would be wrong: it would bloat every consumer's binary,
couple the core engine to a CLI framework and an SSH server, and make the core
untestable outside a terminal.

## Decision

We adopt the **widest sensible** set of Charm libraries, with dependency
boundaries drawn by package.

### Core dependencies (all consumers get these)

| Module | Used by | For |
| --- | --- | --- |
| `charm.land/lipgloss/v2` | `core`, `render` | Styles, borders, layout, `Canvas`, `Layer`, `Compositor` |
| `charm.land/ultraviolet` | `render` | Cells, styled strings, borders, layout engine |
| `charm.land/x/ansi` | `render` | ANSI-aware truncation, styles, colours |
| `charm.land/x/nerdfont` | `render` | The optional Nerd Font glyph set (REQ-RENDER-044) |
| `charm.land/bubbletea/v2` | `tea` | The host framework |

### Optional / example dependencies (not in the library's import graph)

| Module | Used by | For |
| --- | --- | --- |
| `charm.land/bubbles/v2` | `examples/` | Help bar, palette, inspector, text input |
| `charm.land/glamour` | `examples/` | Markdown node content |
| `charm.land/huh/v2` | `examples/` | Node property forms |
| `charm.land/log` | `tea` (optional build tag) | Diagnostics |
| `charm.land/x/exp/charmtone` | `examples/` | Procedural themes |
| `charm.land/x/sequin` | `cmd/` | `--debug-render` human-readable ANSI |
| `charm.land/x/mosaic` | `examples/` | Node icons from images |
| `charm.land/x/powernap` | `tea` | Pause animations across sleep |

### Command dependencies

| Module | Used by | For |
| --- | --- | --- |
| `charm.land/fang` | `cmd/bubbleflow` | The CLI: `demo`, `serve`, `render` |
| `charm.land/wish` | `cmd/bubbleflow` | Serve the editor over SSH |
| `charm.land/x/sshkey` | `cmd/bubbleflow` | Key-based auth for the SSH server |

### Test-only dependencies

`charm.land/x/exp/golden`, `charm.land/x/exp/teatest/v2`, `charm.land/x/vt`
(see ADR-0008).

## Consequences

- `core` and `render` remain free of Bubble Tea, of any CLI framework, and of any
  server framework. A `tview` or `tcell` host needs only `core` + `render`.
- The `tea` package is the only place that knows about Bubble Tea.
- Examples and the CLI are separate `main` packages, so their dependencies do not
  leak into library consumers.
- We get the "use the full Charm set" benefit — every one of these libraries has a
  concrete role — without a single fat dependency.
- `bubbles` components are rendered to strings and composited as layers rather
  than driven as sub-models; interactive Bubbles components must be hosted by the
  application. This is stated in the docs.
- The library emits ordinary ANSI and does not detect the terminal's colour
  capability itself. Lip Gloss and Bubble Tea both apply the profile on the
  writer's side, so the library does not fight the detection (REQ-QUAL-041).
  The library therefore depends on no colour library of its own.
