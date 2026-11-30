# Recording & visual regression — how it works

**Status:** Draft v0.1
**Requirements:** [batch 11](../requirements/11-recording-and-visual-testing.md)
**Decision:** [ADR-0013](../decisions/ADR-0013-recording-and-visual-regression.md)

This is the working guide: how to write a tape, how to run it, how to regenerate
the artefacts, and how the three testing tiers fit together.

---

## 1. The idea

A VHS tape is a **scripted terminal session**. It says: run this program, type
this, press these keys, wait until the screen says X.

Because it is a script, the same file can be used for two purposes:

- **Produce a GIF** for the documentation — the *primary* use.
- **Produce an `.ascii` transcript** that is committed and diffed in CI — the
  *regression* use.

Neither purpose compromises the other. A tape that is good enough to document is
usually good enough to test, provided it is written to be deterministic.

---

## 2. Layout

```
tapes/
├── _base.tape            # shared settings — every tape sources this
├── manifest.md           # feature area → tape → GIF → transcript
├── basic.tape            # the "hello graph" example
├── drag-node.tape        # dragging a node
├── connect.tape          # connecting two nodes
├── reconnect.tape        # re-attaching an edge
├── select.tape           # rubber-band and multi-selection
├── delete.tape           # deleting the selection
├── pan-zoom.tape         # panning and zooming the viewport
├── keyboard.tape         # focus cycling and arrow-key nudging
├── subflow.tape          # nested groups
├── resize.tape           # resizing a node
└── panels.tape           # background, controls and the standard panels

docs/assets/              # generated — committed
├── basic.gif
├── drag-node.gif
└── …

testdata/tapes/           # generated — committed
├── basic.ascii
├── drag-node.ascii
└�── …
```

`tapes/manifest.md` is the index. It records, for each feature area:

| Feature area | Tape | GIF | Transcript | Requirements |
| --- | --- | --- | --- | --- |
| Dragging a node | `drag-node.tape` | `drag-node.gif` | `drag-node.ascii` | REQ-INPUT-021, REQ-INPUT-022 |
| … | | | | |

CI checks that every row has a tape on disk.

---

## 3. The base tape

Everything inherits from `tapes/_base.tape`:

```elixir
# tapes/_base.tape
# Shared terminal configuration for every bubbleflow recording.

Output docs/assets/_placeholder.gif

Set Shell "bash"
Set FontSize 18
Set FontFamily "JetBrains Mono"
Set Theme "Catppuccin Frappe"
Set Columns 120
Set Rows 40
Set Padding 20
Set Margin 20
Set MarginFill "#1E1E2E"
Set BorderRadius 8
Set WindowBar Colorful
Set CursorBlink false
Set TypingSpeed 50ms
Set Framerate 30
```

Notes on the choices:

- **`Set Columns` / `Set Rows`, not `Set Width` / `Set Height`.** The library's
  coordinate system is cells. A cell-sized terminal is exactly reproducible; a
  pixel-sized one depends on the font metrics of whichever machine rendered it.
  120×40 matches the library's performance benchmark (REQ-QUAL-010).
- **`Set Theme`.** Colour is part of the interface. A recording whose colours
  depend on the viewer's terminal is not a reference.
- **`Set TypingSpeed 50ms`.** Fast enough to keep the GIF short, slow enough
  that a human can follow what was pressed.
- **`Set CursorBlink false`.** A blinking cursor makes every frame differ and
  breaks transcript reproducibility.

---

## 4. Writing a tape

A tape that demonstrates dragging a node might look like this:

```elixir
# tapes/drag-node.tape
# Demonstrates dragging a node and the live edge following it.

Output docs/assets/drag-node.gif
Output testdata/tapes/drag-node.ascii

Require go

Source _base.tape

Hide
Type "go run ./examples/workflow > /dev/null 2>&1 &"
Enter
Wait+Screen /Drag me/
Show

Sleep 500ms

# Select the node.
Type " "
Sleep 300ms

# Drag it to the right.
Type@100ms "              "
Sleep 500ms
```

The important parts:

| Rule | Why |
| --- | --- |
| `Output` for the GIF **and** the transcript | One tape, two artefacts. |
| `Require go` | Fail fast if the toolchain is missing. |
| `Source _base.tape` | One place for the terminal setup. |
| `Hide` / `Show` around the build | The recording opens on the application, not on `go build`. |
| `Wait+Screen /regex/` to synchronise | Never race a fixed sleep. |
| `Sleep` only for deliberate pauses | `Sleep` is for "let the user see this", not for "wait until ready". |

### Waiting is the hard part

`Sleep 2s` is a race: on a slow CI machine the recording catches a half-drawn
frame; on a fast laptop it wastes two seconds every run. `Wait` blocks until the
screen matches:

