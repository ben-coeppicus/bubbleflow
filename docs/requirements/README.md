# Requirements

**Status:** Agreed v1.0

Requirements are written in **batches**. Each batch covers one functional area and
is expanded to full depth — statement, rationale, acceptance criteria, edge cases —
before the next batch is started. Batches are numbered, versioned and never
rewritten wholesale: when a requirement changes, its version goes up and the
change is noted in the batch's revision log.

## Batches

| Batch | Area | File | Depth | Status |
| --- | --- | --- | --- | --- |
| 01 | Data model | [01-model.md](01-model.md) | Full | Agreed |
| 02 | Store & state | [02-store.md](02-store.md) | Full | Agreed |
| 03 | Viewport & transform | [03-viewport.md](03-viewport.md) | Full | Agreed |
| 04 | Rendering | [04-rendering.md](04-rendering.md) | Full | Agreed |
| 05 | Pointer & keyboard interaction | [05-interaction.md](05-interaction.md) | Full | Agreed |
| 06 | Events & callbacks | [06-events.md](06-events.md) | Full | Agreed |
| 07 | Chrome (background, controls, panels, toolbars) | [07-chrome.md](07-chrome.md) | Full | Agreed |
| 08 | Subflows & grouping | [08-subflows.md](08-subflows.md) | Full | Agreed |
| 09 | Quality, performance, accessibility | [09-quality.md](09-quality.md) | Full | Agreed |
| 10 | Explicit non-goals | [10-out-of-scope.md](10-out-of-scope.md) | Full | Agreed |
| 11 | Recordings & visual regression | [11-recording-and-visual-testing.md](11-recording-and-visual-testing.md) | Full | Agreed |

Next to the batches sits one generated file: [map.md](map.md) is the reverse
index — which source file answers which requirement. It is written by
`go run ./internal/reqmap --write`, and it is committed with the change that
moved it.

All eleven batches are written to full depth, their **defaults are confirmed**,
and **no blocking questions remain**. Every batch ends with a *Confirmed defaults*
table and a list of the questions that touched it.

All eleven batches are now **Agreed**: every *Must* requirement is implemented
and covered by the Go test suite. The batches that changed while they were being
implemented carry the change in their revision log.

The audit of 2026-12-02 found that the previous claim — "every *Must*
requirement has a passing test" — was not true. The gaps it found have been
closed: the behaviour was fixed where it differed from the requirement, and
the missing tests were written. The requirements that changed carry the change
in their revision log, and the ones that needed an architectural decision
have an ADR.

### What the audit found

The audit compared every requirement against the implementation. It found
three kinds of gap, and all three are now closed.

| Kind | What it was | What was done |
| --- | --- | --- |
| Behaviour | The implementation differed from the requirement's acceptance criteria — a threshold was off by one, a bound was computed from the wrong set, an option was declared but never read. | The behaviour was changed to match the requirement. |
| Deadlock | A host callback ran under the store's write lock, so a handler that called back into the store deadlocked the process. | The callbacks run outside the lock, and the lock is released by a `defer` so that a panic cannot leave it held. |
| Coverage | The behaviour was right, but nothing exercised the acceptance criteria. | The tests were written: the table-driven gesture cases, the cell-level screen snapshots, the goldens for every type and theme, the fuzz targets and the acceptance-criteria tests. |

Two requirements could not both be true, and were reconciled by an ADR:

- **REQ-MODEL-040** and **REQ-STORE-014** disagreed about dangling edges.
  See [ADR-0017](../decisions/ADR-0017-dangling-edges.md).
- The **viewport animation** had fields but no behaviour, and no agreed
  design for how it is driven. See
  [ADR-0018](../decisions/ADR-0018-viewport-animation.md).

The questions raised during research, requirements and design were all answered
by 2026-11-30, and each one is recorded in the table below:

| Area | Question | Resolution |
| --- | --- | --- |
| Naming | Q-15 | Hybrid conventions; full identifier list in [`../design/naming.md`](../design/naming.md) (ADR-0012) |
| API shape | Q-54, Q-55, Q-56, Q-59, Q-60, Q-61, Q-62, Q-63 | ADR-0011 |
| Scope | Q-25…Q-30 | ADR-0010 |
| Model | Q-21, Q-22, Q-26, Q-14 | Batches 01 |
| Store | Q-13 | Batch 02 |
| Viewport | Q-31…Q-35, Q-51 | Batch 03 |
| Rendering | Q-36, Q-37, Q-38 | Batch 04 |
| Interaction | Q-39…Q-42, Q-53 | Batch 05 |
| Events | Q-43…Q-46, Q-50 | Batch 06 |
| Chrome | Q-47, Q-57, Q-64 | Batch 07 |
| Subflows | Q-48, Q-49, Q-52 | Batch 08 |
| Quality | Q-10, Q-27…Q-30 | Batch 09 |
| Recording & regression | — | Batch 11 |

