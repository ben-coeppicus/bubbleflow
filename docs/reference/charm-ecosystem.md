# The Charm ecosystem — capability survey and our usage

**Status:** Agreed v1.0
**Scope:** every public Charm library that could plausibly serve bubbleflow, what it
does, and what we would use it for.

The user's brief: *"use the full charm set of libraries for as much as possible."*
This document is the audit that turns that brief into concrete decisions, and it
also marks the places where the Charm set does **not** cover our needs and we must
build the gap ourselves.

---

## 1. Inventory

| Library | Module path | Latest | What it is | Verdict |
| --- | --- | --- | --- | --- |
| Bubble Tea | `charm.land/bubbletea/v2` | v2.2.0 | TUI framework: the Elm architecture, event loop, renderer, input decoding | **Use** — host framework |
| Lip Gloss | `charm.land/lipgloss/v2` | v2.1.1 | Styling, layout, borders, colour, and (new) `Canvas`/`Layer`/`Compositor` | **Use** — styling *and* rendering substrate |
| Bubbles | `charm.land/bubbles/v2` | v2.2.2 | Ready-made TUI components | **Use** — chrome components |
| Ultraviolet | `github.com/charmbracelet/ultraviolet` | v0.0.0-2026… | Low-level terminal primitives: cells, screens, borders, layout, styled strings | **Use** — under Lip Gloss |
| x/ansi | `github.com/charmbracelet/x/ansi` | v0.12.0 | ANSI escape sequence toolkit: parsing, styles, truncation, wrapping, hyperlinks, graphics | **Use** |
| x/cellbuf | `charm.land/x/cellbuf` | v0.x | A general-purpose cell buffer with cells, lines, wrapping, pens | **Reference / possible use** |
| x/input | `charm.land/x/input` | v0.x | Key and mouse input parsing | **Reference** |
| x/vt | `github.com/charmbracelet/x/vt` | v0.1.1 | A virtual terminal emulator | **Use** — under x/vttest |
| x/exp/golden | `github.com/charmbracelet/x/exp/golden` | v0.1.0 | Golden-file assertions | **Use** — render tests |
| x/exp/teatest | `github.com/charmbracelet/x/exp/teatest/v2` | v0.0.0-2026… | Drive a Bubble Tea program in tests, assert on output | **Use** — integration tests |
| x/exp/charmtone | `charm.land/x/exp/charmtone` | v0.x | Generates a colour tone/palette from a base colour | **Could** — theme generation |
| x/exp/toner | `charm.land/x/exp/toner` | v0.x | Colour tone manipulation | **Could** — theme generation |
| x/colors | `charm.land/x/colors` | v0.x | Colour parsing and conversion | **Could** |
| x/wcwidth | `charm.land/x/wcwidth` | v0.x | Wide-character width tables | **Indirect** (via lipgloss) |
| x/vttest | `github.com/charmbracelet/x/vttest` | v0.0.0-2026… | A pseudo-terminal with a VT emulator behind it | **Use** — screen-level snapshot tests |
| x/term | `charm.land/x/term` | v0.x | Terminal environment helpers | **Indirect** |
| x/termios | `charm.land/x/termios` | v0.x | Terminal attribute control | **Indirect** |
| x/powernap | `charm.land/x/powernap` | v0.x | Detect when the machine sleeps (so we can pause animations) | **Could** |
| x/sequin | `charm.land/x/sequin` | v0.x | Human-readable ANSI sequences | **Could** — `--debug-render` |
| x/mosaic | `charm.land/x/mosaic` | v0.x | Renders images into terminal cells (half-blocks) | **Could** — node icons |
| x/nerdfont | `charm.land/x/nerdfont` | v0.x | Nerd Font glyphs | **Use** — the optional Nerd Font glyph set (REQ-RENDER-044) |
| x/json | `charm.land/x/json` | v0.x | JSON helpers | **Could** — graph (de)serialisation |
| x/editor | `charm.land/x/editor` | v0.x | Text editor primitives | **Reference** |
| x/sshkey | `charm.land/x/sshkey` | v0.x | SSH key handling | **Could** — `wish` server auth |
| Colour Profile | `charm.land/colorprofile` | v0.4.3 | Detects the terminal's colour capability | **Use** — theme degradation |
| Glamour | `charm.land/glamour` | v1.0.1 | Stylesheet-based markdown rendering | **Use** — markdown node content, docs |
| Huh | `charm.land/huh/v2` | v2.0.3 | Terminal forms and prompts | **Use** — node property editor |
| Log | `charm.land/log` | v1.0.1 | Minimal colourful structured logging | **Use** — diagnostics |
| Harmonica | `charm.land/harmonica` | v0.2.0 | Physics-based (spring) animation | **Use** — viewport animation |
| Wish | `charm.land/wish` | v1.4.8 | SSH server middleware for Bubble Tea apps | **Use** — ship a flow editor over SSH |
| Fang | `charm.land/fang` | v0.x | CLI starter kit (Cobra + Charm styling) | **Use** — the `bubbleflow` CLI |
| Bubblezone | `charm.land/x/bubblezone` | — | Mouse-region tracking for Bubble Tea | **No** — superseded by our own hit-testing |
| Glow | `github.com/charmbracelet/glow` | — | Markdown viewer | **No** — a CLI, not a library |
| Crush / fantasy / catwalk | — | — | LLM tooling | **No** — out of scope |
| Soft Serve | — | — | Git server | **No** — out of scope |
| Vhs / Freeze | — | — | Terminal recording / image generation | **No** — but see §6 |
| Tone | `charm.land/tone` | v0.x | Charm's colour system | **Could** — theme palette |
| Charm CLI | `github.com/charmbracelet/charm` | — | Charm's own build tooling | **No** |
| Sequin | — | — | see above | **Could** |

