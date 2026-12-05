# Recording & visual regression — how it works

**Status:** Agreed v1.0
**Requirements:** [batch 11](../requirements/11-recording-and-visual-testing.md)
**Decision:** [ADR-0013](../decisions/ADR-0014-recording-and-visual-regression.md)

This is the working guide: how to write a tape, how to run it, how to regenerate
the artefacts, and how the three testing tiers fit together.

---

## 1. The idea

A VHS tape is a **scripted terminal session**. It says: run this program, type
this, press these keys, wait until the screen says X.

Because it is a script, the same file can be used for two purposes:

- **Produce a GIF** for the documentation — the *primary* use.
- **Produce an `.ascii` transcript** that is committed and diffed against a
  fresh recording — the *regression* use.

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

# An empty prompt keeps the shell noise out of the transcripts.
#
# This has to come *after* every `Set`: VHS ignores a `Set` directive that
# appears after another command.
Env PS1 ""

# The pty the application draws on is pinned to the same size.
Hide
Type "stty cols 120 rows 40"
Enter
```

There is deliberately **no `Output` in the base tape**. Every tape declares its
own two outputs, so the base holds settings only.

A tape sources it with a path **relative to the repository root**:

```elixir
Source tapes/_base.tape
```

VHS resolves a `Source` path against the working directory, and its parser
requires the path to contain a slash — `Source _base.tape` is rejected with
*"Expected path after Source"*. The recording runner starts in the repository
root (`vhs tapes/basic.tape`, or the container with the repository mounted at
`/vhs`), so `tapes/_base.tape` is the path that works in both.

Notes on the choices:

- **`Set Columns` / `Set Rows`, not `Set Width` / `Set Height`.** The library's
  coordinate system is cells. A cell-sized terminal is exactly reproducible; a
  pixel-sized one depends on the font metrics of whichever machine rendered it.
  120×40 matches the library's performance benchmark (REQ-QUAL-010).
- **`Type "stty cols 120 rows 40"`.** `Set Columns` sizes the *recorder*: it
  tells the headless browser how large the viewport is, and the browser reports
  the grid it fitted into it. The pty the shell — and with it the application —
  runs on is a different thing, and it can be a column narrower than the grid
  the recorder asked for. The canvas the application draws on is that pty's
  width, and the zoom anchors at the centre of the canvas, so a column moves
  every node in a zoomed frame and the recording stops matching the committed
  transcript. The `stty` command pins the pty to the size the tape asked for,
  before the application starts (REQ-REC-005).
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
# Demonstrates moving a node and the live edge following it.

Output docs/assets/drag-node.gif
Output testdata/tapes/drag-node.ascii

Require showcase

Source tapes/_base.tape

# Start the application while the recording is still hidden, and wait for it
# to draw.
Hide
Type "clear"
Enter
Type "showcase -scene drag"
Enter
Wait+Screen /Drag me/
Show

# Focus the node.
Tab
Sleep 300ms

# Move it four cells to the right.
Right 4
Sleep 1s
```

The important parts:

| Rule | Why |
| --- | --- |
| `Output` for the GIF **and** the transcript | One tape, two artefacts. |
| `Require showcase` | Fail fast if the binary has not been built. |
| `Source tapes/_base.tape` | One place for the terminal setup. |
| `Hide` / `Show` around the setup | The recording opens on the application, not on a build. |
| `Wait+Screen /regex/` to synchronise | Never race a fixed sleep. |
| `Sleep` only for deliberate pauses | `Sleep` is for "let the user see this", not for "wait until ready". |

### Start the application before you start recording

The recording only begins **after** the application has drawn. That is what
makes the transcript reproducible (REQ-REC-011).

VHS samples the screen at a fixed rate, and a `.ascii` transcript holds
*every* frame of the session, separated by a rule. If the application is
started after `Show`, the first frames are blank and the number of blank
frames depends on how quickly the application starts — so two runs of the
same tape produce transcripts that differ by a few lines.

Starting the application while hidden, and waiting for it with
`Wait+Screen`, means the recording begins on a settled screen. Two runs then
produce byte-identical transcripts.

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
  TAPE_BIN: .tapes/bin
  TAPE_CONTAINER_BIN: .tapes/container-bin
  CONTAINER_PATH: /vhs/.tapes/container-bin:/usr/local/bin:/usr/bin:/bin:/usr/local/sbin:/usr/sbin:/sbin

