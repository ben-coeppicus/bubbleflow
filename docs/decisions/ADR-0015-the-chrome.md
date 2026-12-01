# ADR-0015 — The chrome: controls, chrome focus and composited hit-testing

- **Status:** Accepted
- **Date:** 2026-12-01
- **Deciders:** ben-coeppicus

## Context

Svelte Flow draws a `<Controls/>` stack — zoom in, zoom out, fit view, and a
lock — next to the canvas. REQ-CHROME-010…014 require the same four buttons,
and two things beyond them:

1. the buttons must be **clickable**, so a pointer event has to be resolved
   against them;
2. they must be **reachable from the keyboard**, because the keyboard model
   has to stand on its own (REQ-QUAL-030).

The second is the awkward one. The flow already owns a *focus* — a node or an
edge — and the keyboard focus is `Tab`, `Shift+Tab`, `Enter`. The chrome needs
its own focus, or the two would fight over `Tab`.

The first is awkward for a different reason: a click that lands on a panel or a
toolbar must **not** reach the graph. A click on a toolbar button that starts
a node drag and clears the selection is not a toolbar button at all.

ADR-0007 settled the substrate: chrome is composed as `lipgloss.Layer` values
in a `lipgloss.Compositor`, which knows where every layer is and can answer
`Hit(x, y)`. The substrate was there; nothing used it.

## Decision

### 1. The chrome is a compositor, and the frame answers hits

The renderer builds the chrome — the panels, the toolbars and the controls —
as `lipgloss.Layer` values and composites them onto the canvas after the
graph. The compositor is kept on the frame:

```go
func (f *Frame) ChromeHit(x, y int) (string, bool)
```

A layer's id is what the host sees: `panel:help`, `toolbar:…`,
`control:zoom-in`. The adapter resolves a pointer event against the last
frame's compositor **before** the event reaches the engine, so a click on the
chrome never becomes a gesture.

### 2. The chrome has its own focus, reached with its own key

The element focus and the chrome focus are separate. `Tab` still cycles the
elements — the flow does not take `Tab` away from the host — and a dedicated
key, `ctrl+g` by default, moves the focus onto the chrome. From there the same
key cycles through the controls, and `Enter` activates the focused one.

The control's ids are the *same* ids the renderer gives the buttons' layers,
so the keyboard and the pointer can never disagree about what a button is.

### 3. The lock is a state of the store, not of the renderer

While the graph is locked, no pointer gesture changes it: no node moves, no
edge is created. Panning and zooming still work, because the point of the lock
is to *inspect* a graph, not to be unable to look at it.

The lock is `Store.SetInteractive(bool)`, and it is what the lock button
toggles. The button's glyph shows the state, so the lock is visible without
activating it.

### 4. The adapter resolves the chrome; the store does not

The engine knows nothing about panels and toolbars. The adapter asks the frame
what is under the pointer, and hands the event to the host's `OnChromeClick`
hook. Only a *control* falls through to the store, because a control's action
is the flow's own business.

## Consequences

- A click on a toolbar button reaches the host, and does not clear the
  selection (REQ-CHROME-033).
- The host can replace any piece of chrome by giving it the same id or the
  same position.
- The chrome costs a compositor per frame. It is cheap: the chrome is a
  handful of layers.
- `Tab` still belongs to the host. A flow that wants `Tab` for its own
  traversal can disable `KeyMap.FocusNext` as before.
- The `panels` package stays free of any drawing code: a panel produces
  lines, and the renderer draws them.