---

## 2. Bubble Tea (`charm.land/bubbletea/v2`)

### Capabilities
- `tea.Model` with `Init() Cmd`, `Update(Msg) (Model, Cmd)`, `View() View`.
- `tea.View` carries content, a cursor, **terminal feature flags** (alt screen,
  mouse mode), and **layers** — so a view can be composed of several layers.
- Message types: `tea.KeyPressMsg`, `tea.KeyReleaseMsg`, `tea.MouseClickMsg`,
  `tea.MouseReleaseMsg`, `tea.MouseMotionMsg`, `tea.MouseWheelMsg`,
  `tea.WindowSizeMsg`, `tea.QuitMsg`, …
- `tea.MouseMode`: `MouseModeNone`, `MouseModeCellMotion`, `MouseModeAllMotion`.
- `tea.SequenceMsg` for queued input; `tea.Batch`, `tea.Sequence`, `tea.Tick`,
  `tea.Every`.
- `tea.Program` options: alt screen, mouse mode, bracketed paste, focus
  reporting, output throttling.

### Our use
| Capability | Use in bubbleflow |
| --- | --- |
| `tea.Model` | The `tea` package's `Model` wraps an `engine.Store` + `render.Renderer`. |
| `tea.View` | Built from `lipgloss.Canvas.Render()`. `MouseMode` set to `MouseModeCellMotion` so we get motion events while dragging. |
| `tea.WindowSizeMsg` | Resizes the canvas; triggers a re-render and a `fitView` if requested. |
| `tea.KeyPressMsg` | Dispatched through the `model.KeyMap`. Unbound keys are *not* consumed. |
| `tea.Mouse*Msg` | Translated into `model.PointerEvent` and fed to the interaction state machine. |
| `tea.Tick` / `tea.Every` | Drive viewport animations and animated edges. |
| `tea.Sequence` | Order the "start drag → move → end" event processing deterministically. |
| `tea.Program` opts | The adapter asks for alt screen + mouse; the host can override. |

### Gaps
Bubble Tea gives us *events*, not *geometry*. Everything spatial — hit-testing,
edge routing, culling — is ours to build.

---

## 3. Lip Gloss v2 (`charm.land/lipgloss/v2`)

