// Package engine is the bubbleflow engine: the store that owns a graph, and
// the interaction state machine that manipulates it.
//
// The engine is the only mutable thing in the library. A host mutates the
// graph through the store's methods, observes it through the change stream,
// and draws it from a snapshot. It never holds a reference to the store's
// own collections (REQ-STORE-001, REQ-STORE-002).
//
// The engine has no dependency on Bubble Tea, on a terminal, or on a clock.
// It can be driven headlessly, which is what makes it testable and reusable
// from other TUI stacks.
//
// # The store
//
// [Store] owns the nodes, the edges, the selection, the keyboard focus, the
// viewport and the gesture in progress. It is safe for concurrent use: a host
// may mutate the graph from a background goroutine while the interface thread
// reads it.
//
// Every mutation is published as a [ChangeSet], which is how a host knows
// what the graph did without owning it (REQ-STORE-003). Handlers run outside
// the lock, so a handler may call back into the store (REQ-STORE-004).
//
// # The snapshot
//
// [Snapshot] is an immutable copy of the store, taken for drawing. It shares
// nothing with the store: a later change to the graph cannot change a
// snapshot that was already taken, and a host cannot write through a
// snapshot into the store.
//
// # The options
//
// [Options] configures the engine, and [DefaultOptions] is the baseline. The
// rules for merging a partially-specified Options are written out on the
// type itself.
//
// # What is not here
//
// The drawing lives in the render package, the standard panels in the panels
// package, and the Bubble Tea adapter in the tea package. The data the
// engine works on lives in the model package.
package engine
