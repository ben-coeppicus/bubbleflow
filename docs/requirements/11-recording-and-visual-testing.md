# Batch 11 — Recordings & visual regression testing

**Status:** Agreed v1.0
**Area:** `REC` (recording), extending `QUAL`
**Depends on:** ADR-0008 (testing stack), ADR-0013 (recording strategy)

Every feature we ship must be **demonstrable** and **verifiable**. This batch
specifies both: a VHS tape per feature area, used for documentation *and* for
end-to-end regression testing.

---

## 1. The three tiers

We deliberately do not rely on one mechanism, because each catches different
bugs.

| Tier | Tool | What it asserts | Cost |
| --- | --- | --- | --- |
| **Unit** | `go test` + `x/exp/golden` | Individual functions and render passes | Milliseconds |
| **Screen** | `x/vttest` snapshot tests | The exact cells on screen after driving the app | ~1 second per case |
| **End-to-end** | VHS tapes | The shipped binary, driven by a script, producing a stable transcript | Seconds, needs `ttyd` + `ffmpeg` |

The **tier-3 tapes are the ones the user asked for, and they do double duty**:
the same `.tape` file produces

- a **GIF** for the documentation, and
- an **`.ascii` transcript** that is committed as a golden file and diffed in CI.

The **tier-2 screen snapshots** are the regression workhorse: they assert on
individual cells, so a failure says *what* changed, not just *that* something
changed.

---

## 2. Recordings

### REQ-REC-001 — Every feature area has a tape

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Each feature area shall have at least one VHS tape under `tapes/` that demonstrates it, and the tape shall be referenced from the documentation for that feature. |
| **Rationale** | The primary purpose of the recordings is documentation: a GIF in the README is worth more than a paragraph. The second purpose — regression — comes free from the same tape. |
| **Acceptance** | Every entry in the feature manifest (`tapes/manifest.md`) names a tape, and every tape appears in the manifest. |
| **Edge cases** | A feature with no user-visible behaviour (e.g. an internal utility) needs no tape; the manifest records why. |

### REQ-REC-002 — The manifest

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `tapes/manifest.md` shall list every feature area, the tape that demonstrates it, the committed GIF, the committed `.ascii` golden and the requirements the tape covers. |
| **Rationale** | Without a manifest, coverage is a matter of memory, and "every feature is recorded" decays the moment someone adds a feature and forgets the tape. |
| **Acceptance** | Adding a feature without adding a manifest row is caught by the CI check in REQ-REC-010. |
| **Edge cases** | The manifest is the single source of truth for which tapes exist and what they cover. |

### REQ-REC-003 — Tapes live under `tapes/`

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Tape files shall live in `tapes/`, generated GIFs in `docs/assets/`, and generated `.ascii` transcripts in `testdata/tapes/`. |
| **Rationale** | Separating sources from generated artefacts keeps the repository legible and makes it obvious which files are machine-produced. |
| **Acceptance** | `tapes/drag-node.tape` produces `docs/assets/drag-node.gif` and `testdata/tapes/drag-node.ascii`. |
| **Edge cases** | Generated files are committed — they are the documentation and the golden files. |

### REQ-REC-004 — Shared settings live in one base tape

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Common terminal settings — dimensions, font, theme, padding — shall be defined once in `tapes/_base.tape` and `Source`d by every other tape. |
| **Rationale** | If each tape sets its own size and theme, the GIFs will not look like one product, and a change of font would require editing every tape. |
| **Acceptance** | Every tape begins with `Source _base.tape`. Changing the font in `_base.tape` changes every GIF. |
| **Edge cases** | A tape may override a setting after the `Source`, since VHS applies `Set` in order. |