This is the most consequential library for us, because v2 grew a **canvas and
compositor** that map almost exactly onto our rendering design.

### Capabilities
- `lipgloss.Style` — colours, padding, margin, border, alignment, width/height,
  `Inherit`, `Copy`, `Render`.
- Borders: `NormalBorder`, `RoundedBorder`, `BlockBorder`, `OuterHalfBlockBorder`,
  `InnerHalfBlockBorder`, `ThickBorder`, `DoubleBorder`, `HiddenBorder`,
  `MarkdownBorder`, `ASCIIBorder` — plus **border blending** (gradient borders).
- Layout: `JoinHorizontal`, `JoinVertical`, `Place`, `NewStyle().Width/Height/
  MaxWidth/MaxHeight/Padding/Margin/Align`.
- **`lipgloss.Canvas`** — a cell buffer implementing `uv.Screen` and
  `uv.Drawable`: `NewCanvas(w,h)`, `SetCell`, `CellAt`, `Clear`, `Resize`,
  `Compose(drawable)`, `Draw(screen, area)`, `Render()`.
- **`lipgloss.Layer`** — a positioned, z-ordered block of styled content with an
  optional ID: `NewLayer(content, children...)`, `.ID()`, `.X()`, `.Y()`, `.Z()`.
- **`lipgloss.Compositor`** — flattens a layer tree, sorts by z, and provides
  `Draw(screen, area)`, `Render()`, and **`Hit(x, y) LayerHit`** (top-most layer
  with a non-empty ID at a point).
- `lipgloss.Wrap`, `lipgloss.Width/Height/Size`.
- Bundled components in v2: `lipgloss/table` (with column resizing),
  `lipgloss/tree`, `lipgloss/list`.
- `lipgloss.Compat` — renders v1 styles.

### Our use

| Capability | Use in bubbleflow |
| --- | --- |
| `lipgloss.Style` on `Node`/`Edge` | Per-element styling (ADR-0003). |
| `Style.Border` + `RoundedBorder` | The default node frame. We get rounded corners for free. |
| `Style.Render` | Produces the ANSI string for a node box; parsed into cells by `uv.NewStyledString`. |
| `lipgloss.Canvas` | **Our cell buffer.** Replaces the hand-rolled `Canvas` we designed. Gives us wide-character handling, combining runes, hyperlinks and correct trailing-space trimming for free. |
| `lipgloss.Layer` + `Compositor` | Chrome layers (controls, panels) and — optionally — per-node layers so that `Compositor.Hit` gives us node hit-testing with IDs. |
| `lipgloss.JoinHorizontal` / `Place` | Laying out panel content, control buttons, edge labels. |
| `lipgloss/table` | A **node inspector** panel listing the focused node's properties. |
| `lipgloss/tree` | A **subflow outline / layer tree** panel, and a node-type palette. |
| `lipgloss/list` | A **node palette / library** sidebar. |
| `lipgloss.Wrap` | Wrapping long node content to the declared width (if we later allow it). |

### Design decision
We adopt **`lipgloss.Canvas` as the render target** and **`lipgloss.Compositor` for
chrome**, but keep our **own geometry-driven drawing for the graph layers**
(background/edges/nodes), because:
- edges are polylines, not rectangular text blocks, and must be rasterised into
  cells with direction-aware glyphs;
- per-node `Layer`s would mean parsing a styled string per node per frame;
- we need flow-space hit-testing for edges and handles anyway, so a single
  geometric hit-test path is simpler than two.

We *do* use `Compositor.Hit` for chrome, where bounding-box hit-testing is exactly
right (a button is a box).

---

## 4. Ultraviolet (`charm.land/ultraviolet`)

The new low-level terminal layer that Bubble Tea v2 and Lip Gloss v2 sit on.

### Capabilities
- `uv.Cell` (`Content`, `Width`, `Style`, `Link`), `uv.Style` (fg/bg/underline +
  an attribute bitmask), `uv.Link` (OSC 8 hyperlinks).
