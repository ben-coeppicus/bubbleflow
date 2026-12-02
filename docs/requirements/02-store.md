# Batch 02 — Store & state

**Status:** Agreed v1.0
**Area:** `STORE`
**Depends on:** ADR-0002 (uncontrolled store + change stream), ADR-0001 (package split)

The `engine.Store` is the single source of truth for a graph. This batch specifies
its ownership model, its mutation surface, its notification model, and its
concurrency guarantees.

---

## 1. Ownership

### REQ-STORE-001 — One store owns the graph

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall provide exactly one `*engine.Store` type that owns the node collection, the edge collection, the selection, the keyboard focus, the viewport and the interaction state. |
| **Rationale** | Splitting state across structures is the classic source of desynchronisation bugs. Svelte Flow solves this with a context/provider; Go solves it with a pointer. |
| **Acceptance** | `engine.NewStore(engine.Options{})` returns a usable store. There is no other type that owns graph state. `tea.Model` and `render.Renderer` hold a `*Store` reference, never a copy of the data. |
| **Edge cases** | A `nil` store is a programming error; the adapter shall return an error rather than panic. |

### REQ-STORE-002 — The host mutates through the store

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The host application shall mutate graph state exclusively through `Store` methods, and shall never hold a reference to the store's internal collections. |
| **Rationale** | ADR-0002 fixes the *uncontrolled* model: the store owns the data, the host issues commands. |
| **Acceptance** | `Nodes()` and `Edges()` return copies (or read-only views that cannot mutate). Mutating a returned `Node` value does not affect the store. |
| **Edge cases** | `Nodes()` returns a snapshot; a caller may mutate the returned slice freely. |

### REQ-STORE-003 — Change stream

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The store shall emit a `ChangeSet` describing every mutation, containing fine-grained `[]Change` entries for nodes and edges, plus the resulting selection, focus and viewport. |
| **Rationale** | ADR-0002: the store owns the state but still publishes a change stream, so hosts can observe *what* changed (for diffing, persistence, analytics) without owning the state. |
| **Acceptance** | `store.OnChange(func(model.ChangeSet){...})` fires once per mutation batch. The `ChangeSet` contains the specific `Change` values produced by that batch, not the whole graph. |
| **Edge cases** | A mutation that changes nothing (e.g. `UpdateNode` with an identity function) shall not emit a change set. |
| **Notes** | Undo/redo is explicitly left to the host: the change stream is the substrate a host builds it on (Q-13). |

### REQ-STORE-004 — Callbacks fire outside the lock

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | All store callbacks shall be invoked after the store's internal lock has been released. |
| **Rationale** | A callback that re-enters the store (e.g. calls `SetNodes` from inside `OnChange`) would deadlock with a naive mutex implementation. |
| **Acceptance** | Calling `store.SetNodes(...)` from within an `OnChange` callback completes without deadlock. |
| **Edge cases** | Callbacks are invoked in registration order. |

### REQ-STORE-004a — Listeners can be removed

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `OnChange` and `OnError` shall return an `unsubscribe` function that detaches the listener. |
| **Rationale** | A host that swaps views, tears down a panel or reloads a document needs to detach a stale callback. Fire-and-forget listeners leak. |
| **Acceptance** | After calling the returned function, the listener is not invoked again. Calling it twice is safe. |
| **Edge cases** | Unsubscribing from inside a callback is safe. |

### REQ-STORE-004b — Explicit batching

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The store shall provide `Batch(fn func())`; mutations performed inside it shall produce a **single** change set. |
| **Rationale** | Without batching, a loop updating a hundred nodes fires a hundred callbacks and a hundred renders. The host controls the granularity; the library never coalesces on a hidden timer. |
| **Acceptance** | `store.Batch(func(){ store.UpdateNode("a", …); store.UpdateNode("b", …) })` emits one change set containing both changes. |
| **Edge cases** | Batches may nest; the outermost batch wins. A mutation outside any batch emits its own change set as usual. A panic inside a batch propagates, but the mutations that already happened are kept and emitted. |

