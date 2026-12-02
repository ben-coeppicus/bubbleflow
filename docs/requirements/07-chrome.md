# Batch 07 — Chrome (background, controls, panels, toolbars)

**Status:** Agreed v1.3
**Area:** `CHROME`
**Depends on:** ADR-0007 (Compositor for chrome), batch 04 (rendering)

The fixed overlays that surround the graph, plus the decorations anchored to an
element.

> **The minimap has been removed from the feature set.** See
> [10-out-of-scope.md](10-out-of-scope.md) REQ-OUT-011.

---

## 1. Background

### REQ-CHROME-001 — The background pattern

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The renderer shall support a background pattern with variants `dots`, `lines` and `cross`. |
| **Rationale** | Svelte Flow's `<Background/>`. The grid gives the user a sense of scale and of the current zoom. |
| **Acceptance** | `dots` places a `·` at regular intervals; `lines` draws `│` and `─`; `cross` places `┼`-style marks at the intersections. |
| **Edge cases** | A gap below 2 produces a solid field; the gap is clamped to a minimum of 2. |

### REQ-CHROME-002 — The pattern is drawn in screen space

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The background pattern shall be defined in **screen** space, so its density stays constant as the viewport zooms. |
| **Rationale** | A flow-space pattern at low zoom degenerates into visual noise (every cell a dot). Screen space reads far better in a terminal. This is a deliberate divergence from Svelte Flow, where the pattern is in flow space and scales. |
| **Acceptance** | The pattern's cell spacing on screen is identical at zoom 0.5 and zoom 4. |
| **Edge cases** | None. The divergence is documented in the porting guide. |

### REQ-CHROME-003 — Pattern configuration

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The background shall be configurable with a variant, a gap in cells, a glyph size and a colour. |
| **Rationale** | Svelte Flow's `gap`, `size`, `color`, `offset`, `bgColor`, `variant`. |
| **Acceptance** | `Options.Background.Variant = BackgroundDots`, `Gap = 2`, `Color = …`. |
| **Edge cases** | A background with a background colour must preserve its padding past Lip Gloss's trailing-space trimming (REQ-RENDER-012). |

### REQ-CHROME-004 — The background is optional

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | With no background configured, the background layer shall draw nothing. |
| **Rationale** | Some hosts want a plain canvas. |
| **Acceptance** | The default is no background. |

---

## 2. Controls

### REQ-CHROME-010 — The control buttons

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The controls shall provide zoom-in, zoom-out, fit-view and lock buttons, each drawn as a glyph. |
| **Rationale** | Svelte Flow's `<Controls/>`. Discoverable alternatives to the keyboard. |
| **Acceptance** | The buttons are drawn as `⊕`, `⊖`, `⤢` and a lock glyph — `▣` when the graph is locked, `▢` when it is not — in a vertical or horizontal stack. Every glyph is one cell wide, so that the buttons are the same size (REQ-CHROME-016). |
| **Edge cases** | Individual buttons may be hidden via configuration. |

### REQ-CHROME-011 — Control actions

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Clicking a control button shall perform its action: zoom in, zoom out, fit the view, or toggle interactivity lock. |
| **Rationale** | The controls must do something. |
| **Acceptance** | Clicking zoom-in increases the viewport zoom by one step, anchored at the viewport centre. |

### REQ-CHROME-012 — Controls are keyboard-reachable

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The controls shall be reachable by keyboard focus and activatable with `Enter`, in addition to being clickable. |
| **Rationale** | The keyboard model must be complete on its own (Q-10). A mouse-only control is an accessibility hole. |
| **Acceptance** | Focus can be moved onto the controls and `Enter` activates the focused button. |
| **Edge cases** | The focus indicator is visible on the focused button. |
| **Notes** | The flow's focus model has two kinds of focus — *element* focus (nodes/edges) and *chrome* focus (buttons). Chrome focus is tracked separately, and is reached with `KeyMap.ChromeFocus` (`ctrl+g` by default) so that `Tab` still cycles the elements. See ADR-0015. |