- `uv.Screen`, `uv.ScreenBuffer`, `uv.Drawable`, `uv.Rectangle`, `uv.Position`.
- `uv.NewStyledString(str)` — parses ANSI into drawable styled text.
- `uv.Border` + `NormalBorder`, `RoundedBorder`, `BlockBorder`, `ThickBorder`,
  `DoubleBorder`, `HiddenBorder`, `MarkdownBorder`, `ASCIIBorder` — borders that
  **draw directly into a screen**.
- `uv/layout` — a **constraint-based layout engine**: `Vertical`, `Horizontal`,
  constraints, flex, spacing, padding, `Split`.
- `uv.StyledString.Draw(screen, area)` — positioned drawing.

### Our use

| Capability | Use in bubbleflow |
| --- | --- |
| `uv.Screen` / `uv.ScreenBuffer` | The cell model behind `lipgloss.Canvas`. |
| `uv.Cell` | Direct cell writes for glyphs (edges, handles, markers) that are not part of a styled string. |
| `uv.Style` | Per-cell styling for directly-written glyphs. We must convert `lipgloss.Style` → `uv.Style`; see the gap below. |
| `uv.NewStyledString` | Turning a lipgloss-rendered box into drawable cells. |
| `uv.Border` | An alternative to lipgloss borders for node frames that draw straight into the canvas — cheaper than re-parsing a styled string. |
| `uv/layout` | Laying out the **canvas chrome**: a left palette sidebar, a right inspector, a bottom status bar. Also laying out node content. |

### Gap
There is no public `lipgloss.Style → uv.Style` converter that we found. We will
either (a) use `lipgloss.Style.Render()` + `uv.NewStyledString` (correct, slightly
slower), or (b) build a small converter for the subset of style properties we
support (fg/bg/attrs). We should benchmark (a) first; it is probably fine.

---

## 5. `x/ansi` (`charm.land/x/ansi`)

### Capabilities
- A full ANSI parser and writer: SGR styles, CSI sequences, OSC (including
  hyperlinks), DCS, DCS/APC passthrough.
- `ansi.Truncate`, `ansi.TruncateLeft`, `ansi.Cut` — **ANSI-aware** truncation
  (does not cut escape sequences).
- `ansi.Wrap` — ANSI-aware word wrapping.
- `ansi.Style` — a style builder emitting SGR sequences.
- `ansi.Color`, `ansi.Palette`, `ansi.Background`, `ansi.Underline`.
- `ansi.Hyperlink` — OSC 8 links.
- `ansi.Graphics` — Kitty / Sixel / iTerm2 inline graphics.
- `ansi.Method` — width measurement methods (`GraphemeWidth`, `WcWidth`, …).
- `ansi.Mouse`, `ansi.Mode`, `ansi.Cursor`, `ansi.Screen`, `ansi.Title`,
  `ansi.Clipboard`, `ansi.Notification`, `ansi.Progress`.

### Our use

| Capability | Use in bubbleflow |
| --- | --- |
| `ansi.Truncate` | Truncating node titles/labels to the node width *without* breaking ANSI styling. Directly answers open question Q-22. |
| `ansi.Cut` | Trimming a styled node box to fit a cell rect. |
| `ansi.Wrap` | Wrapping node content (when we allow it). |
| `ansi.Style` | Building per-cell styles for directly-written glyphs (edges, handles). |
| `ansi.Color` | Colours in the theme, including `nil` = "use terminal default". |
| `ansi.Hyperlink` | Making a node title a clickable OSC 8 link (e.g. open a run log). Nice-to-have. |
| `ansi.Method` | Consistent width measurement — we must use the same method everywhere. |

---

## 6. Bubbles v2 (`charm.land/bubbles/v2`)

Components: `cursor`, `filepicker`, `help`, `key`, `list`, `paginator`, `progress`,
`spinner`, `stopwatch`, `table`, `textarea`, `textinput`, `timer`, `tree`,
`viewport`.

### Our use