### REQ-STORE-005 — Concurrency safety

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The store shall be safe for concurrent use: reads and writes from multiple goroutines shall not race. |
| **Rationale** | Hosts will naturally mutate the graph from a background goroutine (a data source streaming updates) while the UI thread renders. |
| **Acceptance** | The race detector reports no races under `go test -race` with concurrent readers and writers. The store uses a `sync.RWMutex`. |
| **Edge cases** | Callbacks are dispatched on the goroutine that performed the mutation, outside the lock. |

### REQ-STORE-006 — Revision counter

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | The store shall maintain a monotonically increasing `Revision uint64`, incremented on every mutation that changes state. |
| **Rationale** | The renderer needs to know whether anything changed so it can skip a redundant frame; the host can use it to detect external changes. |
| **Acceptance** | `store.Revision()` increases after each effective mutation and stays the same after a no-op mutation. |
| **Edge cases** | The revision is not persisted across restarts. |

### REQ-STORE-007 — Options merge group by group

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The store shall merge each option group against the defaults independently: a group whose fields are all zero shall take the default group in full, and a group that is mentioned shall be taken as written. |
| **Rationale** | A partially-specified `Options` used to be taken literally as a whole, so naming one group silently switched off every default-on behaviour in the others: `Options{Viewport: {MinZoom: 0.5}}` turned dragging, connecting and the mouse off. The failure was silent, which is the worst kind. |
| **Acceptance** | `engine.NewStore(engine.Options{Viewport: engine.ViewportOptions{MinZoom: 0.5}})` keeps `Nodes.Draggable`, `Interaction.EnableMouse`, `Interaction.ConnectionRadius` and the rest at their defaults. `engine.NewStore(engine.Options{})` is still the defaults in full. |
| **Edge cases** | A boolean cannot be told apart from "unset", so a group whose booleans are all zero inherits the defaults. To turn a default-on behaviour off the host starts from `engine.DefaultOptions()` and sets the field to false. |
| **Notes** | The zoom fields are the exception inside a mentioned group: a zero `MinZoom`, `MaxZoom`, `ZoomStep` or `WheelZoomStep` is not a usable value, so it takes the default. |

---

## 2. Node and edge collections

### REQ-STORE-010 — Reading

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The store shall expose `Nodes() []Node`, `Edges() []Edge`, `Node(id string) (Node, bool)` and `Edge(id string) (Edge, bool)`. |
| **Rationale** | The read surface every host needs. |
| **Acceptance** | `Nodes()` returns nodes in insertion order (stable). `Node("missing")` returns `(_, false)`. |
| **Edge cases** | `Nodes()` on an empty store returns an empty non-nil slice. |

### REQ-STORE-011 — Wholesale replacement

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `SetNodes([]Node)` and `SetEdges([]Edge)` shall replace the corresponding collection wholesale, preserving the relative order of ids that already existed. |
| **Rationale** | Svelte Flow's `bind:nodes` semantics: the host hands over the whole collection. |
| **Acceptance** | After `SetNodes`, the store contains exactly the given nodes. A node that was present before and is present now keeps its position in the collection ordering, even if it moved in the input slice. |
| **Edge cases** | Duplicate ids in the input are rejected with an error and the collection is left unchanged. |

### REQ-STORE-012 — Incremental mutation

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The store shall provide `AddNode`, `UpdateNode`, `RemoveNode`, `RemoveNodes`, `AddEdge`, `UpdateEdge`, `RemoveEdge`. `UpdateNode`/`UpdateEdge` take a `func(*Node)`/`func(*Edge)` mutator. |
| **Rationale** | The mutator-function form avoids the classic Go problem of "get a copy, modify it, put it back", which silently drops concurrent changes. |
| **Acceptance** | `store.UpdateNode("a", func(n *model.Node){ n.Position.X += 5 })` moves the node. The mutator runs while the store's lock is held, so it may read the current state. |
| **Edge cases** | `UpdateNode` on an unknown id returns an error and changes nothing. The mutator must not retain the pointer beyond the call. |

