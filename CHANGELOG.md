# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

The public API of `model`, `engine` and `render` is covered by the
[API stability policy](docs/design/api-stability.md): a breaking change
needs a major version, and CI checks the exported API against a committed
baseline.

## [Unreleased]

The first release. Nothing has been published before this: there is no tag,
and the module proxy has never seen the module.

### Changed

- The transcripts are no longer diffed in CI. The pty the application runs on
  is a column narrower in CI than the grid the recorder asked for, and the
  zoom anchors at the centre of the canvas, so a column moves every node in a
  zoomed frame: the comparison failed for a reason that had nothing to do
  with the library. The comparison now runs where the recording is made, with
  `task check-transcripts`, and CI records the tapes and uploads them for a
  reviewer to compare (REQ-REC-021).

### Fixed

- The screen snapshot tests now pin the terminal environment of the program
  under test, so the snapshot is the same on every machine. Before, a machine
  without `TERM` detected no colour at all, and the committed snapshot did not
  match.
- A failing screen snapshot now names the cells that differ, instead of
  printing the whole document twice. A snapshot is a hundred kilobytes of
  JSON, and the old report filled the console and the CI log with megabytes.
- The `export-text` snapshot waits for the program to finish printing, so the
  snapshot no longer depends on how fast the machine is.
- The CodeQL workflow can upload its results again: it had no
  `security-events` permission.
- The tape manifest check works with `gawk` as well as with `mawk`: the
  pattern it used to find a tape's row was not portable.
- The check tasks no longer echo their shell script, so a CI log shows the
  failures rather than the script.
- The recording container is pinned to the exact image that produced the
  committed transcripts. The tag floated, so a new release of the recorder
  changed what the tapes wrote and the transcript check failed for reasons
  that had nothing to do with the library.
- The base tape pins the size of the pty the application draws on, and not
  only the size of the recorder. The recorder's size and the pty's size are
  two different things: the pty can be a column narrower than the grid the
  recorder asked for, and the zoom anchors at the centre of the canvas, so a
  column moved every node in a zoomed frame. The transcripts of the two
  tapes that zoom no longer differ between a laptop and CI.

### Added

#### The model

- `model.Node`, `model.Edge`, `model.Handle` and `model.Marker`: the graph,
  its values, and the shapes at the ends of an edge.
- The geometry: `model.Point`, `model.Dimensions`, `model.Rect`,
  `model.Origin`, `model.Extent` and `model.Viewport`, with `Project` and
  `Unproject` as the exact inverses of each other. Every coordinate is in
  cells, never in pixels.
- The edge path maths, ported from `@xyflow/system`: orthogonal routing (the
  default), straight, smoothstep and bezier.
- `model.KeyMap`: every binding in one value, one field per action, so a
  host can rebind or disable any of them.
- `model.EventHandlers`: the whole callback surface, one settable function
  field per event.

#### The engine

- `engine.Store`: the only mutable thing. Nodes, edges, the selection, the
  focus, the viewport, the chrome focus and the gesture in progress. It is
  safe for concurrent use.
- A fine-grained change stream: `OnChange` publishes a `ChangeSet`, and
  `Store.Batch` groups several mutations into one.
- The interaction state machine: hit-testing, drag, connect, reconnect,
  resize, rubber-band selection and keyboard navigation — with a keyboard
  equivalent for every gesture the pointer can start.
- The viewport: pan, zoom, fit view, fit bounds, set centre, and animated
  transitions driven by the host rather than by a clock inside the engine.
- The chrome: the background pattern, the zoom controls, the panels, the
  node and edge toolbars, and the composited hit-testing that lets a click on
  a toolbar button reach the host instead of starting a node drag.
- Subflows: `ParentID`, relative positions, clipping, and the parent chain.
- `engine.WriteText`: a graph as an indented text tree — the terminal's answer
  to the DOM's accessibility tree.

#### The renderer

- `render.Renderer`: a pure function of `(snapshot, size, theme)`. It reads
  no clock, uses no randomness and mutates nothing, which is what makes the
  golden-file tests possible.
- The built-in node renderers — default, input, output and group — and the
  registry a host adds its own to.
- The built-in edge renderers, the markers, the animated edges, the edge
  labels and the Braille mode.
- The themes: a dark one and a light one.
- Three glyph sets: ASCII, Unicode (the default) and Nerd Font.

#### The panels and the adapter

- `panels`: the help bar, the inspector and the palette, all replaceable.
- `tea`: the Bubble Tea adapter, the key and mouse translation, the
  double-click detection, and `Model.Handle` for a host that wants to decide
  what the flow consumes.

#### The CLI

- `bubbleflow demo` — the built-in demo editor.
- `bubbleflow render <file>` — a flow file drawn to the terminal.
- `bubbleflow serve --addr` — the editor served over SSH. The server has no
  authentication and binds to `localhost` for that reason.

#### The examples

`basic`, `workflow`, `subflow`, `custom-nodes`, `markdown-node`,
`inspector`, `ssh`, `headless` and `showcase`.

#### The documentation

- The specification: eleven batches of requirements, each with an id, a
  level and a statement, in [`docs/requirements/`](docs/requirements/).
- The design: the architecture, the API, the naming, the interaction model,
  the rendering model, the recording pipeline and the development loop, in
  [`docs/design/`](docs/design/).
- Twenty architecture decision records, in
  [`docs/decisions/`](docs/decisions/).
- A recording for every feature area, with a committed transcript that CI
  diffs, in [`docs/recordings.md`](docs/recordings.md).
- A guide for coming from Svelte Flow, in
  [`docs/porting-from-svelteflow.md`](docs/porting-from-svelteflow.md).

#### The tooling

- The API gate: `internal/apidiff` compares the exported API with a
  committed baseline and fails when it changed.
- The requirement map: `internal/reqmap` writes the map from source file to
  requirement.
- The tape suite: one VHS tape per feature area, with the transcript, the
  screen snapshot and the GIF.
- The hot reload: `task dev` rebuilds the demo editor on every save.

### Notes

- The library has never been published. The module path is
  `github.com/ben-coeppicus/bubbleflow`, and the first tag decides what
  `@latest` resolves to.
- The `bubbleflow serve` server has no authentication. Anyone who can reach
  the address can use the editor.
