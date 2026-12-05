# Tape manifest

Every feature area gets a VHS tape. The tape produces two artefacts:

- a **GIF** in `docs/assets/`, embedded in the documentation;
- an **`.ascii` transcript** in `testdata/tapes/`, committed and diffed in CI.

This manifest is the index, and the single source of truth. It lists every
feature area, the tape that demonstrates it, the committed GIF, the committed
`.ascii` golden and the requirements the tape covers (REQ-REC-002). The tape
files live in `tapes/`, the GIFs in `docs/assets/` and the transcripts in
`testdata/tapes/` (REQ-REC-003).

`task check-tapes` reads it and fails if a tape listed under **Implemented** or
**Written** does not exist — and fails if a tape exists that the manifest does
not name.

The three sections are the tape's lifecycle:

| Section | Meaning |
| --- | --- |
| **Implemented** | The tape is written, recorded, and both artefacts are committed. |
| **Written** | The tape file exists, but it has not been recorded yet. |
| **Planned** | No tape file yet. This is the checklist. |

A row moves up as its tape lands, and CI holds you to it from then on.

Every feature area in the requirements has at least one tape under `tapes/`,
and the tape is referenced from the documentation for that feature
(REQ-REC-001). The recordings page carries the GIF and the transcript of
every one of them, so a reader who cannot see a frame still gets the story
(REQ-REC-040, REQ-REC-042).

## Implemented

Every tape below has been written, recorded, and verified: `task
check-transcripts` re-records them and confirms that the transcripts are
unchanged.

| Feature area | Tape | GIF | Transcript | Requirements | Snapshot | Duration | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- |
| The basic graph | `basic.tape` | `basic.gif` | `basic.ascii` | REQ-MODEL-001, REQ-RENDER-020 | `TestSnapshotBasic` | 4s | |
| Moving a node | `drag-node.tape` | `drag-node.gif` | `drag-node.ascii` | REQ-INPUT-021, REQ-INPUT-022 | `TestSnapshotDragNode` | 5s | The gesture is a pointer drag; the tape shows the keyboard equivalent — the arrow keys nudge the focused node (REQ-KEYS-006). |
| Connecting two nodes | `connect.tape` | `connect.gif` | `connect.ascii` | REQ-INPUT-060, REQ-INPUT-068 | `TestSnapshotConnect` | 6s | The gesture is a pointer drag from handle to handle; the tape shows the keyboard equivalent — the connect key starts the connection and the same key completes it. |
| Reconnecting an edge | `reconnect.tape` | `reconnect.gif` | `reconnect.ascii` | REQ-INPUT-080, REQ-INPUT-081 | `TestSnapshotReconnect` | 7s | The gesture is a pointer drag from an edge's anchor; the tape shows the keyboard equivalent — the reconnect key detaches the target end. |
| Selecting elements | `select.tape` | `select.gif` | `select.ascii` | REQ-INPUT-043, REQ-INPUT-044 | `TestSnapshotSelect` | 7s | The rubber-band itself is a pointer drag; the tape shows Enter, Ctrl+A and Escape. |
| Selecting more than one | `multi-select.tape` | `multi-select.gif` | `multi-select.ascii` | REQ-INPUT-020, REQ-INPUT-022 | `TestSnapshotMultiSelect` | 6s | The scene rebinds the toggle to Ctrl+Space: a terminal cannot tell Ctrl+Enter from Enter, because both arrive as a carriage return. |
| Deleting the selection | `delete.tape` | `delete.gif` | `delete.ascii` | REQ-KEYS-007, REQ-EVENT-091 | `TestSnapshotDelete` | 5s | |
| Zooming the viewport | `pan-zoom.tape` | `pan-zoom.gif` | `pan-zoom.ascii` | REQ-VIEW-030, REQ-VIEW-040 | `TestSnapshotPanZoom` | 6s | Panning is a pointer drag on the canvas, which VHS cannot record; the tape shows the zoom keys. |
| Framing the graph | `fit-view.tape` | `fit-view.gif` | `fit-view.ascii` | REQ-VIEW-020, REQ-VIEW-025 | `TestSnapshotFitView` | 4s | |
| The keyboard model | `keyboard.tape` | `keyboard.gif` | `keyboard.ascii` | REQ-KEYS-004, REQ-KEYS-005, REQ-KEYS-006 | `TestSnapshotKeyboard` | 7s | Every action the pointer can perform is reachable from the keyboard. The chrome's own focus — `ctrl+g` — is not shown, because the recorder cannot send a control character. |
| Resizing a node | `resize.tape` | `resize.gif` | `resize.ascii` | REQ-INPUT-100, REQ-INPUT-103 | `TestSnapshotResize` | 6s | The gesture is a pointer drag on a resize corner; the tape shows the keyboard equivalent — the resize key turns the arrow keys into a resize. |
| Nested groups | `subflow.tape` | `subflow.gif` | `subflow.ascii` | REQ-SUB-001, REQ-SUB-010, REQ-SUB-011, REQ-SUB-020 | `TestSnapshotSubflow` | 5s | The children's positions are measured from the group's origin, and the last child hangs out of the group and is clipped by it. |
| Background and controls | `chrome.tape` | `chrome.gif` | `chrome.ascii` | REQ-CHROME-001, REQ-CHROME-010, REQ-CHROME-014 | `TestSnapshotChrome` | 4s | The zoom controls sit at the bottom left. Their *actions* are the zoom keys, which the `pan-zoom` tape shows; the buttons themselves cannot be clicked in a recording, because VHS cannot send mouse events. |
| The standard panels | `panels.tape` | `panels.gif` | `panels.ascii` | REQ-CHROME-022, REQ-CHROME-025 | `TestSnapshotPanels` | 4s | The palette lists the node types the renderer has registered. |
| Edge types | `edge-types.tape` | `edge-types.gif` | `edge-types.ascii` | REQ-RENDER-031 | `TestSnapshotEdgeTypes` | 5s | |
| Edge markers | `markers.tape` | `markers.gif` | `markers.ascii` | REQ-RENDER-036 | `TestSnapshotMarkers` | 6s | The five marker shapes, one per edge. |
| Animated edges | `animated.tape` | `animated.gif` | — | REQ-RENDER-038 | `TestSnapshotAnimated` | 8s | Documentation only: an animation depends on the clock, so its recording cannot be byte-reproducible (REQ-REC-020). |
| Node and edge toolbars | `toolbars.tape` | `toolbars.gif` | `toolbars.ascii` | REQ-RENDER-062 | `TestSnapshotToolbars` | 8s | A toolbar appears for the selected element. |
| The zoomed-out overview | `zoomed-out.tape` | `zoomed-out.gif` | `zoomed-out.ascii` | REQ-RENDER-070, REQ-RENDER-071 | `TestSnapshotZoomedOut` | 6s | |
| The text export | `export-text.tape` | `export-text.gif` | `export-text.ascii` | REQ-QUAL-032 | `TestSnapshotExportText` | 4s | The scene is not a screen: the program prints the text tree and exits. |

