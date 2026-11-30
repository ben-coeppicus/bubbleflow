# Requirements

**Status:** Draft v0.1

Requirements are written in **batches**. Each batch covers one functional area and
is expanded to full depth — statement, rationale, acceptance criteria, edge cases —
before the next batch is started. Batches are numbered, versioned and never
rewritten wholesale: when a requirement changes, its version goes up and the
change is noted in the batch's revision log.

## Batches

| Batch | Area | File | Depth | Status |
| --- | --- | --- | --- | --- |
| 01 | Data model | [01-model.md](01-model.md) | Full | Draft — defaults confirmed |
| 02 | Store & state | [02-store.md](02-store.md) | Full | Draft — defaults confirmed |
| 03 | Viewport & transform | [03-viewport.md](03-viewport.md) | Full | Draft — defaults confirmed |
| 04 | Rendering | [04-rendering.md](04-rendering.md) | Full | Draft — defaults confirmed |
| 05 | Pointer & keyboard interaction | [05-interaction.md](05-interaction.md) | Full | Draft — defaults confirmed |
| 06 | Events & callbacks | [06-events.md](06-events.md) | Full | Draft — defaults confirmed |
| 07 | Chrome (background, controls, panels, toolbars) | [07-chrome.md](07-chrome.md) | Full | Draft — defaults confirmed |
| 08 | Subflows & grouping | [08-subflows.md](08-subflows.md) | Full | Draft — defaults confirmed |
| 09 | Quality, performance, accessibility | [09-quality.md](09-quality.md) | Full | Draft — defaults confirmed |
| 10 | Explicit non-goals | [10-out-of-scope.md](10-out-of-scope.md) | Full | Draft — defaults confirmed |
| 11 | Recordings & visual regression | [11-recording-and-visual-testing.md](11-recording-and-visual-testing.md) | Full | Draft — defaults confirmed |

All eleven batches are written to full depth, their **defaults are confirmed**, and
**no blocking questions remain**. Every batch ends with a *Confirmed defaults*
table and a list of the questions that touched it.

The questions raised during research, requirements and design were all answered
by 2026-11-30 and are recorded in
[`../planning/open-questions.md`](../planning/open-questions.md):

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

Every requirement traces back to a Svelte Flow feature. The authoritative
mapping is in [`reference/svelteflow.md`](../reference/svelteflow.md); the
per-requirement mapping is recorded in each batch's traceability table.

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
and list the question they are waiting on. See
[`../planning/open-questions.md`](../planning/open-questions.md).
