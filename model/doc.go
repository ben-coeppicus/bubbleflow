// Package model is the graph model of bubbleflow: the nodes, the edges, the
// geometry that positions them, and the vocabulary the rest of the library
// speaks.
//
// The package holds no state. A node is a value, an edge is a value, and the
// geometry is a function of them. Nothing here reads the clock, touches the
// terminal or reaches for a store, which is what makes the model easy to
// test and easy to reuse.
//
// # Coordinates
//
// Every coordinate in bubbleflow is expressed in *cells* — one cell is one
// character column — never in pixels. See [Point], [Rect] and [Viewport].
//
// # What is in here
//
//   - The graph: [Node], [Edge], [Handle], [Marker] and the geometry that
//     goes with them — [Bounds], [HandlePosition], the edge paths.
//   - The camera: [Viewport], [Extent], [Origin].
//   - The vocabulary: the key map and the key names ([KeyMap], [KeyMatches]),
//     the events ([EventHandlers]), the input events ([KeyEvent],
//     [PointerEvent]) and the enumerations ([Position], [HandleType],
//     [SelectionMode] and the rest).
//   - The rules that do not need a store: the draw order ([DrawOrder]), the
//     hidden nodes ([HiddenNodes]), the parent chain ([Resolve]) and the
//     validation ([ValidateNode], [ValidateParents]).
//
// The state lives in the engine package; the drawing lives in the render
// package. This package is what they share.
//
// # The store owns the graph
//
// A host mutates the graph through the engine's store and observes it
// through the change stream. The model is the data, not the API: a node
// handed out by the store is a copy, and changing it changes nothing
// (REQ-STORE-002).
package model