tasks:
  tapes-build:
    desc: Build the binaries the tapes run
    cmds:
      - mkdir -p {{.TAPE_BIN}} {{.TAPE_CONTAINER_BIN}}
      - go build -o {{.TAPE_BIN}}/showcase ./examples/showcase
      - |
        # The container runs Linux, so it needs a Linux binary even when the
        # host is not Linux.
        CGO_ENABLED=0 GOOS=linux GOARCH=$goarch go build \
          -o {{.TAPE_CONTAINER_BIN}}/showcase ./examples/showcase

  tapes:
    desc: Record every tape (GIF + .ascii transcript)
    deps: [tapes-build]
    cmds:
      - |
        for tape in {{.TAPE_DIR}}/*.tape; do
          [ "$(basename "$tape")" = "_base.tape" ] && continue
          echo "==> $tape"
          docker run --rm \
            -v "$PWD:/vhs" \
            -e PATH="{{.CONTAINER_PATH}}" \
            {{.VHS_IMAGE}} "$tape" || exit 1
        done

  tapes-local:
    desc: Record with a locally installed vhs (faster; may differ from CI)
    deps: [tapes-build]
    cmds:
      - |
        for tape in {{.TAPE_DIR}}/*.tape; do
          [ "$(basename "$tape")" = "_base.tape" ] && continue
          echo "==> $tape"
          PATH="$PWD/{{.TAPE_BIN}}:$PATH" vhs "$tape" || exit 1
        done

  check-tapes:
    desc: Fail if the manifest and the tapes directory disagree
    cmds:
      - |
        status=0
        named=$(awk '/^## (Implemented|Written)/{f=1;next} /^## /{f=0} f' {{.TAPE_DIR}}/manifest.md \
          | grep -o '`[a-z0-9-]*\.tape`' | tr -d '`' | sort -u)
        for tape in $named; do
          if [ ! -f "{{.TAPE_DIR}}/$tape" ]; then
            echo "manifest names a missing tape: $tape"
            status=1
          fi
        done
        for tape in {{.TAPE_DIR}}/*.tape; do
          name=$(basename "$tape")
          [ "$name" = "_base.tape" ] && continue
          if ! echo "$named" | grep -qx "$name"; then
            echo "tape is not in the manifest: $name"
            status=1
          fi
        done
        exit $status
```

`check-tapes` reads the tape names straight out of the **Implemented** and
**Written** sections of `manifest.md`, so the manifest stays the single source
of truth and cannot drift from the filesystem. The check runs in both
directions: a manifest row without a tape fails, and a tape without a
manifest row fails too.

### The GIF is not a golden file; the transcript is

The `.ascii` transcript is reproducible: two runs of the same tape in the
container produce byte-identical files, once the frames are normalised. The
**GIF is not** — it is a video, and how many frames the recorder caught, and
when, depends on the clock. Two runs of the same tape produce two GIFs that
show the same thing and differ in their bytes.

So the **transcripts** are the golden files, and the GIFs are committed as they
are last recorded. `task check-recordings` checks that every tape in the
manifest has its recording committed; it does not compare the GIFs byte for
byte.

### A tape that cannot be reproduced is documentation only

An animated edge moves because of the clock, so its recording cannot be
reproduced: the GIF differs from run to run, and the transcript differs in the
number of frames it caught. REQ-REC-020 allows a tape with no golden
transcript, and the manifest marks it with `—` in the transcript column. The
animated tape is the only one.

### The container needs a Linux binary

The container runs Linux, so the binary it executes has to be a Linux binary —
even when the host is a Mac. `task tapes-build` therefore builds **two**
binaries: `.tapes/bin/showcase` for the host, which `task tapes-local` runs,
and `.tapes/container-bin/showcase` for the container, cross-compiled for the
container's architecture. Without the cross-build the container fails with
`Exec format error`, which looks like a broken tape rather than a broken
build.

### The recordings page is generated

`docs/recordings.md` pairs every GIF with its transcript, so that the
documentation works without seeing a frame. It is generated:

```sh
task recordings              # write the page
task check-recordings-page   # fail if it is out of date
```

The order and the titles come from the manifest, which is the index of what is
recorded; the prose comes from the generator.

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

## 5a. What VHS actually does

The things that are not in VHS's documentation, and that cost an afternoon to
learn.

### `Set` directives have to come first

VHS ignores a `Set` directive that appears after another command, and says so:

```
WARN: 'Set Framerate 30' has been ignored. Move the directive to the top of the file.
```

The warning is easy to miss and the effect is silent: the recording is made
with the default font size, the default theme and the default terminal size,
and nothing looks wrong — it just is not what the tape says.

The base tape therefore holds **only** `Set` directives, and anything else
comes after them:

```elixir
Set Shell "bash"
Set FontSize 18
Set Theme "Catppuccin Frappe"
Set Columns 120
Set Rows 40
# …

# This has to come *after* every `Set`.
Env PS1 ""
```

`Env` is how the shell's prompt is silenced, which keeps the shell noise out
of the transcripts. It is the last line of the base tape for exactly that
reason.

### Paths need a slash, and are relative to the working directory

`Source _base.tape` is **rejected by the parser** — it reports
`Invalid command: base.tape`. A `Source` path has to contain a slash, and it is
resolved against the directory the recorder was started in, which is the
repository root. So the convention is `Source tapes/_base.tape`.

`Output` paths behave the same way: `Output docs/assets/basic.gif` is fine,
`Output basic.gif` is fine, but a path that VHS cannot make sense of is
reported as `Invalid command: <last segment>`.

### The `.ascii` transcript is the whole session, not one screen

The transcript is the terminal's entire scrollback, with the frames separated by
a line of `─`. It is **not** the final screen.

Each cell is written as **two characters**, so a 120-column terminal gives
240-character lines — the separator line is a good way to check that the
terminal really is the size the tape asked for.

Two consequences:

- Anything the shell printed — the prompt, an echoed command — is in it. That
  noise is why the tapes set `Env PS1 ""`: with an empty prompt the transcript
  holds the graph and nothing else.
- The graph appears as many times as the program redrew it. That is fine for a
  regression check, which is what the transcript is for.

### The alternate screen is restored when the program exits

A Bubble Tea program that uses the alternate screen hands the terminal back when
it exits, so a transcript taken afterwards holds the *normal* screen — the shell
prompt, and no graph.

This is why the tapes start the application while the recording is still hidden
and only begin capturing once the application has drawn:

```
Hide
Type "clear"
Enter
Type "showcase -scene basic"
Enter
Wait+Screen /Hello/
Show
```

The application is up and settled before the first frame is captured.

### The official image has no Go toolchain

The `ghcr.io/charmbracelet/vhs` image carries `vhs`, `ttyd` and `ffmpeg`, but no
Go. So the binaries the tapes run are built on the host and mounted into the
container:

```sh
task tapes-build   # builds .tapes/bin/showcase and .tapes/container-bin/showcase
task tapes         # records every tape in the container
```

The container's copy is cross-compiled for Linux, because the container is
Linux even when the host is not.

A tape then `Require`s the binary it runs, which fails fast with a clear message
when the binary has not been built.

### Synchronisation is by condition

`Wait+Screen /Hello/` blocks until the word appears on the screen. This is what
makes a recording the same on a fast machine and a slow one, and it is why the
tapes never use `Sleep` to wait for the application to start.

### The frame count varies, so the transcripts are normalised

How many times an identical frame appears in a transcript depends on how long
the program was on screen and on where the recorder's sampling happened to land.
Two runs of the same tape show the same thing and record a different number of
repeated frames.

So the transcripts are normalised before they are compared: the ANSI sequences
are stripped, the trailing spaces on each line are removed, empty frames are
dropped, and consecutive identical frames collapse into one
([internal/transcript](../../internal/transcript/transcript.go)).

`task check-transcripts` records every tape and compares the normalised
transcripts with the committed ones. It runs where the recording is made, not
in CI: the pty the application runs on is a column narrower in CI than the
grid the recorder asked for, and the zoom anchor — and with it every zoomed
frame — depends on the pty's width. A transcript that captured **nothing** is a
failure in its own right — it means the application never drew, or the recorder
missed it, and that is worth knowing about even when the content happens to
match.

The committed `.ascii` files are the raw recordings; the normalisation only
applies to the comparison.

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

      - name: Upload the recordings
        if: always()
        uses: actions/upload-artifact@v7
        with:
          name: tapes
          path: testdata/tapes/*.ascii
```

Two checks:

1. **Coverage** — `task check-tapes` fails if the manifest names a tape that does
   not exist (REQ-REC-010).
2. **Regression** — the transcripts are the golden files, and
   `task check-transcripts` re-records every tape and fails when a normalised
   transcript differs from the committed one (REQ-REC-021). That comparison
   runs **where the recording is made**, not in CI: the pty the application
   runs on is a column narrower in CI than the grid the recorder asked for,
   and the zoom anchor — and with it every zoomed frame — depends on the pty's
   width. A check that fails for a reason that has nothing to do with the
   library is worse than no check at all. CI records the tapes and uploads
   them, so a reviewer can pull the recording and compare it themselves.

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
