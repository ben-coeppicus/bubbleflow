# ADR-0002 — Uncontrolled store with a fine-grained change stream

> **Amended by [ADR-0019](ADR-0019-the-model-and-the-engine.md).** The decision
> stands — the store is uncontrolled, and the change stream is fine-grained — but
> the identifiers it names have moved: `core.Store` is `engine.Store`, and
> `core.Change` and `core.ChangeSet` are `model.Change` and `model.ChangeSet`.

- **Status:** Accepted
- **Date:** 2026-11-30
- **Deciders:** ben-coeppicus

## Context

Svelte Flow is a *controlled* library: the parent component owns `nodes` and
`edges`, the library emits `onNodesChange(changes)`, and the parent must apply
those changes back. This model exists because Svelte/React components cannot
mutate their own props.

Go has no such constraint. A Go API where the caller must apply changesets by
hand is unidiomatic and easy to get wrong (forgetting to apply a change loses
state; applying it twice duplicates it).

However, the changeset stream is genuinely valuable for:
- observability (a host wants to know *what* changed, not just that something did),
- undo/redo,
- diffing / persistence,
- mirroring the Svelte Flow mental model so documentation transfers.

## Decision

The `core.Store` **owns** the state (uncontrolled). The host mutates it through
explicit methods (`SetNodes`, `AddNode`, `UpdateNode`, …) and observes it through
two channels:

1. a fine-grained `[]core.Change` stream (`OnChange`), and
2. a coarse `core.ChangeSet` snapshot callback.

The host is never required to apply changes; it may ignore the stream entirely.

## Consequences

- Host code is simple and direct: `store.AddNode(core.NewNode(...))`.
- Undo/redo can be built on the change stream later without an API break.
- We deviate from Svelte Flow's controlled model, so the "porting" guide must
  explain the difference explicitly.
- The store must be safe for concurrent use, so a host can mutate from a
  goroutine while the UI thread renders. All callbacks fire outside the lock.