## Written

_(none — every tape has been recorded)_

## Planned

_(none — every feature area in the requirements has a tape)_

## Conventions

- Every tape begins with `Source tapes/_base.tape`. The path is relative to
  the repository root, which is where the recording runner starts, and it has
  to contain a slash: VHS rejects `Source _base.tape`. The shared settings —
  dimensions, font, theme and padding — live in that one file, so that they
  cannot drift apart (REQ-REC-004).
- The base tape fixes the terminal size in **cells** with `Set Columns` and
  `Set Rows`, and sets a fixed terminal theme, so that a recording is the same
  on every machine and in every CI run (REQ-REC-005, REQ-REC-006).
- The base tape also pins the size of the **pty** the application draws on,
  with `stty cols 120 rows 40`. The recorder's size and the pty's size are
  two different things, and the pty can be a column narrower than the grid
  the recorder asked for; the zoom anchors at the centre of the canvas, so a
  column moves every node in a zoomed frame (REQ-REC-005).
- Every tape declares **two** `Output`s: a GIF and an `.ascii` transcript. The
  one exception is a tape that cannot be byte-reproducible — an animation —
  which declares a GIF alone. Its transcript cell reads `—`, and CI leaves its
  recording alone.
- Every tape declares its `Require`s. The official VHS image has no Go
  toolchain, so the binaries the tapes run are built by `task tapes-build` on
  the host and put on the container's `PATH`; a tape then `Require`s the
  binary it runs (REQ-REC-009).
- The **Duration** column records how long each recording takes. A recording
  over ten seconds needs a reason beside it, and `task check-snapshots` fails
  when one does (REQ-REC-041).
- Synchronisation is by `Wait+Screen /regex/`, never by `Sleep`: a tape waits
  for the application state it wants, and sleeps only for a deliberate pause
  (REQ-REC-007).
- The application is started while the recording is still hidden, and the
  recording only begins once the application has drawn. That is what makes a
  transcript reproducible (REQ-REC-011): recording starts on a settled
  screen rather than mid-render. The shell prompt is empty, so the transcript
  holds the graph and nothing else (REQ-REC-010a).
- Build steps are wrapped in `Hide` / `Show`, so that the setup does not appear
  in the recording (REQ-REC-008).
- A transcript that changes is reviewed like any other golden file: the
  change is part of the pull request, and it is never auto-accepted
  (REQ-REC-022).