### REQ-CHROME-013 — The lock button

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | The lock button shall toggle interactivity: while locked, no pointer gesture modifies the graph. |
| **Rationale** | Svelte Flow's `showInteractive` lock. Lets the user inspect a graph without accidental edits. |
| **Acceptance** | While locked, dragging a node does nothing; panning and zooming still work. |
| **Edge cases** | The lock state is shown by the button's glyph. |

### REQ-CHROME-014 — Control placement

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The controls shall be placeable in any of the nine panel positions. |
| **Rationale** | Svelte Flow's `position` prop. |
| **Acceptance** | The default is `bottom-left`. |

### REQ-CHROME-015 — Disabled controls are not focusable

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | When the controls are disabled, the engine shall offer no control button as a keyboard focus target. |
| **Rationale** | The renderer draws nothing when the controls are disabled, so a focus target the user cannot see is a keyboard trap: the focus lands on an invisible button. |
| **Acceptance** | With `Options.Chrome.Controls.Enabled` false, `Store.ControlIDs()` returns no ids and `Store.SetChromeFocus` refuses a control id. |
| **Edge cases** | The same holds for a single hidden button: a button that is not drawn is not a focus target. |

### REQ-CHROME-016 — The control buttons are the same size

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The control buttons shall be drawn at the same size, and a button's glyph shall not overflow it. |
| **Rationale** | The lock button used a padlock emoji, which is two cells wide. It made that button wider than the rest of the stack and pushed it out of the space the renderer gave it, so the stack was a column of buttons of different sizes. |
| **Acceptance** | Every control glyph is one cell wide; a button is its glyph plus a cell of padding; the width of a button is derived from the glyphs rather than hardcoded. |
| **Edge cases** | A glyph set that uses a wider glyph still produces a button that contains it, and the whole stack grows to the widest glyph. |
| **Notes** | The glyph sets are the place to change: `render/glyphs.go` holds one table per set. |

### REQ-CHROME-017 — The panels do not overlap each other

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The renderer shall not draw two panels on top of each other. |
| **Rationale** | A panel is an opaque box. Two of them on the same cells are unreadable: the user sees the top one and cannot tell that the other is there. On a canvas too small for every panel, the chrome has to choose. |
| **Acceptance** | A panel whose box overlaps a panel that is already drawn is not drawn. The panels are considered in the order they are given, so the first one wins. |
| **Edge cases** | A panel larger than the canvas is clipped to it, and the clipped box is the one that takes part in the overlap test. The controls are not panels: a panel may still be drawn over them, because a panel is a large box and a control is a small one. |

---

## 3. Panels

### REQ-CHROME-020 — Panel positions

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall support panels at the nine `PanelPosition` values: `top-left`, `top-center`, `top-right`, `bottom-left`, `bottom-center`, `bottom-right`, `center-left`, `center`, `center-right`. |
| **Rationale** | Svelte Flow's `<Panel/>`. |
| **Acceptance** | A panel placed at `bottom-right` is anchored to the canvas's bottom-right corner. |
| **Edge cases** | A panel larger than the canvas is clipped to it. |

### REQ-CHROME-021 — Panel content

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A panel shall render pre-composed lines supplied by the host, with configurable padding. |
| **Rationale** | A terminal panel is a block of text; the host decides what is in it. |
| **Acceptance** | `Panels.Add("help", PanelPositionBottomCenter, lines)` renders those lines at the bottom centre. |
| **Edge cases** | Content taller than the canvas is clipped from the bottom. |

### REQ-CHROME-022 — Standard panels ship with the library

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | The library shall ship standard panels: a **help bar** showing the current key bindings, a **node inspector** showing the focused node's properties, and a **node palette** listing the registered node types. |
| **Rationale** | The library ships standard node types and panels, and also provides a way for a consumer to supply their own. These three cover the most common needs out of the box. |
| **Acceptance** | `Options.Panels.EnableHelp` shows a help bar built from the key map; `EnableInspector` shows the focused node's fields; `EnablePalette` shows the registered node types. |
| **Edge cases** | Each standard panel can be disabled individually. |
| **Notes** | The help bar is generated from the `KeyMap`, so it can never drift from the actual bindings. |
| **Notes** | Confirmed 2026-11-30 (Q-24): a standard panel renders a Bubbles component's `View()` to a string and composites it as a layer. The component is **display-only**; the host owns the underlying model. Interactive Bubbles components (text input, text area) belong to the host, not to a panel. |