### REQ-REC-005 — Deterministic terminal geometry

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The base tape shall fix the terminal size in **cells** with `Set Columns` and `Set Rows`, not in pixels, and shall pin the size of the pty the application draws on. |
| **Rationale** | The library's coordinates are cells. A pixel-sized window would make the recording depend on the font metrics of the machine that rendered it; a cell-sized one is exactly reproducible. The recorder's size and the pty's size are two different things, though: the pty can be a column narrower than the grid the recorder asked for, and the canvas — and with it the zoom anchor — depends on the pty's width. |
| **Acceptance** | `Set Columns 120` and `Set Rows 40` — the same 120×40 canvas the library's tests use (REQ-QUAL-010) — and a `stty cols 120 rows 40` in the base tape, before the application starts. |
| **Edge cases** | `Set Columns` cannot be combined with `Set Width`; likewise `Set Rows` and `Set Height`. The `stty` command needs a terminal on the standard input; the tapes run the application in the foreground, so it has one. |

### REQ-REC-006 — A fixed theme

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The base tape shall set a fixed terminal theme so colours are identical in every recording and every CI run. |
| **Rationale** | Colour is part of the interface. A recording whose colours depend on the viewer's terminal is not a reference. |
| **Acceptance** | `Set Theme "Catppuccin Frappe"` (or an explicit JSON theme). |
| **Edge cases** | The library's own dark theme should be chosen to match, so the GIF shows the product's real colours. |

### REQ-REC-007 — Synchronisation by condition, not by timer

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A tape shall use `Wait` (with a regular expression and, where needed, `Wait+Screen`) to synchronise on application state, and shall use `Sleep` only for deliberate pauses. |
| **Rationale** | A fixed sleep is a race: on a slow machine the recording catches a half-drawn frame; on a fast one it wastes time. A condition wait is correct on every machine. |
| **Acceptance** | `Wait+Screen /Deploy/` after a key press that triggers a deploy, rather than `Sleep 2s`. |
| **Edge cases** | `Wait` has a default timeout of 15 s; a tape that relies on a longer wait must set it explicitly, and a timeout must fail the tape rather than hang. |

### REQ-REC-008 — Setup is hidden

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Build and setup steps shall be wrapped in `Hide`/`Show` so they do not appear in the recording. |
| **Rationale** | A GIF that opens with `go build -o demo ./examples/demo` is a GIF about Go, not about bubbleflow. |
| **Acceptance** | The build step is invisible in the GIF; the application appears immediately. |
| **Edge cases** | `Hide`/`Show` must be balanced; an unterminated `Hide` produces an empty recording. |

### REQ-REC-009 — Dependencies are declared

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Each tape shall declare its requirements with `Require`. |
| **Rationale** | `Require` makes the tape fail fast with a clear message instead of producing a broken recording when a tool is missing. |
| **Acceptance** | A tape declares the binary it runs — `Require showcase` — and the tape fails when that binary has not been built. |
| **Edge cases** | `Require` statements must appear before any non-setting, non-output command. |
| **Notes** | The official VHS container carries `vhs`, `ttyd` and `ffmpeg`, but no Go toolchain, so the binaries the tapes run are built on the host by `task tapes-build` and mounted into the container. The tape requires the *binary*, not the compiler. See [design/recording.md](../design/recording.md). |

### REQ-REC-010 — CI verifies that every feature is recorded

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | CI shall check that every entry in `tapes/manifest.md` has a corresponding tape file, and fail if one is missing. |
| **Rationale** | This is the enforcement mechanism for REQ-REC-001. Without it, "every feature is recorded" is an aspiration rather than a fact. |
| **Acceptance** | Adding a manifest row without a tape fails the build. |

### REQ-REC-010a — The transcript holds the graph and nothing else

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A tape shall set an empty shell prompt, and shall start the application while the recording is hidden and begin capturing only once the application has drawn. |
| **Rationale** | VHS's `.ascii` transcript is the whole session, not one screen, so the shell's prompt and any echoed command would be in it. Worse, a prompt that is partially overwritten differs between runs — `/tmp/>` one time and `/tm> ` the next — which would make the transcript useless as a golden file. |
| **Acceptance** | The transcript of a tape contains the graph and no shell prompt, and two runs of the same tape produce byte-identical files. |
| **Edge cases** | The application is started inside a `Hide`/`Show` block, and the capture begins after `Wait+Screen` has matched. |

