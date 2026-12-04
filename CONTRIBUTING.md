# Contributing to bubbleflow

Thank you for wanting to contribute. This document is the short version: what
the project is, how to work on it, and what a pull request is expected to
look like.

The rules that a change has to follow live in
[`AGENTS.md`](AGENTS.md) and in the [requirements](docs/requirements/). The
longer story is in [`docs/`](docs/README.md).

## What the project is

`bubbleflow` is a Go library for building node-based editors, workflow editors
and diagrams inside the terminal. It is modelled on
[Svelte Flow](https://svelteflow.dev) and built on the
[Charm](https://charm.sh) ecosystem.

There are five public packages:

| Package | What it is |
| --- | --- |
| [`model`](model) | The graph model and its geometry. Values, no state, no clock. |
| [`engine`](engine) | The store and the interaction machine. The only mutable thing. |
| [`render`](render) | The renderer: a snapshot becomes a cell buffer. |
| [`panels`](panels) | The standard chrome panels: the help bar, the inspector, the palette. |
| [`tea`](tea) | The Bubble Tea adapter. |

The dependency runs one way: `model` never imports `engine`, and `engine`
never imports `render`.

## Getting set up

You need Go 1.27 or newer.

```sh
git clone git@github.com:ben-coeppicus/bubbleflow.git
cd bubbleflow
go build ./...
go test ./...
```

The project uses [Task](https://taskfile.dev) for its scripts:

```sh
task build      # build every package
task test       # run the tests
task lint       # gofmt, go vet and staticcheck
task tapes      # record every tape (needs Docker)
```

`task dev` runs the demo editor with hot reload — see
[`docs/design/development.md`](docs/design/development.md).

## Making a change

### 1. Cite the requirement

Every requirement has an id (`REQ-MODEL-014`), and every requirement the code
implements is cited by its id in the comment above the code that implements
it. A change that implements a requirement cites it; a change that does not
cite one is either a change of behaviour — in which case the requirement is
changed too — or a change that the specification never asked for.

The map from source file to requirement is generated:

```sh
go run ./internal/reqmap --write
```

Commit `docs/requirements/map.md` with the change that moved it.

### 2. Write the test

A test file is named after the source file it tests (`store.go` →
`store_test.go`), and a test's name says what it checks
(`TestTheFocusSkipsUnfocusableElements`). The comment above a test says which
requirement it covers.

### 3. Run the gates

```sh
gofmt -l . && go vet ./... && go test ./... && go run ./internal/apidiff --check
```

The last one is the API gate: it compares the exported API of `model`,
`engine` and `render` with a committed baseline, and fails if it changed.
Most changes do not change it. If yours does, that is deliberate, and the
baseline is updated in two steps:

```sh
git commit -am "the change"                # the API change
go run ./internal/apidiff --accept         # record that commit
git commit -am "chore: accept the new baseline"
```

**Do not squash-merge.** The gate compares the working tree with a *commit*,
so the baseline commit has to be in the history. A rebase or a merge commit is
fine; a squash is not.

### 4. Write the commit message

The history uses [Conventional Commits](https://www.conventionalcommits.org/):

```
feat: the pointer moves the focus, and the chrome sizes itself
fix: the most specific key binding wins
docs: the README, and how the recordings are made
refactor: split the core package into model and engine
test: give every source file a test file of the same name
chore: accept the API baseline after the split
```

## What a pull request should have

- **One thing.** A change that fixes three bugs is three pull requests.
- **A test.** A change that alters behaviour without a test is not finished.
- **The requirement cited**, or the requirement changed, if the behaviour
  changed on purpose.
- **The map regenerated**, if the citations moved.
- **A note in the pull request** about anything a reviewer cannot see from
  the diff — a design decision, a trade-off, a thing that was tried and
  rejected.

## Reporting a bug

Open an issue. The [bug report template](.github/ISSUE_TEMPLATE/bug_report.yml)
asks for the version, the terminal and the steps — all three matter, because
"it does not work" is usually a specific terminal doing a specific thing.

If you can reproduce it in a headless engine test, that is the most useful
report of all: the engine takes synthetic pointer and key events, so a bug
there can be written down as a test.

## Asking for a feature

Open an issue that says what the feature is *for*. The project has an
explicit list of non-goals in
[`docs/requirements/10-out-of-scope.md`](docs/requirements/10-out-of-scope.md),
and a feature that is in that list will not be taken, so it is worth reading
first.

## The code of conduct

[`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md) applies in every space the project
uses, and reporting is welcome.

## Security

Do not open a public issue for a vulnerability. See
[`SECURITY.md`](SECURITY.md).

## Licence

Contributions are accepted under the [MIT licence](LICENSE). By contributing,
you agree that your contribution is licensed under it.