| Component | Use in bubbleflow |
| --- | --- |
| `bubbles/help` | **Keybinding help bar** rendered under the canvas. We generate it from our `KeyMap`, so the help text can never drift from the bindings. |
| `bubbles/key` | **Key binding descriptions and matching.** We use it to build the help bar and to render the current key state. |
| `bubbles/viewport` | Not for the graph (we have our own viewport) — but the host may want one. |
| `bubbles/list` | **Node palette** sidebar (available node types to add). |
| `bubbles/tree` | **Subflow outline** panel (parent/child structure). |
| `bubbles/table` | **Node inspector** panel (properties of the focused node). |
| `bubbles/textinput` | **Inline node renaming** and **search** (jump to node). |
| `bubbles/textarea` | **Multi-line node content editing**. |
| `bubbles/spinner` | **"Connecting…" / "Running…" indicators** on nodes, or a status spinner while a layout runs. |
| `bubbles/progress` | Progress bar for a long-running layout or an import. |
| `bubbles/paginator` | Pagination for the inspector/palette lists. |
| `bubbles/cursor` | Text cursor inside our text inputs. |
| `bubbles/filepicker` | Loading/saving a graph file. |
| `bubbles/timer`, `bubbles/stopwatch` | Optional; `bubbles/timer` could drive edge animations. |

**Important:** Bubbles components are Bubbletea `Model`s with their own `Update`.
To embed them in our chrome we must either compose models (each chrome component
gets its own `Update` call and a sub-region) or render them to a string
(`View()`) and treat that as layer content. The **render-to-string** approach is
simpler and fits our layer model; the **compose-models** approach allows the
component to handle keys itself. We will support the render-to-string approach for
v1 and document that interactive Bubbles components must be hosted by the
application, not by bubbleflow.

---

## 7. Glamour (`charm.land/glamour`)

Stylesheet-based markdown rendering for terminals.

### Our use
- **Markdown node content.** A node whose content is markdown (a documentation
  node, a run summary) can be rendered with Glamour into the node's box.
- **Node tooltips / inspector panels** can render markdown.
- Our own README and docs can be rendered with `glow`-style output.

Glamour has its own style system (`glamour/styles`), which we would want to
theme-match with our `Theme`.

---

## 8. Huh (`charm.land/huh/v2`)

Terminal forms and prompts: text, textarea, select, multiselect, confirm,
checkbox, note, spinner, group.

### Our use
- **Node property editor.** Selecting a node and pressing `e` opens a Huh form
  pre-filled with the node's properties; on submit, the store is updated.
- **Confirmation dialogs** (e.g. "delete 12 nodes and their edges?").
- **A palette picker** (choose a node type).

Because Huh takes over the terminal, bubbleflow must be able to **suspend**
itself and let the host run a Huh form. Our `tea` adapter's `Suspend()`/`Resume()`
(§ Q-16) makes this possible: the host stops forwarding keys to the flow, runs
the Huh form, then resumes.

---

## 9. Log (`charm.land/log`)

Minimal, colourful, structured logging with levels and prefixes.

### Our use
- Internal diagnostics: "connection rejected", "dangling edge", "hit-test miss".
- A `bubbleflow --verbose` mode writing to a log file (Bubble Tea's `tea.LogToFile`
  complements this).
- Logging must never be on the hot path of a frame.

---

## 10. Harmonica (`charm.land/harmonica`)

Spring-based physics animation: `NewSpring`, `NewHarmonicDamper`, `Spring.Update`.

### Our use
- **Viewport animations**: `fitView`, `setCenter`, `zoomTo` animate the viewport
  with a spring rather than a fixed-duration tween (matches Svelte Flow's
  `duration`/`ease` options, but nicer).
- **Node position animation** when the host moves a node programmatically.
- **Animated edges** could use a damper to advance the dash offset.

Harmonica is a dependency of `bubbletea/v2` already, so using it costs nothing.

---

## 11. Wish (`charm.land/wish`)

SSH server middleware: `wish.WithMiddleware`, `bubbletea.Middleware`, `wish.WithAddress`, etc.

### Our use
- **Ship a flow editor over SSH.** `bubbleflow serve --addr :2323` would give
  anyone on the network an interactive editor in their terminal. This is a
  natural fit: Wish runs a Bubble Tea program per connection.