### Change batching

`Store.Batch(func())` groups mutations into one change set (REQ-STORE-004b), and
`OnChange`/`OnError` return an unsubscribe function (REQ-STORE-004a). Both were
added after the defaults walkthrough.

### Changes made while implementing

Implementing the batches changed a few requirements. Each change is recorded in
the revision log of the batch it belongs to:

| Batch | Change |
| --- | --- |
| 01 | A cyclic parent is **rejected**, not treated as a root (REQ-MODEL-022). |
| 04 | `NodeRenderResult.Frame bool` became `NoFrame bool`, so that the frame is drawn unless the renderer opts out (REQ-RENDER-024). |
| 05 | The chrome focus has its own key, `ctrl+g`, so that `Tab` still belongs to the host (REQ-KEYS-003). |
| 05 | `Space` selects the focused element; the pan-activation key is a *held* key, which the adapter reports (REQ-KEYS-003, REQ-INPUT-004). |
| 05 | A pointer press moves the element focus onto the element that was pressed (REQ-KEYS-013). |
| 07 | The ninth panel position is `center` (REQ-CHROME-020). |
| 07 | The chrome has its own focus, and the controls are reachable from it (REQ-CHROME-012). See ADR-0015. |
| 07 | The control buttons are one-cell icons, and a button's width is derived from its glyphs (REQ-CHROME-010, REQ-CHROME-016). See ADR-0020. |
| 07 | The help bar truncates on a rune boundary, not a byte boundary (REQ-CHROME-024). |
| 07 | The panels do not overlap each other: a panel that would land on one already drawn is not drawn (REQ-CHROME-017). |
| 07 | The renderer reports an unregistered node or edge type through a hook, and the hook is **opt-in** (REQ-RENDER-023). |
| 08 | A child is clipped by erasing what falls outside its group (REQ-SUB-011). See ADR-0016. |
| 01 | Invariant 4 allows a dangling edge, which is reported rather than rejected (REQ-MODEL-040). See ADR-0017. |
| 03 | The viewport animation is timed and eased, and the adapter drives the clock (REQ-VIEW-060…063). See ADR-0018. |

## ID scheme

```
REQ-<AREA>-<NNN>            a requirement
REQ-<AREA>-<NNN>.<M>        a sub-clause of a requirement
```

Areas: `MODEL`, `STORE`, `VIEW`, `RENDER`, `INPUT`, `KEYS`, `EVENT`, `CHROME`,
`SUB`, `QUAL`, `OUT`.

## Levels

| Level | Meaning | v1.0? |
| --- | --- | --- |
| **Must** | The library is not useful without it. | Yes |
| **Should** | Strongly expected; may slip to v1.x with a note. | Mostly |
| **Could** | Nice to have; opportunistic. | No |
| **Won't** | Explicitly excluded; see [10-out-of-scope.md](10-out-of-scope.md). | Never |

## Writing format

Each requirement is written as:

```
### REQ-<AREA>-<NNN> — <short title>

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | One normative sentence, using *shall*. |
| **Rationale** | Why this exists, and what breaks without it. |
| **Acceptance** | Given/When/Then criteria, testable. |
| **Edge cases** | The behaviours that are easy to get wrong. |
| **Notes** | Cross-references, open questions, related requirements. |
```

A requirement is *done* when:

1. it has a passing test in the Go test suite, and
2. the batch containing it is marked **Agreed**.

## Traceability

### To Svelte Flow

Every requirement traces back to a Svelte Flow feature. The per-requirement
mapping is recorded in each batch's traceability table, and the guide for
coming from Svelte Flow is in
[`../porting-from-svelteflow.md`](../porting-from-svelteflow.md).

### To decisions

Requirements that depend on an architectural decision cite the ADR. The ADR
index is in [`../decisions/README.md`](../decisions/README.md).

## Change control

- Requirements are added by extending a batch and bumping its version.
- A requirement is never deleted; it is marked **Withdrawn** with a reason, so
  that IDs remain stable and traceability is preserved.
- Any change to a **Must** requirement after the corresponding batch is marked
  *Agreed* requires an ADR.

## Open questions

Requirements that depend on an unresolved decision are marked **[BLOCKED: Q-nn]**
and list the question they are waiting on. There are none: every question
raised during the research, the requirements and the design phases has been
answered, and each answer is recorded in the table above or in
[`../decisions/`](../decisions/README.md).