### REQ-CHROME-023 — Panels are replaceable

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A host shall be able to replace any standard panel by registering its own panel at the same position. |
| **Rationale** | The library ships defaults *and* an extension point; the consumer must be able to win. |
| **Acceptance** | Registering a panel at `bottom-center` replaces the standard help bar there. |
| **Edge cases** | Removing a host panel restores nothing — the standard one does not come back automatically. |

### REQ-CHROME-023a — Standard panels live in their own package

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The standard panels shall live in a `panels` package that depends on `model`, `engine` and `render`, not inside `render`. |
| **Rationale** | The panels are a distinct concern with their own tests; keeping them separate stops `render` from growing. |
| **Acceptance** | `github.com/ben-coeppicus/bubbleflow/panels` exports `NewHelpBar`, `NewInspector` and `NewPalette`. |
| **Notes** | `render` must not import `panels` — the dependency runs one way. |

### REQ-CHROME-024 — The help bar is generated from the key map

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The help bar's contents shall be derived from the active `KeyMap` and the current context. |
| **Rationale** | A hard-coded help text is a lie the moment the user rebinds a key. |
| **Acceptance** | Rebinding `Delete` changes the help bar's text. The help bar shows only the bindings that are meaningful in the current context (e.g. connect actions only while connecting). |

### REQ-CHROME-025 — The palette is driven by the node registry

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The node palette shall list the node types registered with the renderer, with their display names and descriptions. |
| **Rationale** | The palette and the registry cannot disagree if the palette reads the registry. |
| **Acceptance** | Registering a node type adds it to the palette. |
| **Edge cases** | Selecting a palette entry creates a node of that type at the viewport centre. The standard palette is *display-only* (see the notes on REQ-CHROME-022), so this is the host's job: a host that wants the palette to be interactive supplies its own panel. |

---

## 4. Toolbars

### REQ-CHROME-030 — Node toolbars

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | A node toolbar shall be drawn anchored to a selected or focused node, positioned above it by default. |
| **Rationale** | Svelte Flow's `<NodeToolbar/>`. Provides per-node actions. |
| **Acceptance** | Selecting a node shows its toolbar. |
| **Edge cases** | The toolbar is clipped to the canvas. |

### REQ-CHROME-031 — Edge toolbars

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | An edge toolbar shall be drawn anchored to a selected edge. |
| **Rationale** | Svelte Flow's `<EdgeToolbar/>`. |

### REQ-CHROME-032 — Toolbar flipping

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A toolbar shall flip to the opposite side of its anchor when it would otherwise extend beyond the canvas. |
| **Rationale** | Svelte Flow's toolbar flipping. |
| **Acceptance** | A toolbar on a node near the right edge is drawn to the node's left. |
| **Edge cases** | A toolbar wider than the canvas is clipped. |

### REQ-CHROME-033 — Toolbar content

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A toolbar shall render host-supplied content and shall be interactive by delegating its hit-testing to the host. |
| **Rationale** | Toolbars contain buttons; the library must not steal their clicks. |
| **Acceptance** | A click on a toolbar button does not start a node drag or clear the selection. |
| **Notes** | Chrome hit-testing uses `lipgloss.Compositor.Hit` (ADR-0007), so the toolbar is a layer with an id and its own hit region. The adapter resolves the chrome *before* the event reaches the engine, and hands the event to `tea.Options.OnToolbarClick`, so a click on a toolbar button reaches the host and does not start a drag or clear the selection. See ADR-0015. |

---

## 5. Composition

### REQ-CHROME-040 — Chrome is composited, not drawn in place

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Chrome shall be composed as `lipgloss.Layer` values in a `lipgloss.Compositor`, and drawn onto the canvas after the graph layers. |
| **Rationale** | ADR-0007. Chrome is rectangular text blocks at fixed screen positions; layers give us positioning and hit-testing for free. |
| **Acceptance** | `Compositor.Hit(x, y)` returns the chrome element under the pointer. |

