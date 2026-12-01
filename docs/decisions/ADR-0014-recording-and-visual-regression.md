# ADR-0014 — Recording and visual regression strategy

- **Status:** Accepted
- **Date:** 2026-11-30
- **Deciders:** ben-coeppicus

## Context

A node-graph editor is *visual*. Describing "drag the node and the edge follows"
in prose is a worse reference than showing it, and it is a much worse
regression test — a prose assertion cannot say whether the edge followed.

The user's requirement: **every feature must be tested, and recorded via
Charm's VHS — both to provide references in the documentation (the primary use)
and to enable regression testing.**

The Charm ecosystem has the pieces:

| Tool | What it gives us |
| --- | --- |
| `charmbracelet/vhs` | Scripted terminal sessions → GIF, MP4, or **`.ascii` transcripts** |
| `charmbracelet/x/vttest` | A real PTY + VT emulator with **cell-level JSON snapshots** and PNG rendering |
| `charmbracelet/x/exp/golden` | Golden-file assertions for unit tests |
| `charmbracelet/x/exp/teatest/v2` | Driving a Bubble Tea program in tests |
| `charmbracelet/x/vt` | A VT emulator without a PTY |

VHS's own documentation describes exactly the dual use we want: *"VHS can also be
used for integration testing. Use the `.txt` or `.ascii` output to generate golden
files. Store these files in a git repository to ensure there are no diffs
between runs of the tape file."*

## Decision

### Three tiers, each with a distinct job

| Tier | Tool | Asserts on | Job |
| --- | --- | --- | --- |
| 1 | `go test` + `x/exp/golden` | functions, render passes | "this function is wrong" |
| 2 | `x/vttest` snapshots | **the cell grid** | "this exact cell is wrong" |
| 3 | VHS tapes | the **transcript** of a real session | "the app behaves differently end to end" |

### One tape per feature area, doing double duty

Every feature area has a `.tape` under `tapes/` that declares **two** outputs:

```elixir
Output docs/assets/drag-node.gif
Output testdata/tapes/drag-node.ascii
```

The GIF is the documentation. The `.ascii` transcript is committed and diffed in
CI. One script, two artefacts, no drift between them.

### Determinism is a requirement, not a hope

Tapes must be reproducible, so:

- the terminal size is fixed in **cells** (`Set Columns`/`Set Rows`), not pixels,
  so the recording does not depend on the font metrics of the rendering machine;
- the theme is fixed (`Set Theme`);
- synchronisation is by **condition** (`Wait+Screen /regex/`), never by a fixed
  `Sleep` — a sleep is a race that produces flaky transcripts and flaky CI;
- setup is hidden (`Hide`/`Show`);
- the cursor does not blink.

### The manifest enforces coverage

`tapes/manifest.md` maps feature areas → tape → GIF → transcript → requirements.
CI fails if a manifest row has no tape on disk. Without this, "every feature is
recorded" decays the first time someone adds a feature and forgets.

### One runner, everywhere

Tapes are recorded with the official `ghcr.io/charmbracelet/vhs` container —
locally and in CI alike.

**Rationale.** The container pins `vhs`, `ttyd` *and* `ffmpeg` together. If a
developer regenerated transcripts with a brew-installed `vhs` and CI used the
container, the two could differ, and the regression check would fail for
environmental reasons. A regression test that fails spuriously is worse than no
regression test, because it trains people to re-run until it goes green.

`task tapes` is therefore the only way to produce a committed transcript. A
`task tapes-local` escape hatch exists for fast iteration while writing a tape,
but it is documented as unsuitable for producing committed artefacts.

`charmbracelet/vhs-action` remains an acceptable alternative if the repository
prefers to avoid Docker in CI, provided it produces identical `.ascii` outputs.

### `x/vttest` is the fine-grained regression tool

VHS transcripts are good at catching "something changed" but bad at saying
*where*. `x/vttest` gives us a real PTY, drives the app with synthetic input,
and snapshots the emulator's cell grid as JSON — content, style and link per
cell, plus the cursor and the alt-screen flag.

