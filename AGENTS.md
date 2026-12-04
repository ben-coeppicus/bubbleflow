# AGENTS.md

The guide for a coding agent working on this repository.

## What this is

`bubbleflow` is a Go library for building node-based editors, workflow editors
and diagrams inside the terminal. It is modelled on
[Svelte Flow](https://svelteflow.dev) and built on the
[Charm](https://charm.sh) ecosystem (Bubble Tea, Lip Gloss, Ultraviolet).

The library has never been published: there are no tags, and the module proxy
returns "not found" for it. **The public API can be changed freely** — but the
API gate still has to be re-accepted, and the change has to be deliberate.

## The packages

| Package | What it is | Depends on |
| --- | --- | --- |
| `model` | The graph model and the geometry. Values, no state, no clock. | `lipgloss` |
| `engine` | The store and the interaction machine. The only mutable thing. | `model` |
| `render` | The renderer: a snapshot becomes a cell buffer. | `model`, `engine` |
| `panels` | The standard chrome panels: the help bar, the inspector, the palette. | `model`, `engine`, `render` |
| `tea` | The Bubble Tea adapter. | all of the above |
| `flowfile` | The JSON flow format: the CLI reads it, and a host can too. | `model`, `engine` |

The `internal/` packages are the tools and the shared fixtures:

| Package | What it is |
| --- | --- |
| `internal/apidiff` | The API gate. |
| `internal/reqmap` | The generator for the requirement map. |
| `internal/transcript` | The tape transcripts and the checks against them. |
| `internal/demo` | The demo graph, shared by the CLI and the examples. |
| `internal/hostkey` | The SSH host key. |
| `internal/testutil` | The test harness the tea tests share. |
| `internal/ttyrun` | The tool that hands the terminal to a program air starts. |

The dependency runs one way. `model` must never import `engine`; `engine` must
never import `render`.

### What belongs where

- **A value that a host sets on a node or an edge** → `model`.
- **A rule that does not need a store** (the draw order, the hidden nodes, the
  parent chain, the validation) → `model`.
- **Anything that mutates, or that reads the clock** → `engine`.
- **Anything that draws** → `render`.
- **A knob that only the renderer reads** → `render.Options`. The controls are
  the exception: the engine needs them too, because they are keyboard focus
  targets.

## The rules

1. **One store owns the graph.** A host mutates through the store's methods and
   observes through the change stream. Nothing hands out a reference to the
   store's own collections (REQ-STORE-002).
2. **A snapshot is a copy.** `Snapshot()` shares nothing with the store: a later
   change to the graph cannot change a snapshot that was already taken, and a
   host cannot write through a snapshot into the store.
3. **Callbacks run outside the lock.** A handler may call back into the store
   (REQ-STORE-004).
4. **The renderer is a pure function** of (snapshot, size, theme). It never
   reads the clock and never mutates the store (REQ-RENDER-002).
5. **The keyboard is complete.** Every action the pointer can perform is
   reachable from the keyboard (REQ-QUAL-030).
6. **Every coordinate is in cells**, never in pixels (REQ-MODEL-002).
7. **Every exported identifier has a doc comment** that starts with the
   identifier's name, and every requirement the code implements is cited by its
   `REQ-…` id in the comment above it.

## Working on the code

```sh
go build ./...
go test ./...
go test -race ./...
go vet ./...
gofmt -l .                                  # must print nothing
go run honnef.co/go/tools/cmd/staticcheck@latest ./...
go run ./examples/headless > /dev/null      # the examples must run, not just compile
```

### The hot reload

`task dev` runs the demo editor under [air](https://github.com/air-verse/air):
it rebuilds the editor on every save and starts it again in the same
terminal. `task dev:watch` only rebuilds, and the editor is run in a second
terminal with `task dev:run`.

The editor is a Bubble Tea program, and Bubble Tea needs the terminal. Air
starts the program it runs in a *background* process group, and a program
that reads the terminal from the background is stopped by the kernel with
`SIGTTIN`. `internal/ttyrun` takes the foreground for the program before it
starts it. It is a development tool: the library does not depend on it, and
a program run from a shell needs none of it.

The whole loop is in [`docs/design/development.md`](docs/design/development.md).

The CI also enforces an **80 % coverage floor** on `model`, `engine` and
`render`, and the **API gate**:

```sh
go run ./internal/apidiff --check   # fails if the public API changed
```

### Changing the public API

The gate compares the working tree with the commit named in
`internal/apidiff/baseline.txt`. Any change to the exported API — a signature, a
struct field, a constant's value — fails the check, so it has to be looked at
and accepted on purpose:

```sh
git commit -am "the change"                    # the API change
go run ./internal/apidiff --accept  # record that commit
git commit -am "chore: accept the new baseline"
```

The baseline must name a commit that *contains* the change, so `--accept` runs
after the change is committed.

### Writing a test

The test files follow four rules:

1. **A test file is named after the source file it tests.** `store.go` →
   `store_test.go`. Every source file has one, and the pair is easy to find.
2. **When one source file covers several subjects, the tests are split by
   subject.** `store.go` covers the collections, the viewport and the store
   itself, so there are `collections_test.go`, `viewport_test.go` and
   `store_test.go`.
3. **A cross-cutting suite is named after what it is**: `fuzz_test.go`,
   `benchmark_test.go`, `soak_test.go`, `golden_test.go`, `quality_test.go`.
4. **The helpers two or more test files share live in `helpers_test.go`**, one
   per package. A helper only one file uses stays with it.

A test file stays under about six hundred lines. When one grows past that, it
is split by subject, not by number.

Every test file starts with a header naming what it covers, in the same style
as the source files:

```go
// store_test.go — the store: the change stream, the batching, the focus and the revision.
```

And, within a file:

- A test that needs a store lives in the `engine` package. A test that only
  needs the model lives in the `model` package.
- A test's name says what it checks: `TestTheFocusSkipsUnfocusableElements`,
  not `TestFocus2`.
- The comment above a test says which requirement it covers:
  `// TestTheChromeFocusReachesTheControls checks REQ-CHROME-012.`

### The requirements

`docs/requirements/` is the specification. Every requirement has an id
(`REQ-MODEL-014`), and the code cites the ids it implements. The map from
source file to requirement is in
[`docs/requirements/map.md`](docs/requirements/map.md).

When you change behaviour:

1. check the requirement that covers it, and change it if the behaviour
   changed on purpose;
2. cite the requirement in the code;
3. add or change the test that covers it;
4. regenerate the map: `go run ./internal/reqmap --write`.

## The documentation

| Document | What it is |
| --- | --- |
| [`docs/requirements/`](docs/requirements/) | What the library shall do, batch by batch. The specification. |
| [`docs/design/architecture.md`](docs/design/architecture.md) | How it is put together. |
| [`docs/design/api.md`](docs/design/api.md) | The public API, and why it looks like that. |
| [`docs/design/naming.md`](docs/design/naming.md) | The naming conventions, and the full identifier list. |
| [`docs/design/api-stability.md`](docs/design/api-stability.md) | What may change, and what may not. |
| [`docs/decisions/`](docs/decisions/) | The decisions that were expensive to reverse, and why. |
| [`docs/design/development.md`](docs/design/development.md) | The development loop: the commands, the gates and the hot reload. |

A decision that is expensive to reverse gets an ADR in `docs/decisions/`, and
the index in that directory's README is updated with it.

## Before you finish

```sh
gofmt -l . && go vet ./... && go test ./... && go run ./internal/apidiff --check
```

If the API gate fails because you changed the API on purpose, accept the
baseline as described above — do not weaken the gate.