### REQ-STORE-013 — Removing a node removes its edges

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Removing a node shall also remove every edge whose `Source` or `Target` is that node, in the same change set. |
| **Rationale** | Svelte Flow does the same; dangling edges are never useful. |
| **Acceptance** | After `RemoveNode("a")`, no edge references `"a"`. The change set contains the node removal *and* the edge removals. |
| **Edge cases** | `RemoveNodes` with several ids removes all incident edges in one batch. |

### REQ-STORE-014 — Edge creation validation

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `AddEdge` shall accept an edge whose endpoints reference unknown nodes, but shall mark it dangling, exclude it from rendering, and report it once via `OnError`. |
| **Rationale** | A host may add nodes and edges in any order, or stream a partial graph. Rejecting the edge outright would be hostile. |
| **Acceptance** | `store.AddEdge(model.Edge{ID: "e", Source: "missing", Target: "b"})` succeeds; the edge is in `Edges()` but not rendered; `OnError` fired once for it. |
| **Edge cases** | If the missing node is added later, the edge becomes live automatically and is rendered without further intervention. |

### REQ-STORE-015 — Edge id generation

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | `AddEdge` shall generate an id for an edge whose `ID` is empty, using a deterministic scheme derived from its endpoints (e.g. `a:source→b:target`), and shall ensure uniqueness by appending a counter on collision. |
| **Rationale** | Svelte Flow's `addEdge` generates an id when one is not supplied; hosts should not have to. |
| **Acceptance** | `store.AddEdge(model.Edge{Source: "a", Target: "b"})` produces an edge with a non-empty id. Adding the same edge twice produces two distinct ids. |
| **Edge cases** | Generated ids are stable for a given endpoint pair, so the same logical edge is not duplicated silently. |

---

## 3. Selection and focus

### REQ-STORE-020 — Selection is a pair of id sets

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The store shall maintain a `Selection` consisting of a set of node ids and a set of edge ids, exposed via `Selection()` and `SetSelection(nodeIDs, edgeIDs []string)`. |
| **Rationale** | Svelte Flow's `onSelectionChange` reports nodes and edges separately. |
| **Acceptance** | `SetSelection([]string{"a"}, []string{"e"})` selects one node and one edge. Ids that do not exist are ignored (not an error). |
| **Edge cases** | Selecting an edge does not imply selecting its endpoints. |

### REQ-STORE-021 — Selection is derived, not stored twice

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A node's or edge's `Selected` field shall reflect the store's selection, and setting `Selected` on a node or edge through an update shall update the selection. |
| **Rationale** | Two sources of truth for selection would inevitably disagree. Svelte Flow keeps `selected` on the node; we keep the set as the source and mirror it onto the elements. |
| **Acceptance** | `store.UpdateNode("a", func(n *model.Node){ n.Selected = true })` results in `Selection().Nodes` containing `"a"`. |
| **Edge cases** | Removing a selected node removes it from the selection in the same change set. |

### REQ-STORE-022 — Selection operations

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The store shall provide `SelectAll()`, `ClearSelection()`, `AddSelectedNodes(ids)`, `AddSelectedEdges(ids)`, `UnselectNodesAndEdges()`. |
| **Rationale** | These mirror Svelte Flow's imperative API (`useSvelteFlow()`). |
| **Acceptance** | `SelectAll()` selects every node and every edge. `ClearSelection()` empties both. |
| **Edge cases** | `SelectAll` on an empty store is a no-op and emits no change set. |

### REQ-STORE-023 — Keyboard focus is distinct from selection

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The store shall maintain a separate `FocusedID string` identifying the element that has keyboard focus, independent of the selection. |
| **Rationale** | Svelte Flow distinguishes focus (Tab cycling) from selection (Enter). Conflating them makes keyboard navigation impossible. |
| **Acceptance** | `store.SetFocused("a")` sets focus without changing the selection. `FocusedID()` returns the focused element's id. |
| **Edge cases** | Focus may be on a node or an edge. Removing the focused element clears the focus. |

---

## 4. Viewport ownership

### REQ-STORE-030 — The store owns the viewport

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The store shall own the current `Viewport` and expose `Viewport()`, `SetViewport(Viewport)`. |
| **Rationale** | The viewport is shared state between the interaction layer and the renderer. |
| **Acceptance** | `SetViewport` clamps `Zoom` into `[MinZoom, MaxZoom]` before storing. |
| **Edge cases** | `SetViewport` with a `Zoom` of 0 is clamped to `MinZoom`. |