### REQ-REC-011 — Recordings are reproducible

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A tape run twice on the same machine shall produce an identical `.ascii` transcript. |
| **Rationale** | The transcript is a golden file; non-determinism would make the regression test useless. |
| **Acceptance** | Running a tape twice and diffing the `.ascii` outputs produces no differences. |
| **Edge cases** | Any wall-clock output (timestamps, durations) must be suppressed or the tape is not eligible for regression use. |

---

## 3. Regression testing with tapes

### REQ-REC-020 — Every tape also produces an `.ascii` golden

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Every tape shall declare a second `Output` producing a `.ascii` transcript alongside its GIF. |
| **Rationale** | This is the whole point of using VHS for regression rather than only for documentation: the tape drives the real binary, and the transcript is the assertion. |
| **Acceptance** | A tape declares `Output docs/assets/drag-node.gif` and `Output testdata/tapes/drag-node.ascii`. |
| **Edge cases** | A tape with no `.ascii` output may be recorded for documentation only; the manifest marks it (REQ-REC-021a). |

### REQ-REC-021 — Golden transcripts are committed and diffed

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The `.ascii` transcripts shall be committed, and every tape shall be re-recorded and compared with the committed transcript wherever the recording is made; the comparison shall not fail a build for a difference that comes from the recording environment. |
| **Rationale** | A golden file that is not diffed is decoration. A diff that fails a build for an environmental reason is worse: it trains the reader to ignore the check. |
| **Acceptance** | `task check-transcripts` re-records every tape and fails when a normalised transcript differs from the committed one. |
| **Edge cases** | The diff must be surfaced in the log so the failure is actionable. The **GIFs** are not diffed: a GIF is a video, and how many frames the recorder caught depends on the clock. The transcript is the golden file; the GIF is documentation. The pty the application runs on can be a column narrower than the grid the recorder asked for, and the zoom anchor — and with it every zoomed frame — depends on the pty's width, so the comparison runs where the pty is the size the tape asked for (REQ-REC-005). |

### REQ-REC-021a — A tape that cannot be reproduced is documentation only

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A tape whose content depends on the clock — an animation — shall declare no `.ascii` output, and the manifest shall mark it as documentation only. |
| **Rationale** | An animation cannot produce a byte-reproducible recording, so it cannot be a golden file. Pretending otherwise would make CI fail for environmental reasons. |
| **Acceptance** | The animated tape's manifest row has `—` in the transcript column, and CI neither diffs its transcript nor its GIF. |
| **Edge cases** | The feature is still covered: by a unit test, and by the GIF in the documentation. |

### REQ-REC-022 — Transcripts are reviewed, not auto-accepted

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | When a transcript changes, the change shall be reviewed as part of the pull request, in the same way as a golden-file change in any other project. |
| **Rationale** | An auto-accepting golden test catches nothing. |
| **Acceptance** | The regenerated transcript is committed in the same commit as the feature change, and the diff is visible in review. |

### REQ-REC-023 — Regeneration is a single command

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A single documented command — `task tapes`, provided by the repository's `Taskfile.yaml` — shall regenerate every GIF and transcript. |
| **Rationale** | If regenerating is tedious, transcripts go stale and the regression signal decays to zero. |
| **Acceptance** | `task tapes` regenerates everything. |
| **Edge cases** | The command must fail loudly if `vhs`, `ttyd` or `ffmpeg` is missing. |

