# Tape manifest

Every feature area gets a VHS tape. The tape produces two artefacts:

- a **GIF** in `docs/assets/`, embedded in the documentation;
- an **`.ascii` transcript** in `testdata/tapes/`, committed and diffed in CI.

This manifest is the index, and the single source of truth. `task check-tapes`
reads it and fails if a tape listed under **Implemented** does not exist.

The **Planned** section is the checklist for features that do not exist yet. Move
a row up to **Implemented** when its tape lands — CI will then hold you to it.

## Implemented

| Feature area | Tape | Requirements |
| --- | --- | --- |
| _(none yet — Phase 0 has just landed)_ | | |

## Planned

| Feature area | Tape | Requirements |
| --- | --- | --- |
| The basic graph | `basic.tape` | REQ-MODEL-001, REQ-RENDER-020 |
| Dragging a node | `drag-node.tape` | REQ-INPUT-021, REQ-INPUT-022 |
| Connecting two nodes | `connect.tape` | REQ-INPUT-060, REQ-INPUT-068 |
| Reconnecting an edge | `reconnect.tape` | REQ-INPUT-080, REQ-INPUT-081 |
| Rubber-band selection | `select.tape` | REQ-INPUT-043, REQ-INPUT-044 |
| Multi-selection | `multi-select.tape` | REQ-INPUT-020, REQ-INPUT-022 |
| Deleting the selection | `delete.tape` | REQ-KEYS-007, REQ-EVENT-091 |
| Panning and zooming | `pan-zoom.tape` | REQ-VIEW-030, REQ-VIEW-040 |
| Fit view | `fit-view.tape` | REQ-VIEW-020, REQ-VIEW-025 |
| Keyboard navigation | `keyboard.tape` | REQ-KEYS-004, REQ-KEYS-005, REQ-KEYS-006 |
| Resizing a node | `resize.tape` | REQ-INPUT-100, REQ-INPUT-103 |
| Nested groups | `subflow.tape` | REQ-SUB-001, REQ-SUB-020 |
| Background and controls | `chrome.tape` | REQ-CHROME-001, REQ-CHROME-010 |
| Standard panels | `panels.tape` | REQ-CHROME-022 |
| Edge types and markers | `edge-types.tape` | REQ-RENDER-031, REQ-RENDER-036 |
| Zoomed-out overview | `zoomed-out.tape` | REQ-RENDER-070, REQ-RENDER-071 |
| The text export | `export-text.tape` | REQ-QUAL-032 |

## Conventions

- Every tape begins with `Source _base.tape`.
- Every tape declares **two** `Output`s: a GIF and an `.ascii` transcript.
- Every tape declares its `Require`s.
- Synchronisation is by `Wait+Screen /regex/`, never by `Sleep`.
- Build steps are wrapped in `Hide` / `Show`.
