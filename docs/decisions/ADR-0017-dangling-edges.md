# ADR-0017 — Dangling edges are kept and reported

> **Amended by [ADR-0019](ADR-0019-the-model-and-the-engine.md).** The decision
> stands — a dangling edge is kept and reported — but the property test it names
> has moved with the package: `core/quality_test.go` is `engine/quality_test.go`.

- **Status:** Accepted
- **Date:** 2026-12-02
- **Deciders:** ben-coeppicus

## Context

Two requirements could not both be true.

`REQ-MODEL-040` listed the library's structural invariants, and invariant 4
said:

> Every edge's `Source`/`Target` names an existing node.

`REQ-STORE-014` said the opposite:

> A dangling edge — one whose endpoints do not exist — is accepted, retained
> and reported through `OnError`.

An edge cannot both name an existing node and be a dangling edge that names a
node that does not exist. One of the two had to give.

The implementation followed `REQ-STORE-014`: `SetEdges` and `AddEdge` keep a
dangling edge, report it once through the error channel, and do not render
it. That is what a host wants when it loads a file whose nodes are in a
different order than its edges: the edge survives, and the host is told.

## Decision

**`REQ-MODEL-040`'s invariant 4 is amended** to read:

> Every edge's `Source`/`Target` names an existing node, **or the edge is
> dangling and reported through `OnError`**.

`REQ-STORE-014` is unchanged and remains the rule that decides the
behaviour.

The consequence is that a dangling edge is a *reported* state rather than an
*invalid* one. The store's other invariants — unique ids, an acyclic parent
chain, a selection of existing ids — are still enforced by rejecting the
mutation.

## Alternatives considered

**Reject a dangling edge.** `SetEdges` would fail with an error naming the
edge whose endpoint is missing.

This was rejected because it makes the common loading order impossible: a
host that sets the edges before the nodes would have to order its calls
around the library's internals. It also makes the error unrecoverable in
practice — the host would have to filter the edges itself before handing
them over, which is exactly the work the error channel exists to avoid.

**Drop the dangling edge silently.** The store would ignore it.

This was rejected because the host would never learn that part of its graph
was dropped. A silent loss is worse than a reported one.

## Consequences

- The store's invariant check must distinguish a dangling edge from an
  invalid one. The property test in `core/quality_test.go` does so.
- `OnError` is the channel for a dangling edge, and the report happens once
  per edge (REQ-EVENT-011).
- A dangling edge is not rendered, so it does not appear in the frame.
- The requirement's traceability table in batch 01 still points at
  `REQ-MODEL-030` for the dangling edge itself; this ADR changes the
  invariant, not the behaviour.

## Requirements affected

- `REQ-MODEL-040` — invariant 4 amended.
- `REQ-STORE-014` — unchanged, and now the single source of the rule.
- `REQ-EVENT-011` — unchanged: a dangling edge is reported once.