### REQ-REC-024 — One runner, everywhere

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Tapes shall be recorded with the official VHS container image, pinned to the exact digest that produced the committed transcripts, both locally and in CI, so that a transcript produced by a developer and a transcript produced by CI are byte-identical. |
| **Rationale** | If the two environments use different `vhs`, `ttyd` or `ffmpeg` versions, transcripts can differ and the regression check fails for environmental reasons — which is worse than having no regression check at all. A floating tag is such a difference: the image changes without the repository changing. |
| **Acceptance** | `task tapes` uses `docker run … ghcr.io/charmbracelet/vhs@<digest>`; CI calls the same target. A transcript committed from a local run matches CI's byte for byte. |
| **Edge cases** | A `task tapes-local` escape hatch may use a `vhs` on the `PATH` for speed while iterating, but only container-produced transcripts may be committed. Moving to a newer image means recording the tapes again and committing them with the new digest. |
| **Notes** | `charmbracelet/vhs-action` is an acceptable alternative if the repository prefers to avoid Docker, provided it produces the same `.ascii` outputs. |

---

## 4. Screen-level snapshot tests

### REQ-REC-030 — Screen snapshot tests via `x/vttest`

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The test suite shall include snapshot tests that run the application in a pseudo-terminal via `x/vttest`, drive it with synthetic input, and compare the resulting screen against a committed JSON snapshot. |
| **Rationale** | A cell-level snapshot says *exactly* what changed. An `.ascii` transcript says something changed but not where. The two complement each other. |
| **Acceptance** | A test asserts on `Snapshot.Cells` — for example, that cell (10, 5) contains `┐`. |
| **Edge cases** | The snapshot records the cursor position, the alt-screen flag, and every cell's content, style and link. The colour profile of the terminal is part of the snapshot, so the test harness fixes the environment the program under test runs in — otherwise a machine without `TERM` detects no colour and the snapshot does not match. |

### REQ-REC-031 — Snapshots are cell-level, not pixel-level

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Snapshot assertions shall be made on the emulator's cell grid, not on rendered images. |
| **Rationale** | Cell assertions are exact and font-independent. A pixel diff would depend on the font metrics of the machine, and would fail on a font change for no good reason. |
| **Acceptance** | The snapshot is a JSON document of cells; images are produced only for humans. A failing snapshot names the cells that differ rather than printing the whole document, which is a hundred kilobytes of JSON. |

### REQ-REC-032 — Images are available for humans

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | The test helper shall be able to render a snapshot to a PNG via `vttest.Terminal.Image()`. |
| **Rationale** | When a cell-level snapshot fails, a picture of the screen is the fastest way for a human to see what went wrong. |
| **Acceptance** | On failure, the test writes `testdata/failures/<name>.png`. |

### REQ-REC-033 — The screen tests and the tapes cover different ground

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The screen snapshot tests shall cover the *states* (what a given interaction produces), and the tapes shall cover the *journeys* (a sequence of interactions, as a user would experience it). |
| **Rationale** | A user does not experience "a node is selected"; they experience "I dragged a node onto another and a connection appeared". The tapes capture the narrative; the snapshots capture the detail. |
| **Acceptance** | Every tape has at least one corresponding snapshot test, and every snapshot test maps to a feature area in the manifest. |

---

## 5. Documentation

### REQ-REC-040 — Recordings appear in the documentation

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Each feature area's documentation shall embed its GIF. |
| **Rationale** | This is the primary purpose. A recorded GIF is the fastest way to show what a feature does. |
| **Acceptance** | The README, and the relevant section of the docs, embed `docs/assets/<feature>.gif`. |

### REQ-REC-041 — Recordings are small

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | A recording shall be kept short — long enough to show the feature, short enough to watch. |
| **Rationale** | A GIF that takes fifteen seconds to explain one drag is a GIF nobody watches. |
| **Acceptance** | The manifest records every tape's duration, and no tape is over ten seconds without a reason next to it. `task check-snapshots` fails when a tape is longer. |

### REQ-REC-042 — Recordings are accessible

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | Every recording shall be accompanied by a text description of what it shows, and the `.ascii` transcript shall be committed beside it. |
| **Rationale** | A GIF is opaque to a screen reader and to a text browser. The transcript is the accessible equivalent — and it is already required for regression testing (REQ-REC-020). |
| **Acceptance** | Each manifest row names the transcript, and the docs include a `<details>` block with it. |

---

## 6. Traceability