### REQ-CHROME-041 — Chrome never occludes the graph unintentionally

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Chrome elements shall be drawn with an explicit background so graph content does not show through unreadably. |
| **Rationale** | A translucent control over a busy graph is unreadable. |
| **Acceptance** | The controls and panels have an opaque background by default. |
| **Edge cases** | A host may set a transparent background explicitly. |

### REQ-CHROME-042 — The host owns the outer layout

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall not draw a header, a footer or a status bar outside the canvas area. The host composes those around the flow. |
| **Rationale** | A host usually wants a sidebar, a header or its own status bar. The library owns the canvas, not the screen. |
| **Acceptance** | The flow renders into a region of the screen chosen by the host. |
| **Notes** | The optional help bar (REQ-CHROME-022) is a *panel inside* the canvas region, not an outer chrome element. |

---

## 6. Traceability

| Requirement | Svelte Flow equivalent |
| --- | --- |
| REQ-CHROME-001 | `<Background/>` |
| REQ-CHROME-002 | (new — screen space, a deliberate divergence) |
| REQ-CHROME-003 | `<Background/>` props |
| REQ-CHROME-004 | (new) |
| REQ-CHROME-010…017 | `<Controls/>` |
| REQ-CHROME-020…021 | `<Panel/>` |
| REQ-CHROME-022 | (new — standard panels) |
| REQ-CHROME-023 | (new — extension point) |
| REQ-CHROME-024 | (new) |
| REQ-CHROME-025 | (new) |
| REQ-CHROME-030…033 | `<NodeToolbar/>`, `<EdgeToolbar/>` |
| REQ-CHROME-040 | (new — ADR-0007) |
| REQ-CHROME-041 | (new) |
| REQ-CHROME-042 | (new) |
| — | `<MiniMap/>` — **removed**, see REQ-OUT-011 |

---

## 7. Confirmed defaults

Confirmed 2026-11-30.

| Item | Value | Note |
| --- | --- | --- |
| Background | off by default | Hosts often have their own chrome. |
| Background pattern space | screen space | A deliberate divergence from Svelte Flow. |
| Controls | on, `bottom-left`, vertical | |
| Lock button | shown | |
| Standard panels | all off by default | The host opts in. |
| Panel override | same position replaces the standard panel | |
| Standard panels package | `panels` | Depends on `model`, `engine` and `render`; `render` does not depend on it. |
| Panel padding | 1 cell | |
| Toolbar position | above the node | |
| Toolbar trigger | selected or focused | |
| Help bar | a panel inside the canvas region | The outer chrome belongs to the host. |

## 8. Open questions still blocking this batch

None. Every question that touched this batch has been answered (Q-08, Q-24,
Q-55, Q-56, Q-57, Q-64).

## 9. Revision log

| Version | Date | Change |
| --- | --- | --- |
| v0.1 | 2026-11-30 | Initial batch. The minimap was removed from the feature set. Answers incorporated: controls are keyboard-reachable; the library ships standard panels but consumers may replace them. |
| v0.2 | 2026-11-30 | Defaults confirmed. Standard panels moved to their own package. |
| v0.3 | 2026-11-30 | Q-24 resolved: panels render a Bubbles component's `View()` as a layer; interactive components belong to the host. |
| v1.0 | 2026-12-01 | The ninth panel position is `center`. The chrome has its own focus, reached with `ctrl+g`; the controls are composited as layers, so a pointer event is resolved against them before it reaches the engine. See ADR-0015. |
| v1.1 | 2026-12-02 | The control glyphs are one-cell icons: `⊕` and `⊖` for the zoom buttons, and `▣`/`▢` for the lock. The padlock emoji was two cells wide, so the lock button was wider than the rest of the stack. REQ-CHROME-016 makes the rule explicit: the buttons are the same size, and the width of a button is derived from its glyphs. See ADR-0020. |
| v1.2 | 2026-12-02 | The help bar truncates on a rune boundary rather than a byte boundary (REQ-CHROME-024). The bar's text holds a multi-byte separator, and a byte cut could leave an invalid character in it. |
| v1.3 | 2026-12-02 | The panels do not overlap each other: a panel that would land on a panel that is already drawn is not drawn (REQ-CHROME-017). On a canvas too small for every panel, the chrome chooses. |