### REQ-STORE-031 — Viewport changes are observable

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Every effective viewport change shall appear in the emitted `ChangeSet`, and shall additionally fire the `OnMove`/`OnMoveStart`/`OnMoveEnd` callbacks. |
| **Rationale** | Svelte Flow distinguishes "the viewport moved" (a continuous gesture) from "the viewport was set" (a programmatic change). |
| **Acceptance** | `store.SetViewport(v)` fires `OnMove` once. A drag gesture fires `OnMoveStart` once, `OnMove` many times, `OnMoveEnd` once. |
| **Edge cases** | Setting the viewport to its current value fires no callback. |

*(Detailed viewport behaviour — fit, zoom, pan, extents — is specified in
[03-viewport.md](03-viewport.md).)*

---

## 5. Interaction state

### REQ-STORE-040 — The store owns the gesture state machine

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The store shall own the state of the in-progress gesture (idle, dragging nodes, panning, rubber-band selecting, connecting, reconnecting, resizing) and shall expose it read-only. |
| **Rationale** | The gesture must be known to the renderer (to draw the rubber band, the connection line, the resize highlight) and to the event layer (to interpret the next pointer event). |
| **Acceptance** | `store.Gesture()` returns the current gesture state. During a connection, `store.ConnectionState()` reports the source, the current pointer position and the hovered target. |
| **Edge cases** | There is exactly one gesture at a time. |

### REQ-STORE-041 — Pointer events are the only input

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The gesture state machine shall be driven exclusively by `model.PointerEvent` values, never by Bubble Tea types. |
| **Rationale** | This is what makes the engine testable without a terminal and reusable from another TUI stack. |
| **Acceptance** | `store.HandlePointer(model.PointerEvent{Kind: model.PointerDown, X: 10, Y: 5, Button: model.MouseLeft})` drives a gesture. No `tea.*` type appears in the `model` or the `engine` package. |
| **Edge cases** | The `model` and `engine` packages' import graphs contain no dependency on `charm.land/bubbletea/v2`. |

### REQ-STORE-042 — Pointer coordinates are screen cells

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `model.PointerEvent` shall carry the pointer position in **screen space**, in cells, and the store shall convert to flow space internally. |
| **Rationale** | Terminals report cell coordinates; converting once, inside the store, keeps every consumer consistent. |
| **Acceptance** | A pointer event at screen `(10,5)` is compared against node rectangles transformed by the current viewport. |
| **Edge cases** | With `Zoom == 0` (impossible after clamping) the conversion yields the viewport origin. |

---

## 6. Errors