- The session's terminal size maps to `tea.WindowSizeMsg` exactly as it does
  locally, so the canvas logic is unchanged.
- `x/sshkey` for key-based auth.

This turns the library into something you can *use* without writing a host app.

---

## 12. Fang (`charm.land/fang`)

Cobra-based CLI starter kit with Charm styling.

### Our use
- The `bubbleflow` CLI: `bubbleflow demo`, `bubbleflow serve`, `bubbleflow render
  graph.json`, `bubbleflow --version`.
- Consistent help output, colours, error formatting.

---

## 13. Colour Profile (`charm.land/colorprofile`)

Detects the terminal's colour capability (`TrueColor`, `ANSI256`, `ANSI`, `Ascii`,
`NoTTY`).

### Our use
- **Theme degradation.** `uv.ConvertStyle(style, profile)` and
  `cellbuf.ConvertStyle` convert a style for the detected profile. If we render
  to a `lipgloss.Canvas` and hand it to Bubble Tea, Bubble Tea already handles
  the profile — but for *our own* direct cell writes we need to know it.
- Detecting a non-TTY (piped output) so we can render plain text.

---

## 14. `x/exp/golden` and `x/exp/teatest/v2`

Both are imported by their `github.com/charmbracelet/…` path — the
`charm.land/x/…` vanity paths are not declared by these modules.

### `x/exp/golden`
```go
golden.RequireEqual(tb, out)          // compare against testdata/*.golden
// -update flag regenerates
```
Perfect for our **render golden tests**. `RequireEqual` escapes ANSI
sequences when it reports a difference, so goldens stay reviewable and
diffable in a diff tool.

### `x/exp/teatest/v2`
```go
tm := teatest.NewTestModel(t, model, teatest.WithInitialTermSize(120, 40))
tm.Send(tea.KeyPressMsg{...})
tm.Type("hello")
tm.WaitFinished(t)
tm.FinalModel(t)
tm.FinalOutput(t)
```
Perfect for **integration tests**: drive the whole app through synthetic input and
assert on the final model and the rendered output. This replaces most of the
hand-rolled test harness we would otherwise write.

---

## 15. `x/vt` — the virtual terminal

A full VT emulator with a screen buffer, scrollback, mouse and key decoding.

### Our use
- **Under `x/vttest`.** We depend on `x/vttest` rather than on `x/vt`
  directly: `x/vt` is the screen buffer, and the pseudo-terminal is what
  lets a program believe it has a terminal (ADR-0008).
- Verifying that our output renders correctly in a real terminal emulator.

---

## 15a. `x/vttest` — a PTY with a virtual terminal behind it

`x/vttest` combines a **real pseudo-terminal** with the `x/vt` emulator, so a
program under test believes it is talking to a terminal, while the test can
inspect the resulting screen.

### Capabilities

```go
term, err := vttest.NewTerminal(tb, cols, rows)  // a PTY + a VT emulator
term.Snapshot()                                   // a cell-level JSON snapshot
term.Image()                                      // the screen as a PNG
```

`Snapshot` records:

- `Rows`, `Cols`, `AltScreen`, `Title`
- `Cursor` — position, visibility, colour, style, blink
- `Modes` — the ANSI and DEC modes that are set
- `BgColor`, `FgColor`
- `Cells` — a `[][]Cell` grid, where each cell has its grapheme-cluster
  `Content`, its `Style` (fg, bg, underline colour and style, attributes), its
  `Link` (OSC 8) and its `Width`

`Image()` renders the emulator's screen to a PNG using Go Mono fonts (and lets
you supply your own).

### Our use

This is our **fine-grained visual regression** tool (ADR-0013):

- Drive the real Bubble Tea program through the PTY with synthetic input.
- Snapshot the screen and compare it against a committed JSON golden.
- Assert on **cells**, not pixels — a cell assertion says *which* cell is
  wrong; a pixel diff says only *that* something is.

On failure, the test helper writes a PNG so a human can see the problem.