| Requirement | Basis |
| --- | --- |
| REQ-REC-001…004 | The user's requirement: every feature recorded and documented |
| REQ-REC-005…006 | VHS `Set Columns`/`Rows`/`Theme` |
| REQ-REC-007 | VHS `Wait` / `Wait+Screen` |
| REQ-REC-008 | VHS `Hide` / `Show` |
| REQ-REC-009 | VHS `Require` |
| REQ-REC-010 | Coverage enforcement |
| REQ-REC-010a | The transcript holds the graph and nothing else |
| REQ-REC-011 | Determinism |
| REQ-REC-020…024 | VHS `Output *.ascii` golden files; the VHS docs' own "integration testing" section |
| REQ-REC-030…033 | `charm.land/x/vttest` — `NewTerminal`, `Snapshot`, `Image` |
| REQ-REC-040…042 | Documentation quality |

### Notes on the three tiers

| Tier | Tool | Asserts on | Catches | Cost |
| --- | --- | --- | --- | --- |
| 1 | `go test` + `x/exp/golden` | functions, render passes | "this function is wrong" | ms |
| 2 | `x/vttest` snapshots | the cell grid | "this exact cell is wrong" | ~1 s |
| 3 | VHS tapes | the transcript of a real session | "the app behaves differently end to end" | seconds |

Tier 2 asserts on **states**; tier 3 asserts on **journeys**. A user does not
experience "a node is selected"; they experience "I dragged a node onto another
and a connection appeared". Both are required: a transcript diff is far more
useful when the cell-level snapshot can also say *which* cell changed.

---

## 7. Confirmed defaults

Confirmed 2026-11-30.

| Item | Value |
| --- | --- |
| Tape directory | `tapes/` |
| Generated GIFs | `docs/assets/` |
| Golden transcripts | `testdata/tapes/` |
| Base tape | `tapes/_base.tape` |
| Terminal size | `Set Columns 120`, `Set Rows 40` |
| Theme | Fixed, matching the library's dark theme |
| Sync | `Wait` by default; `Sleep` only for deliberate pauses |
| Regeneration | One command, documented in the README |
| Runner | The official VHS container, locally and in CI |
| Snapshot format | JSON via `x/vttest` |

## 8. Open questions

None. Every question that touched this batch has been answered.

## 9. Revision log

| Version | Date | Change |
| --- | --- | --- |
| v0.1 | 2026-11-30 | Initial batch. Adds the recording and visual-regression requirements: one tape per feature area, `.ascii` goldens for end-to-end regression, and `x/vttest` cell-level snapshot tests for the fine-grained signal. |
| v0.2 | 2026-11-30 | REQ-REC-009: the acceptance now requires the binary the tape runs rather than `go`, because the official VHS container has no Go toolchain — the binaries are built on the host and mounted in. REQ-REC-004 and REQ-REC-008: the `Source` path is relative to the repository root and has to contain a slash, and the application is started before the recording begins so that the transcript is reproducible (REQ-REC-011). |
| v0.3 | 2026-12-05 | REQ-REC-030: the edge case now says that the test harness fixes the terminal environment, because the colour profile is part of the snapshot and a machine without `TERM` detects no colour. REQ-REC-031: the acceptance now says that a failing snapshot names the cells that differ, rather than printing the whole document. REQ-REC-024: the image is pinned to a digest, because a floating tag made the transcripts differ from the committed ones for reasons that had nothing to do with the library. |
| v0.4 | 2026-12-05 | REQ-REC-005: the base tape pins the size of the pty as well as the size of the recorder, because the pty can be a column narrower than the grid the recorder asked for, and the zoom anchor — and with it every zoomed frame — depends on the pty's width. |
| v0.5 | 2026-12-05 | REQ-REC-021: the transcripts are compared where the recording is made, and not in CI. The pty in CI is a column narrower than the grid the recorder asked for, so the zoomed frames differ for a reason that has nothing to do with the library, and a check that fails for an environmental reason is worse than no check at all. |