We assert on **cells, not pixels**. A pixel diff breaks on a font change and
tells you nothing useful. A cell assertion says: cell (10, 5) should be `┐` and
is `─`.

`vttest.Terminal.Image()` is still used, but only to write a PNG on failure so a
human can see what went wrong.

### Tier 2 and tier 3 cover different ground

Tier 2 asserts on **states** ("the node is now 3 cells to the right"). Tier 3
asserts on **journeys** ("I dragged a node onto another and a connection
appeared"). A user does not experience a state; they experience a journey. Both
are required, and the transcript diff is far more actionable when the cell-level
snapshot tells you which cell moved.

### The transcript is the session, not the screen

VHS's `.ascii` output is the terminal's entire scrollback, with the frames
separated by a line of `─`. It is not the final screen.

Two things follow, and both shape the tapes:

- The shell's prompt and any echoed command are in the transcript, so the tapes
  set `Env PS1 ""`. With an empty prompt the transcript holds the graph and
  nothing else, and two runs of the same tape produce byte-identical files.
- The alternate screen is restored when the program exits, so a transcript taken
  after the program has gone holds the shell prompt and no graph. The tapes
  therefore start the application while the recording is still hidden, and only
  begin capturing once the application has drawn:

  ```
  Hide
  Type "clear"
  Enter
  Type "showcase -scene basic"
  Enter
  Wait+Screen /Hello/
  Show
  ```

### The container has no Go toolchain

The `ghcr.io/charmbracelet/vhs` image carries `vhs`, `ttyd` and `ffmpeg`, but no
Go. The binaries the tapes run are built on the host (`task tapes-build`) and
mounted into the container, and each tape `Require`s the binary it runs, so a
missing binary fails fast with a clear message.

### The frame count varies, so the transcripts are normalised

How many times an identical frame appears in a transcript depends on how long the
program was on screen and on where the recorder's sampling happened to land. Two
runs of the same tape show the same thing and record a different number of
repeated frames — and a prompt that is partially overwritten differs too
(`/tmp/>` one time, `/tm> ` the next), which is why the tapes set an empty
prompt.

The transcripts are therefore normalised before they are compared: the ANSI
sequences are stripped, the trailing spaces on each line are removed, empty frames
are dropped, and consecutive identical frames collapse into one.

A transcript that captured **nothing** is a failure in its own right. It means
the application never drew, or the recorder missed it, and that is worth knowing
about even when the content happens to match.

The committed `.ascii` files stay the raw recordings; the normalisation only
applies to the comparison.

## Consequences

- Every user-visible feature needs a tape and a manifest row. That is real
  work per feature — accepted, because the tape is simultaneously the
  documentation, the demo and an end-to-end test.
- CI needs `ttyd` and `ffmpeg`, or the official VHS container. We use the
  container to pin the toolchain.
- The recordings live in the repository; we do not publish them to
  `vhs.charm.sh`.
- `docs/assets/` and `testdata/tapes/` contain generated files that are
  committed. They are the documentation and the golden files, not build output.
- A transcript change must be reviewed like any other golden-file change
  (REQ-REC-022). An auto-accepting golden test catches nothing.
- The library gains a dependency on `x/vttest` — **test-only**, so it does not
  reach consumers.

## Dependencies added

| Module | Scope | For |
| --- | --- | --- |
| `charm.land/x/vttest` | test only | PTY + VT emulator, cell-level snapshots, PNG on failure |
| `charmbracelet/vhs` | tooling | Recording tapes → GIF and `.ascii` transcripts |
| `charmbracelet/x/exp/golden` | test only | Golden-file assertions (ADR-0008) |

## What this means for the requirements

Batch 11 ([`../requirements/11-recording-and-visual-testing.md`](../requirements/11-recording-and-visual-testing.md))
specifies the above as testable requirements: REQ-REC-001…012 (recording),
REQ-REC-020…024 (regression via tapes), REQ-REC-030…033 (screen snapshots),
REQ-REC-040…042 (documentation use).