```elixir
Wait+Screen /Build succeeded/    # wait for any line on screen
Wait+Line />/                    # wait for a prompt on the last line
Wait@30s+Screen /Deploy/          # wait at most 30 s
```

Use `Wait+Screen` for application state and `Wait+Line` for shell prompts.

### Typing into a TUI

`Type` sends keystrokes. For a TUI under test, prefix each keystroke with a
`@delay` so the application has time to process it:

```elixir
Type@100ms "a"
Type@100ms "b"
```

`Set TypingSpeed` sets the default for the whole tape.

---

## 5. Regenerating

**The container is the canonical runner.** One `task tapes` command, whether you
are on a laptop or in CI:

```sh
task tapes
```

It runs each tape inside the official VHS image, which pins `vhs`, `ttyd` and
`ffmpeg` together. That matters: if a developer regenerated tapes with a
locally-installed `vhs` and CI used the container, the two could produce
different transcripts and the regression check would fail for environmental
reasons — which is worse than having no regression check at all.

The image is `ghcr.io/charmbracelet/vhs`:

```sh
docker run --rm -v "$PWD:/vhs" ghcr.io/charmbracelet/vhs tapes/basic.tape
```

### The Taskfile

We use [go-task](https://taskfile.dev) (`Taskfile.yaml`) rather than a Makefile:
it has proper dependencies, better output, and cross-platform support without
the shell portability caveats of `make`.

```yaml
# Taskfile.yaml
version: '3'

vars:
  VHS_IMAGE: ghcr.io/charmbracelet/vhs
  TAPE_DIR: tapes

tasks:
  tapes:
    desc: Record every tape (GIF + .ascii transcript)
    cmds:
      - |
        for tape in {{.TAPE_DIR}}/*.tape; do
          [ "$(basename "$tape")" = "_base.tape" ] && continue
          echo "==> $tape"
          docker run --rm -v "$PWD:/vhs" {{.VHS_IMAGE}} "$tape" || exit 1
        done
    sources:
      - "{{.TAPE_DIR}}/**/*.tape"
    generates:
      - "docs/assets/*.gif"
      - "testdata/tapes/*.ascii"

  tapes-local:
    desc: Record with a locally installed vhs (faster; may differ from CI)
    cmds:
      - |
        for tape in {{.TAPE_DIR}}/*.tape; do
          [ "$(basename "$tape")" = "_base.tape" ] && continue
          echo "==> $tape"
          vhs "$tape" || exit 1
        done

  check-tapes:
    desc: Fail if the manifest names a tape that does not exist
    cmds:
      - |
        status=0
        implemented=$(awk '/^## Implemented/{f=1;next} /^## /{f=0} f' {{.TAPE_DIR}}/manifest.md)
        for tape in $(echo "$implemented" | grep -o '`[a-z0-9-]*\.tape`' | tr -d '`' | sort -u); do
          if [ ! -f "{{.TAPE_DIR}}/$tape" ]; then
            echo "manifest names a missing tape: $tape"
            status=1
          fi
        done
        exit $status
```

`check-tapes` reads the tape names straight out of the **Implemented** section of
`manifest.md`, so the manifest stays the single source of truth and cannot drift
from the filesystem. The **Planned** section is the checklist for features that
do not exist yet; a row moves up to *Implemented* when its tape lands, and CI
holds you to it from then on.

### The local escape hatch

`task tapes-local` uses a `vhs` on your `PATH` — faster, since there is no
container to start, and useful while iterating on a single tape. But a
transcript regenerated this way may differ from CI's. **Only `task tapes` (the
container) may be used to produce a transcript that is committed.**

```sh
brew install vhs ttyd ffmpeg   # only for tapes-local
```

The task must fail loudly if the runner is missing, rather than producing a
half-updated `docs/assets/`.

---

## 6. The three testing tiers

```
┌─────────────────────────────────────────────────────────┐
│  Tier 3 — VHS tapes                                      │
│  Drive the real binary. Output: .ascii transcript.       │
│  Catches: "the app behaves differently end to end".      │
│  Cost: seconds. Needs ttyd + ffmpeg.                     │
└─────────────────────────────────────────────────────────┘
┌─────────────────────────────────────────────────────────┐
│  Tier 2 — x/vttest snapshot tests                        │
│  Drive the app in a PTY. Assert on the cell grid.       │
│  Catches: "this exact cell is wrong".                    │
│  Cost: ~1 s per case. Hermetic.                          │
└─────────────────────────────────────────────────────────┘
┌─────────────────────────────────────────────────────────┐
│  Tier 1 — unit tests + x/exp/golden                     │
│  Assert on functions and render passes.                 │
│  Catches: "this function is wrong".                      │
│  Cost: milliseconds.                                     │
└─────────────────────────────────────────────────────────┘
```

### Tier 2 in practice

`charm.land/x/vttest` gives us a real pseudo-terminal and a VT emulator, so we
can assert on what is *actually on screen*:

```go
func TestDragNodeMovesIt(t *testing.T) {
    term, err := vttest.NewTerminal(t, 120, 40)
    require.NoError(t, err)

    cmd := exec.Command("go", "run", "./examples/workflow")
    cmd.Stdin, cmd.Stdout, cmd.Stderr = term.Stdin(), term.Stdout(), term.Stderr()
    require.NoError(t, cmd.Start())

    // Drive the app, then snapshot the screen.
    require.NoError(t, term.Send("\x1b[C"))   // right arrow
    time.Sleep(200 * time.Millisecond)

    snap := term.Snapshot()
    golden.RequireEqual(t, mustMarshal(t, snap))
}
```

The snapshot is JSON: every cell's content, style and link, plus the cursor
position, the alt-screen flag and the terminal modes. When it fails, the test
helper writes `testdata/failures/<name>.png` via `term.Image()` so a human can
see what happened.

**Cell-level, not pixel-level.** A pixel diff would break whenever the font
changes and would tell you "something is different" rather than "cell (10, 5)
should be `┐` but is `─`".

### Tier 2 vs Tier 3

Tier 2 asserts on *states*; tier 3 asserts on *journeys*.

| | Tier 2 (snapshots) | Tier 3 (tapes) |
| --- | --- | --- |
| "The node moved 3 cells right" | ✅ exact | ➖ approximate |
| "Dragging a node feels right" | ➖ no | ✅ yes |
| Speed | ~1 s | seconds |
| Needs `ttyd`/`ffmpeg` | No | Yes |
| Diff quality | Cell-exact | Transcript-level |

Both are required: a transcript diff that says "something changed" is much more
useful when you can also see *which cell* changed.

---

## 7. CI

CI uses **the same container as `task tapes`** — one runner, one set of pinned
tools, identical output on a laptop and on a runner.

```yaml
# .github/workflows/tapes.yml
name: tapes
on: [push, pull_request]

jobs:
  tapes:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: '1.27' }
      - uses: arduino/setup-task@v2
        with: { version: 3.x }

      - name: Check every feature has a tape
        run: task check-tapes

      - name: Record tapes
        run: task tapes

      - name: Diff transcripts
        run: |
          if ! git diff --exit-code testdata/tapes/; then
            echo "::error::Recording transcripts changed — review the diff and commit the regenerated transcripts."
            exit 1
          fi