Test-only dependency; it never reaches consumers.

---

## 15b. VHS — scripted terminal recordings

`charmbracelet/vhs` turns a `.tape` file — a scripted terminal session — into a
GIF, an MP4, a frame sequence, or a plain-text transcript.

### Capabilities

| Command | Purpose |
| --- | --- |
| `Output <path>` | Where to write. `.gif`, `.mp4`, `.webm`, a frame directory, or **`.ascii`/`.txt`**. |
| `Require <prog>` | Fail early if a program is missing. |
| `Set …` | `Shell`, `FontSize`, `FontFamily`, `Theme`, `Columns`, `Rows`, `Width`, `Height`, `Padding`, `Margin`, `BorderRadius`, `WindowBar`, `Framerate`, `TypingSpeed`, `CursorBlink`, `PlaybackSpeed`, `LoopOffset` |
| `Type "…"` / `Type@100ms "…"` | Type characters, optionally at a given speed. |
| `Enter`, `Tab`, `Space`, `Backspace`, `Up`/`Down`/`Left`/`Right`, `PageUp`/`PageDown`, `Ctrl+…` | Key presses. |
| `Wait` / `Wait+Screen` / `Wait+Line` / `Wait@30s` | **Block until the screen matches a regex.** |
| `Sleep <dur>` | A deliberate pause. |
| `Hide` / `Show` | Suppress frame capture (for build steps). |
| `Screenshot <path>` | Capture the current frame as a PNG. |
| `Env <K> <V>` | Set an environment variable. |
| `Source <tape>` | Include another tape. |

VHS also ships `vhs record` (record your own session to a tape), `vhs serve` (an
SSH server) and `vhs publish`.

### Our use

VHS is our **documentation and end-to-end regression** tool (ADR-0013):

- **Documentation (the primary use).** One tape per feature area, producing a
  GIF that is embedded in the README and the docs.
- **Regression.** The *same tape* also emits an `.ascii` transcript, which is
  committed and diffed in CI. VHS's own documentation describes this use:
  *"Use the `.txt` or `.ascii` output to generate golden files. Store these
  files in a git repository to ensure there are no diffs between runs of the
  tape file."*

Because our coordinate system is cells, we set `Set Columns` / `Set Rows` rather
than pixel sizes, and we fix the theme — so a recording is reproducible on any
machine.

VHS requires `ttyd` and `ffmpeg`, or the official container image
(`ghcr.io/charmbracelet/vhs`). `charmbracelet/vhs-action` runs tapes in CI.

---

## 16. `x/powernap`

Detects system sleep/wake.

### Our use
- **Pause animations while the machine sleeps.** A viewport spring animation that
  keeps ticking during suspend produces a jarring jump on wake. `powernap` lets
  us freeze the clock.

---

## 17. `x/sequin`

Human-readable ANSI sequences.

### Our use
- A `--debug-render` mode that prints the rendered frame with escapes spelled out
  (`<ESC>[1;31m` instead of a raw byte). Invaluable when debugging a rendering
  bug in a terminal.

---

## 18. `x/mosaic`

Renders an image into terminal cells using half-block characters.

### Our use
- **Node icons.** A node could carry an image (a service logo, a screenshot) and
  Mosaic could render it into the node's box. Fun, and genuinely useful for
  workflow editors where each step has an icon.
- Optional; off the critical path.

---

## 19. `x/nerdfont`

Nerd Font glyphs.

### Our use
- **The optional Nerd Font glyph set** (REQ-RENDER-044). We ship three
  interchangeable glyph sets — ASCII, Unicode box-drawing (the default) and
  Nerd Font — and the Nerd Font one is opt-in via `Options.GlyphSet`.
- Nerd Fonts are **not detectable at runtime**, so they cannot be selected
  automatically. This is why Unicode is the default rather than Nerd Font.
- When enabled, Nerd Font glyphs are used for node corners, handles, markers and
  edge joints.

---

## 20. `x/exp/charmtone` / `x/exp/toner` / `charm.land/tone`

Colour tone and palette generation.

