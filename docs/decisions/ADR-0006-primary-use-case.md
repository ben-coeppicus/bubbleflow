# ADR-0006 — Primary use case: an interactive workflow / pipeline editor

- **Status:** Accepted
- **Date:** 2026-11-30
- **Deciders:** ben-coeppicus

## Context

bubbleflow could target several audiences: a read-only graph viewer, an AI/agent
graph explorer, a general-purpose library, or a full interactive editor. Each
implies a different priority order.

## Decision

The primary target is an **interactive workflow / pipeline editor**: draggable
nodes, connectable handles, live edges, selection, deletion and
background.

## Consequences

- The full Svelte Flow interaction surface is in scope: rubber-band selection,
  multi-selection, connect-by-drag and connect-by-click, edge reconnection, node
  resizing, keyboard navigation and nudging.
- Read-only viewing is a strict subset and comes for free — but it is not the
  driver, so we do not optimise the API for it.
- An AI/agent graph explorer is a natural future application of the same
  primitives (streaming node/edge updates, live re-layout) and remains possible.
- The library is still designed as a reusable component, not as an application
  framework; the host owns the surrounding chrome (sidebars, headers, status
  bars).
