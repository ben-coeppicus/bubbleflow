# API stability

**Status:** Agreed v1.0
**Requirements:** REQ-QUAL-060 (semantic versioning), REQ-QUAL-061 (deprecation
policy)

This library is a dependency. A host writes code against `model`, `engine` and
`render` and expects it to keep working, so the rules below say what may change
and what may not.

## Semantic versioning

The module is versioned as `v1`. Its version follows
[semantic versioning](https://semver.org):

| Change | Version |
| --- | --- |
| A bug fix, a new exported function, a new option field | `v1.x.y` |
| A deprecated identifier, a new optional behaviour behind a flag | `v1.x.y` |
| A removed or renamed exported identifier, a changed signature, a changed default that alters behaviour | `v2.0.0` |

A **breaking change** is any of these:

- an exported identifier is removed or renamed;
- an exported function or method's signature changes;
- an exported type's fields change in a way a caller can observe;
- a documented default changes in a way that alters what a caller sees;
- a documented error stops being returned, or a new error is returned where
  none was.

The gate is `internal/apidiff`, which compares the exported API with a
committed baseline:

```sh
go run ./internal/apidiff/cmd/apidiff --check   # what CI runs
go run ./internal/apidiff/cmd/apidiff --accept  # accept a change
```

The comparison is done by `golang.org/x/exp/apidiff`, which type-checks both
trees and compares them object by object. It sees everything a caller can
see: a changed signature, a changed struct field, a changed constant value, a
removed identifier. The gate is deliberately stricter than that — it fails on
*any* change — so that every change to the public API is looked at by a
human. The report says which changes are breaking and which are not.

The baseline is a commit, named in `internal/apidiff/baseline.txt`. It has to
be a commit that *contains* the API it describes, so accepting a change is
two steps:

```sh
git commit -am "the change"                    # the API change
go run ./internal/apidiff/cmd/apidiff --accept  # record that commit
git commit -am "chore: accept the new baseline"
```

CI fails when the API has changed without the baseline being updated. That
is a reminder to *look* at the change, not an automatic judgement about it:
an addition is not a break, and a removal is.

## The deprecation policy

A deprecated identifier is marked in its doc comment:

```go
// Deprecated: use [Store.AddSelectedNodes] instead. It will be removed in
// v2.
```

The rules are:

1. A deprecated identifier keeps working for **at least one minor release**
   after it is deprecated.
2. A deprecated identifier is never removed in a patch release.
3. The deprecation notice names the replacement, if there is one.
4. The deprecation is recorded in the release notes.

Deprecating is not the same as removing. It is the middle step: the
identifier still works, but it warns.

## What a host may rely on

These are the promises the library makes. They are covered by the
requirements, and a change to any of them is a breaking change.

- The **cell** is the unit of geometry. Every public coordinate, size and
  distance is in cells, never in pixels (REQ-MODEL-002).
- The **store owns the state**. A host mutates the graph through the store
  and observes it through the change stream (REQ-STORE-001, REQ-STORE-003).
- The **renderer is a pure function** of the snapshot, the size and the
  theme. It never reads the clock or mutates the store (REQ-RENDER-002).
- **Callbacks run outside the lock**, so a handler may call back into the
  store (REQ-STORE-004, REQ-EVENT-004).
- **The keyboard is complete**: every action the pointer can perform is
  reachable from the keyboard (REQ-QUAL-030).
- **The zero Options is the defaults**, so `engine.NewStore(engine.Options{})`
  is a usable store (REQ-STORE-001).

## What is not promised

- The **internal representation** of a node or an edge. A host may read the
  fields, but a field that is not documented as part of the API may change
  within a minor release.
- **The order of a collection** that the requirements do not specify. The
  order of `Nodes()` is the insertion order, which is specified; the order of
  a map in a callback is not.
- **The exact glyphs** of a theme. A theme's colours and glyphs are the
  host's to change, and they change between minor releases as the library
  improves them.
