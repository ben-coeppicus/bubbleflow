# ADR-0019 — The engine is split into `model` and `engine`

- **Status:** Accepted
- **Date:** 2026-12-02
- **Deciders:** ben-coeppicus
- **Supersedes:** ADR-0001 (the package decomposition)

## Context

ADR-0001 split the library into `core`, `render` and `tea`. The `core` package
grew to thirty-three source files and ten thousand lines, and it held two
quite different things:

1. the **graph model** — nodes, edges, handles, the geometry that positions
   them, the key map, the events, the input types;
2. the **engine** — the store that owns the graph, the interaction state
   machine that manipulates it, the options and the snapshot.

The split was invisible from the outside: every user of the library imported
`core` to touch one node, and every change to the model was a change to the
package that also held the state machine.

Three things had grown inside `core` that did not belong to either half:

- the **renderer-only options**: the background pattern, the glyph set, the
  culling and the text threshold were set on the *store's* options, so the
  engine carried settings it never read and the renderer read its
  configuration through the snapshot;
- the **dead options**: `Rendering.GlyphSet` (the renderer had its own),
  `Rendering.ZIndexMode` (never read at all), `Chrome.ShowToolbars` (never
  read), `Chrome.Background.Size` (never read) and
  `Nodes.DefaultWidth`/`DefaultHeight` (documented, never read — the model
  derives a node's size from its content);
- the **duplicate interfaces**: `panels.Panel` and `render.PanelContent` were
  structurally identical, and nothing stopped them from drifting apart.

The library was never published: there are no tags, and the module proxy
returns "not found" for both the old and the new module path. The public API
could therefore be reshaped freely, which is what made the split possible at
all.

## Decision

Two packages replace `core`:

- **`model`** — the graph model and the geometry. Nodes, edges, handles, the
  viewport, the edge paths, the key map, the events, the input types, and the
  rules that do not need a store: the draw order, the hidden nodes, the
  parent chain, the validation. It holds no state and reads no clock.
- **`engine`** — the state. The store, the interaction machine, the options,
  the snapshot.

The dependency runs one way: `engine` imports `model`. The renderer, the
panels and the adapter import both.

Three consequences of the split are decisions in their own right:

1. **The renderer owns its own options.** `render.Options` gained the
   background, the glyph set, the culling and the text threshold. The
   *controls* stayed in `engine.Options`, because the engine has to know which
   buttons exist: they are keyboard focus targets, and a focus target the
   user cannot see is a trap (REQ-CHROME-015).
2. **The panel position moved to `model`.** Both the engine and the renderer
   need it, and the renderer depends on the engine, so it cannot live in
   either of them.
3. **`panels.Panel` became an alias for `render.PanelContent`.** One
   interface, two names. The panels package already depends on the renderer
   (REQ-CHROME-023a), so nothing new was introduced.

`model` still imports `charm.land/lipgloss/v2`, because `Node.Style` and
`Edge.Style` are `lipgloss.Style` values (ADR-0003). Lip Gloss is pure Go
with no terminal dependency, so the "no Bubble Tea below the renderer" rule
still holds. Replacing those three fields with a library-owned style type was
considered and rejected: it would take away `lipgloss.Style` from hosts for
the sake of one dependency that is already there.

The dead options were removed, and the z-index mode with them: nothing read
it.

## Consequences

- A host that only describes graphs imports `model` and nothing else.
- The boundary is visible in the code: `model` has no `Store`, no lock and no
  clock, and a change to the engine cannot reach into the model.
- A few helpers that both halves needed became part of the model's public
  surface: `Node.Clone`, `Selection.Copy`, `ConnectionState.Clone`,
  `KeyEvent.Normalised`, `Resolve`, `ValidateNode`, `ValidateParents`,
  `CheckKeyMap`, `MatchRole`, `KeyMatches`, `Clamp` and `DefaultNodeSize`.
  They are public because the engine is a different package, not because they
  are meant to be called from outside.
- The public API changed in every package. The module was never published, so
  there is no compatibility promise to keep; the API gate's baseline was
  re-accepted with the split.
- The name `core` no longer exists. It was a word that meant "the important
  part", and after the split the important part is the engine.
