// Package render draws a bubbleflow graph into a cell canvas.
//
// The renderer is a pure function of a snapshot, a canvas size and a theme:
// the same inputs always produce the same output. That is what makes the
// golden-file tests possible, and it is why the renderer never reads the
// clock or any global state.
//
// # Layers
//
// The graph is drawn in the order Svelte Flow uses: the background pattern,
// then the edges, then the nodes, then the overlays, and finally the chrome.
// Edges therefore pass beneath the nodes, exactly as they do in the browser.
//
// The chrome — the panels, the toolbars and the controls — is composited as
// [lipgloss.Layer] values in a [lipgloss.Compositor]. The compositor knows
// where every piece of chrome is, so a pointer event can be resolved against
// it: that is how a click on a toolbar button reaches the host instead of
// starting a node drag.
//
// # The outer layout
//
// The library draws the canvas and nothing else: no header, no footer and no
// status bar. The host composes those around the flow (REQ-CHROME-042).
//
// # The options
//
// The renderer is configured on its own, with [Options]. The knobs that only
// the renderer reads — the background, the glyph set, the culling — live
// here. The knobs the engine reads live in [engine.Options].
//
// The controls are the exception: the engine has to know which buttons exist,
// because they are keyboard focus targets, so their settings live in
// [engine.ControlsOptions] and reach the renderer through the snapshot.
package render
