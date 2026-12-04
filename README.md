# bubbleflow

**A node-based editor, workflow editor and diagram library for the terminal.**

[![CI](https://github.com/ben-coeppicus/bubbleflow/actions/workflows/ci.yml/badge.svg)](https://github.com/ben-coeppicus/bubbleflow/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/ben-coeppicus/bubbleflow.svg)](https://pkg.go.dev/github.com/ben-coeppicus/bubbleflow)
[![Go version](https://img.shields.io/badge/go-1.27%2B-blue.svg)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

`bubbleflow` is a Go library for building node graphs inside a terminal —
modelled on [Svelte Flow](https://svelteflow.dev), built on the
[Charm](https://charm.sh) ecosystem, and rendering into a character-cell
canvas rather than into a DOM.

```sh
go get github.com/ben-coeppicus/bubbleflow/model
go get github.com/ben-coeppicus/bubbleflow/engine
go get github.com/ben-coeppicus/bubbleflow/render
go get github.com/ben-coeppicus/bubbleflow/panels
go get github.com/ben-coeppicus/bubbleflow/tea
```

The command-line interface is installed on its own:

```sh
go install github.com/ben-coeppicus/bubbleflow/cmd/bubbleflow@latest
```

---

## What it is

- **A library.** `model` holds the graph and its geometry; `engine` holds the
  store and the interaction state machine. Neither has a dependency on Bubble
  Tea or on any terminal, so the engine can be driven headlessly — from a
  test, a server, or another TUI stack.
- **A renderer.** `render` turns a snapshot into a cell buffer. It is a pure
  function of `(snapshot, size, theme)`, which is what makes golden-file
  tests possible.
- **An adapter.** `tea` wires the two to Bubble Tea, translating keys and
  mouse events and turning frames into views.
- **A file format.** `flowfile` reads and writes the JSON the CLI reads: a
  plain description of a graph, deliberately not a save file, so two files
  that describe the same graph are byte-identical.
- **A CLI.** `bubbleflow demo`, `bubbleflow render <file>` and
  `bubbleflow serve` — the last one serves the editor over SSH.
- **A stable API.** `model`, `engine` and `render` follow semantic versioning,
  and CI fails when the exported API changes without the baseline being
  updated.
  See [the API stability policy](docs/design/api-stability.md).

## A graph in a terminal

![The basic graph](docs/assets/basic.gif)

Nodes, edges, handles, a background, a selection and a keyboard that does
everything a mouse does.

## Thirty seconds

```go
package main

import (
	"log"

	tea "charm.land/bubbletea/v2"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/render"
	flowtea "github.com/ben-coeppicus/bubbleflow/tea"
)

func main() {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		log.Fatal(err)
	}

	if err := store.SetNodes([]model.Node{
		model.NewNode("a", model.Point{X: 4, Y: 4}, "Hello"),
		model.NewNode("b", model.Point{X: 30, Y: 8}, "World"),
	}); err != nil {
		log.Fatal(err)
	}

	if err := store.SetEdges([]model.Edge{
		model.NewEdge("a-b", "a", "b"),
	}); err != nil {
		log.Fatal(err)
	}

	m, err := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: render.New(render.Options{Theme: render.DefaultDarkTheme()}),
	})
	if err != nil {
		log.Fatal(err)
	}

	if _, err := tea.NewProgram(m).Run(); err != nil {
		log.Fatal(err)
	}
}
```

## Try it

```sh
go run ./examples/basic        # the graph above
go run ./examples/workflow     # a full editor: drag, connect, select, delete
go run ./examples/subflow      # nested groups
go run ./examples/custom-nodes # your own node renderers
go run ./examples/inspector    # the help bar, the inspector and the palette
go run ./examples/ssh          # the editor over SSH
go run ./examples/headless     # the engine, with no terminal at all
```

Or install the CLI:

```sh
go install github.com/ben-coeppicus/bubbleflow/cmd/bubbleflow@latest
bubbleflow demo
bubbleflow serve --addr localhost:2323
```

## Features

| | |
| --- | --- |
| ![Connecting two nodes](docs/assets/connect.gif) | ![Nested groups](docs/assets/subflow.gif) |
| **Connecting two nodes** — `c` on the source, `c` on the target | **Nested groups** — a node that contains other nodes |
| ![The standard panels](docs/assets/panels.gif) | ![Edge types](docs/assets/edge-types.gif) |
| **The standard panels** — help bar, inspector, palette | **Edge types** — orthogonal (the default), straight, smoothstep, bezier |
| ![Edge markers](docs/assets/markers.gif) | ![Node and edge toolbars](docs/assets/toolbars.gif) |
| **Edge markers** — arrow, closed arrow, circle, square, diamond | **Toolbars** — a toolbar for the selected node or edge |
| ![Animated edges](docs/assets/animated.gif) | ![The zoomed-out overview](docs/assets/zoomed-out.gif) |
| **Animated edges** — the dash pattern moves along the path | **Zoomed out** — past the text threshold, only the frames remain |
| ![Background and controls](docs/assets/chrome.gif) | |
| **Chrome** — the background pattern, the zoom controls and the lock | |

Every recording is made from the same program the documentation describes,
and every one has a committed text transcript that CI diffs — except the
animated one, whose recording depends on the clock.

## The keyboard is the interface

The mouse is optional. Every action is reachable from the keyboard, because
a terminal is often used without one — and because one cell is a very small
click target.

![Moving a node with the keyboard](docs/assets/drag-node.gif)

| Key | Action |
| --- | --- |
| `Tab` / `Shift+Tab` | Move the focus |
| `Enter` / `Space` | Select the focused element |
| `Ctrl+Enter` | Add the focused element to the selection |
| `Ctrl+A` | Select everything |
| Arrows | Nudge the selection by one cell (`Shift` for five) |
| `c` | Connect: press on the source, then on the target |
| `r` | Reconnect: press on the edge, then on the new target |
| `s` | Resize: the arrow keys resize the focused node |
| `Delete` / `Backspace` | Delete the selection |
| `+` / `-` / `0` | Zoom in, out, reset |
| `1` | Frame the whole graph |
| `f` | Frame the selection |
| `Ctrl+G` | Move the focus onto the zoom controls, then `Enter` to press one |
| `Esc` | Cancel a gesture, or clear the selection |
| `q` / `Ctrl+C` | Leave the program |

The bindings are the terminal's own names, so `Ctrl+A` is `Meta+A` on a Mac.
A binding is a list, so `Cmd+A` works too.

The zoom controls at the bottom left do the same thing with the mouse, and the
lock button stops the pointer from changing the graph.

Every binding is overridable, and every action is a key in one struct:

```go
opts := engine.DefaultOptions()
opts.Interaction.KeyMap.Delete = []string{"x", "backspace"}
```

A host that wants a key for itself takes it, by emptying the binding:

```go
opts.Interaction.KeyMap.Quit = nil
```

The controls are drawn at the bottom left, and the lock button stops the
pointer from changing the graph. They are reachable from the keyboard too:
`Ctrl+G` moves the focus onto them and `Enter` presses the focused one.

## Headless

The engine does not need a terminal. `engine.WriteText` renders a graph as an
indented text tree — the terminal's answer to the DOM's accessibility tree:

![The text export](docs/assets/export-text.gif)

```
▸ Build [service]
  ▸ Deploy [service]
    edges: Build → Deploy
```

That output is deterministic and sorted, so it diffs cleanly between runs.

## The API is stable

A host writes code against `model`, `engine` and `render`, and expects it to keep
working. The library follows [semantic versioning](https://semver.org): a
breaking change needs a major version.

| | |
| --- | --- |
| **Semantic versioning** | A breaking change to `model`, `engine` or `render` requires a major version. CI compares the exported API against a committed baseline and fails when it changes without the baseline being updated. |
| **Deprecation** | A deprecated identifier is marked `// Deprecated:` and kept for at least one minor release. |
| **The cell is the unit** | Every coordinate, size and distance is in cells, never pixels. |
| **The store owns the state** | You mutate the graph through the store and observe it through the change stream. |
| **The renderer is pure** | It is a function of `(snapshot, size, theme)` — no clock, no randomness, no mutation. |
| **Callbacks run unlocked** | A handler may call back into the store without deadlocking. |
| **The keyboard is complete** | Every action the pointer can perform is reachable from the keyboard. |

The full policy, including what a host may and may not rely on, is in
[`docs/design/api-stability.md`](docs/design/api-stability.md).

## Documentation

| | |
| --- | --- |
| [`docs/README.md`](docs/README.md) | The documentation index |
| [`docs/vision.md`](docs/vision.md) | Why the project exists |
| [`docs/requirements/`](docs/requirements/) | What it shall do, batch by batch |
| [`docs/design/`](docs/design/) | How it works |
| [`docs/design/api-stability.md`](docs/design/api-stability.md) | What may change, and what may not |
| [`docs/design/development.md`](docs/design/development.md) | The development loop, and the hot reload |
| [`docs/decisions/`](docs/decisions/) | The decisions, and why they were taken |
| [`docs/recordings.md`](docs/recordings.md) | Every feature area, with its recording and its transcript |
| [`docs/porting-from-svelteflow.md`](docs/porting-from-svelteflow.md) | Coming from Svelte Flow? |
| [`examples/README.md`](examples/README.md) | The examples, and what each one shows |
| [`CONTRIBUTING.md`](CONTRIBUTING.md) | How to contribute |

## Versions

The library follows [semantic versioning](https://semver.org). A breaking
change to `model`, `engine` or `render` needs a major version, and CI
compares the exported API against a committed baseline to make sure of it.

| | |
| --- | --- |
| **Go** | 1.27 or newer. |
| **The library** | `go get github.com/ben-coeppicus/bubbleflow/model` and the other packages. |
| **The CLI** | `go install github.com/ben-coeppicus/bubbleflow/cmd/bubbleflow@latest`, or a binary from the [releases](https://github.com/ben-coeppicus/bubbleflow/releases). |
| **The changelog** | [`CHANGELOG.md`](CHANGELOG.md). |

## Development

```sh
task dev         # run the demo editor with hot reload (needs air)
task dev:watch   # rebuild on save, and run the editor in a second terminal
task build      # build every package
task test       # run the tests
task lint       # gofmt, go vet and staticcheck
task tapes      # record every tape (GIF + .ascii transcript)
task check-tapes # fail if the manifest and the tapes directory disagree
task check-snapshots # fail if a tape has no screen snapshot, or runs too long
task check-transcripts # record, and compare the transcripts with the committed ones
```

The hot reload rebuilds the editor on every save and starts it again in the
same terminal. It needs [air](https://github.com/air-verse/air), and a
little help to hand the terminal to the editor — see
[`docs/design/development.md`](docs/design/development.md) for the whole
loop, and for why the terminal needs that help.

The recordings are made with [VHS](https://github.com/charmbracelet/vhs) in
its official container, so a transcript produced on a laptop and a transcript
produced in CI are byte-identical. See
[`docs/design/recording.md`](docs/design/recording.md).

The public API is checked against a committed baseline, so a breaking change
cannot slip through unnoticed. The comparison sees changed signatures,
changed struct fields and changed constant values — not only changed names:

```sh
go run ./internal/apidiff --check  # fail if the API changed
```

## License

[MIT](LICENSE) © 2026 Ben Cöppicus.
