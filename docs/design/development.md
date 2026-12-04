# 08 — The development loop

**Status:** Agreed v1.0

This document describes how the library is worked on: what each command does,
and why the loop is shaped the way it is.

The requirements live in [`../requirements/`](../requirements/); the shape of
the code lives in [`architecture.md`](architecture.md).

---

## 1. The commands

Everything is driven by [Task](https://taskfile.dev). There is no Makefile:
Task reads the YAML, and the tasks below are the ones that matter.

```sh
task build            # build every package
task test             # run the tests
task test-race        # run the tests with the race detector
task lint             # gofmt, go vet and staticcheck
task coverage         # the coverage of the whole module
task check-coverage   # fail if the core packages are below the floor
task bench            # the benchmarks
task tidy             # tidy go.mod
```

The recording tasks are separate, because they need Docker:

```sh
task tapes              # record every tape (GIF + .ascii transcript)
task check-tapes        # fail if the manifest and the tapes directory disagree
task check-snapshots    # fail if a tape has no screen snapshot, or runs too long
task check-transcripts  # record, and compare the transcripts with the committed ones
task check-recordings   # fail if a recording is not committed
task check-recordings-page # fail if the recordings page is out of date
```

See [`recording.md`](recording.md) for the recording pipeline, and
[`../recordings.md`](../recordings.md) for the recordings themselves.

---

## 2. The hot reload

Editing a Bubble Tea program means restarting it: the program owns the
terminal, and there is no way to swap the code underneath it. That makes the
edit-build-run loop slow, and it makes the library feel harder to work on
than it is.

`task dev` runs the demo editor under
[air](https://github.com/air-verse/air), which rebuilds the editor on every
save and starts it again in the same terminal:

```sh
task dev          # rebuild and run, in this terminal
task dev:watch    # rebuild only; run the editor in another terminal
task dev:run      # run the built editor, in a second terminal
```

`task dev:watch` is the comfortable one: it only rebuilds, and prints the
version of the new binary so that a broken build is obvious. The editor is
then started by hand in a second terminal with `task dev:run`.

The editor is left with `q` or `ctrl+c`. Both are ordinary key bindings
(`KeyMap.Quit`), so the editor can always be left from the keyboard — see
[REQ-KEYS-014](../requirements/05-interaction.md). A rebuild is a restart:
the editor comes back with the graph it started with, not with the one that
was on the screen.

### 2.1 Why `ttyrun` exists

Air starts the program it runs in a process group of its own, and that group
is in the **background** of the terminal: the terminal belongs to whoever
started air. The kernel stops a process that reads the terminal from a
background process group, with `SIGTTIN`, and the program never sees a key.

`internal/ttyrun` takes the foreground of the terminal for its own process
group before it starts the program, hands the terminal to the program as its
standard input, output and error, and gives the foreground back when the
program ends:

```sh
ttyrun <program> [args...]
```

It is a development tool. It is not part of the library, and the library does
not depend on it: a program run from a shell — or from a terminal
multiplexer — is already in the foreground and needs none of this. The
package is `internal`, so it cannot be imported by accident.

Two details matter:

- **The foreground is given back.** The program is killed on every rebuild,
  and a killed program leaves the terminal in the alternate screen, in raw
  mode, with the cursor hidden. `ttyrun` puts the terminal back before it
  starts the next one.
- **The signals are handled.** `SIGINT` and `SIGTERM` are caught, so that
  `ttyrun` — and not the program — decides when the terminal comes back. The
  program still sees the default disposition of `SIGINT`, because a Go signal
  handler is reset to the default in the child.

The foreground handling is a Unix thing: on other platforms `ttyrun` runs the
program with the terminal it inherited, which is what a program run from a
shell needs anyway.

---

## 3. The gates

Four gates stand between a commit and the repository, and CI runs all four.

| Gate | What it checks | How |
| --- | --- | --- |
| **The build** | Every package compiles. | `go build ./...` |
| **The tests** | The behaviour matches the requirements. | `go test ./...`, `go test -race ./...` |
| **The coverage** | `model`, `engine` and `render` are at least 80 % covered (REQ-QUAL-025). | `task check-coverage` |
| **The API** | The exported API has not changed without the baseline being updated (REQ-QUAL-060). | `go run ./internal/apidiff --check` |

The API gate is the unusual one. It compares the working tree with a
**committed baseline**, so:

- the baseline commit must be in the history — do not squash-merge;
- an intentional change is accepted in two steps:

  ```sh
  git commit -am "the change"              # the API change
  go run ./internal/apidiff --accept       # record that commit
  git commit -am "chore: accept the new baseline"
  ```

---

## 4. The conventions

The rules that a change has to follow are in [`../../AGENTS.md`](../../AGENTS.md).
The two that surprise people most:

1. **Every exported identifier has a doc comment**, and every requirement the
   code implements is cited by its `REQ-…` id in the comment above it. The
   citation is what makes the specification and the code checkable against
   each other.
2. **The map is generated.** After a change that cites a requirement, run

   ```sh
   go run ./internal/reqmap --write
   ```

   and commit `docs/requirements/map.md` with it. CI does not check that the
   map is current — it is a reviewer's job — but a stale map is a lie.