### REQ-STORE-050 — Errors are reported, not panicked

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The store shall never panic as a result of host input. Programming errors (nil arguments, misuse) shall be reported through Go's `panic` only where the Go idiom demands it (e.g. a nil receiver); all data errors shall be returned or routed to `OnError`. |
| **Rationale** | REQ-QUAL-001. A TUI that crashes mid-gesture loses the user's work. |
| **Acceptance** | Adding a duplicate id, removing an unknown id, adding a malformed edge — all return an error or fire `OnError`; none panic. |
| **Edge cases** | `OnError` itself must not be allowed to crash the store; a panic in a user callback propagates to the caller (the host's problem). |

### REQ-STORE-051 — Error identity

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | Store errors shall be distinguishable with `errors.Is`, using sentinel values such as `model.ErrNotFound`, `model.ErrDuplicateID`, `model.ErrInvalid`. |
| **Rationale** | Hosts need to branch on error kinds without string matching. |
| **Acceptance** | `errors.Is(err, model.ErrDuplicateID)` is true for a duplicate-id rejection. |

---

## 7. Lifecycle

### REQ-STORE-060 — Reset

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The store shall provide `Reset()` returning it to its initial state (empty collections, empty selection, no focus, default viewport), keeping its registered renderers, options and callbacks. |
| **Rationale** | Hosts need to swap between documents (e.g. different workflow files) without recreating the adapter. |
| **Acceptance** | After `Reset()`, `Nodes()` is empty, `Selection()` is empty, `FocusedID()` is empty, and the viewport is the initial viewport. |

### REQ-STORE-061 — Initialisation event

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The store shall fire `OnInit` exactly once, after the first successful render, so hosts can measure or fit the graph. |
| **Rationale** | Svelte Flow's `oninit`. Hosts commonly call `fitView` from it. |
| **Acceptance** | The `tea` adapter fires `OnInit` after the first `View()` is produced. Calling `fitView` from `OnInit` works. |
| **Edge cases** | `OnInit` fires even if the graph is empty. |

---

## 8. Traceability

| Requirement | Svelte Flow equivalent |
| --- | --- |
| REQ-STORE-001 | `<SvelteFlowProvider/>` + the reactive store |
| REQ-STORE-002 | `bind:nodes` / `bind:edges` |
| REQ-STORE-003 | `onNodesChange` / `onEdgesChange` changeset stream |
| REQ-STORE-004 | (new — re-entrancy safety) |
| REQ-STORE-005 | (new — Go concurrency) |
| REQ-STORE-006 | (new — frame caching) |
| REQ-STORE-007 | (new — option merging) |
| REQ-STORE-010 | `useNodes()` / `useEdges()` / `useNode(id)` / `useEdge(id)` |
| REQ-STORE-011 | `bind:nodes` |
| REQ-STORE-012 | `addEdge`, `updateNode` |
| REQ-STORE-013 | Svelte Flow's node deletion cascades to edges |
| REQ-STORE-014 | Svelte Flow warns on dangling edges |
| REQ-STORE-015 | `addEdge()` id generation |
| REQ-STORE-020 | `useOnSelectionChange()`, `onSelectionChange` |
| REQ-STORE-021 | `Node.selected` / `Edge.selected` |
| REQ-STORE-022 | `useSvelteFlow()`: `unselectNodesAndEdges`, `addSelectedNodes`, `addSelectedEdges` |
| REQ-STORE-023 | `nodesFocusable`, `edgesFocusable`, focus cycling |
| REQ-STORE-030 | `viewport` prop / `useSvelteFlow().setViewport` |
| REQ-STORE-031 | `onMove`, `onMoveStart`, `onMoveEnd` |
| REQ-STORE-040 | internal to Svelte Flow; surfaced via `useConnection()` |
| REQ-STORE-041 | (new — architecture) |
| REQ-STORE-042 | (new — cells) |
| REQ-STORE-050 | `onFlowError` |
| REQ-STORE-051 | (new — Go idiom) |
| REQ-STORE-060 | (new) |
| REQ-STORE-061 | `oninit` |

---

## 9. Confirmed defaults

Confirmed 2026-11-30.

| Item | Value | Note |
| --- | --- | --- |
| One store per flow | yes | A host composes several stores; there is no multi-graph store. |
| Concurrency | `sync.RWMutex` | The store is safe for concurrent use. |
| Callbacks | fired outside the lock | A handler may re-enter the store. |
| `Nodes()` / `Edges()` | return copies | Mutating the result does not affect the store. |
| Selection storage | source of truth is the id sets | `Selected` on an element mirrors the set. |
| Generated edge ids | `source:handle→target:handle`, with a counter on collision | |
| Error style | sentinels, `errors.Is`-compatible | `ErrNotFound`, `ErrDuplicateID`, `ErrInvalid`. |
| `OnInit` | fires after the first render | |

## 10. Open questions blocking this batch

None. Every question that touched this batch has been answered (Q-04, Q-13,
Q-16, Q-18).

## 11. Revision log

| Version | Date | Change |
| --- | --- | --- |
| v0.1 | 2026-11-30 | Initial batch. |
| v0.2 | 2026-11-30 | Defaults confirmed; one store per flow. |
| v0.3 | 2026-11-30 | Q-13 resolved (undo/redo left to the host). Added REQ-STORE-004a (unsubscribe) and REQ-STORE-004b (explicit batching). |
| v1.0 | 2026-12-01 | The parent chain is resolved once per change, a cyclic parent is rejected, and a group is deleted with its subtree. |