### Our use
- **Procedural themes.** Generate a palette from a single accent colour, so a host
  app can theme the flow to match its brand.
- Derive a coherent set of node-type colours (input/output/group/selected/error)
  from one base.

---

## 21. What the Charm set does **not** give us

This is the important half of the audit. Everything below we build ourselves.

| Missing piece | Why nothing in Charm provides it | What we build |
| --- | --- | --- |
| **Graph model** (nodes, edges, handles, subflows) | No graph library in the Charm set | `model.Node`, `model.Edge`, `model.Handle`, `engine.Store` |
| **Edge routing geometry** (orthogonal / straight / smoothstep / bezier control points) | Pure geometry, not a terminal concern | `model/path.go`, ported from `@xyflow/system` |
| **Flow-space ↔ screen-space transform** | Specific to graph editors | `model.Viewport.Project/Unproject` |
| **Direction-aware line rasterisation into cells** | `cellbuf` has cells but no line drawing | `render/edges.go` — our glyph-selection rasteriser |
| **Node/edge hit-testing** | `Compositor.Hit` is layer-bounding-box only; edges need distance-based hit-testing | `engine` geometric hit-testing |
| **Subflow semantics** (relative positions, clipping, expand-parent) | Graph-specific | `model` and `engine` |
| **Interaction state machine** | Bubble Tea delivers events but has no gesture semantics | `engine/interaction.go` |
| **Culling / viewport-aware rendering** | Graph-specific | `render` |
| **Minimap** | Graph-specific | *(removed from our feature set — REQ-OUT-011)* |
| **Layout algorithms** | dagre/ELK are separate projects; `uv/layout` is a *box* layout engine, not a graph layout | `model.Layout` interface + optional implementations |

### The one gap in Lip Gloss we must bridge
`lipgloss.Style` and `uv.Style` are different types with no public converter.
Our plan: render node/edge chrome through `lipgloss.Style.Render()` and draw it
with `uv.NewStyledString`, and write raw glyphs (edges, handles, markers) with
`uv.Cell` + `uv.Style` built from `ansi.Style`. If profiling shows the ANSI
round-trip is too slow, we will write a small `lipgloss.Style → uv.Style`
converter for the properties we support.

---

## 22. Dependency plan

```
github.com/ben-coeppicus/bubbleflow
├── charm.land/bubbletea/v2        (tea package)
├── charm.land/lipgloss/v2         (model + render packages)
├── charm.land/ultraviolet         (render package — cells, borders, layout)
├── charm.land/x/ansi              (render package — styles, truncation)
├── github.com/charmbracelet/x/exp/golden     (test only)
├── github.com/charmbracelet/x/exp/teatest/v2 (test only)
├── github.com/charmbracelet/x/vttest         (test only)
└── charm.land/harmonica           (tea package — animations)
```

> The `charm.land/…` vanity paths are not yet declared by the `x/` modules:
> `go get charm.land/x/vttest` fails with *"module declares its path as:
> github.com/charmbracelet/x/vttest"*. The `charm.land` paths work for
> `lipgloss`, `bubbletea`, `bubbles`, `glamour`, `wish` and `fang`; the `x/`
> modules are imported by their `github.com/charmbracelet/…` path.

Optional, behind build tags or separate example programs:

```
charm.land/bubbles/v2             (examples: palette, inspector, help bar)
charm.land/glamour/v2             (examples: markdown node content)
charm.land/huh/v2                 (examples: node property form)
charm.land/wish/v2                (cmd/bubbleflow: serve over SSH)
charm.land/ssh                    (cmd/bubbleflow: serve over SSH)
github.com/charmbracelet/fang     (cmd/bubbleflow: CLI)
charm.land/log/v2                 (diagnostics)
charm.land/x/exp/charmtone        (procedural themes)
```

**Rule:** `model` and `render` depend only on Lip Gloss, Ultraviolet and `x/ansi`.
Everything that ties us to Bubble Tea, an SSH server, a CLI framework or a test
harness lives in `tea`, `examples` or `cmd`.