```

Two checks:

1. **Coverage** — `task check-tapes` fails if the manifest names a tape that does
   not exist (REQ-REC-010).
2. **Regression** — the transcripts are regenerated and diffed; a difference
   fails the build with the diff attached (REQ-REC-021).

The `ghcr.io/charmbracelet/vhs` container is used rather than
`charmbracelet/vhs-action` because it pins the whole toolchain — `vhs`,
`ttyd` *and* `ffmpeg` — and because the same command runs locally and in CI.
The Action is an acceptable alternative if the repository prefers to avoid
Docker in CI; it would need to be configured to produce the same `.ascii`
outputs.

---

## 8. Reviewing a transcript change

A changed transcript is a **signal**, not noise. Before accepting it, ask:

1. Did the change alter the *content* of the screen? → a real regression.
2. Did it alter only the *styling*? → a theme or colour-profile change.
3. Did it alter the number of lines or the cursor position? → a layout change.

The diff is the artefact; the GIF shows the same change as a human sees it.

---

## 9. Troubleshooting

| Symptom | Cause | Fix |
| --- | --- | --- |
| The recording is empty | `Hide` without `Show` | Balance them. |
| The recording catches a half-drawn frame | A `Sleep` used to wait for readiness | Use `Wait+Screen /regex/`. |
| The GIF differs between machines | Pixel-sized terminal, or no fixed theme | Use `Set Columns`/`Set Rows` and `Set Theme`. |
| The transcript differs between runs | Something time-dependent is on screen | Suppress timestamps; wait on state, not time. |
| `vhs` fails immediately | `ttyd` or `ffmpeg` missing | Install both, or use the container. |
| The app never appears | The build failed | Check the build step outside `Hide`, or `Wait` on an error string. |

---

## 10. Scope

- Recording is required for **user-visible features**. Internal utilities do not
  need a tape; the manifest records why.
- We do not record audio, and we do not record mouse interactions — the library's
  primary input is the keyboard, and mouse gestures are covered by tier 1 and 2.
- We do not publish recordings to `vhs.charm.sh`; they live in the repository.
