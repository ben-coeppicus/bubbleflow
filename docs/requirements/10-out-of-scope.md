# Batch 10 — Explicit non-goals

**Status:** Agreed v1.0
**Area:** `OUT`

The features we are deliberately **not** implementing. Writing these down is as
important as writing the requirements: it stops scope creep and gives users a
clear answer.

Each entry records *why not*, *what to do instead*, and *when it might change*.

---

### REQ-OUT-001 — Automatic layout algorithms

| | |
| --- | --- |
| **Level** | Won't (for v1) |
| **Decision** | We shall not implement a graph layout engine (a dagre or ELK equivalent). |
| **Why not** | Svelte Flow does not ship one either — users bring dagre or ELK. Layout is a large, separate problem with its own quality bar, and a mediocre one would be worse than none. |
| **Instead** | A `model.Layout` interface: `Layout(nodes []Node, edges []Edge) ([]Node, error)`. Users can plug in `github.com/dominikbraun/graph`, or their own. We may ship one simple layered layout later as a convenience, clearly marked as such. |
| **Might change if** | Users repeatedly struggle to integrate an external layout. |

### REQ-OUT-002 — Image export (PNG, SVG)

| | |
| --- | --- |
| **Level** | Won't (for v1) |
| **Decision** | We shall not export the graph as an image. |
| **Why not** | A terminal cannot rasterise to PNG without an extra dependency, and SVG export is a serialisation concern rather than a graph concern. |
| **Instead** | `engine.WriteText` produces a plain-text tree (REQ-QUAL-032). We already compute SVG-compatible path geometry, so an SVG exporter is a small future addition. |
| **Might change if** | SVG export is requested repeatedly — it would be roughly a day of work given the path maths. |

### REQ-OUT-003 — Whiteboard features

| | |
| --- | --- |
| **Level** | Won't |
| **Decision** | We shall not implement freehand drawing, lasso selection or an eraser. |
| **Why not** | These are whiteboard features, not graph features. Svelte Flow's whiteboard examples are showcases of possibility, not core API. |
| **Instead** | Nothing. |

### REQ-OUT-004 — Real-time collaboration

| | |
| --- | --- |
| **Level** | Won't (for v1) |
| **Decision** | We shall not implement collaborative editing or CRDTs. |
| **Why not** | Multi-user editing is a whole product, and the transport and conflict-resolution choices are the host's. |
| **Instead** | The fine-grained change stream (REQ-STORE-003) and the snapshot-only callback model (REQ-EVENT-002) are the substrate a CRDT layer could sit on. |
| **Might change if** | We build an agent-graph explorer where several processes update one graph. |

### REQ-OUT-005 — Touch and pinch gestures

| | |
| --- | --- |
| **Level** | Won't |
| **Decision** | We shall not implement touch or pinch-zoom gestures. |
| **Why not** | Terminals have no touch input. |
| **Instead** | Wheel zoom and keyboard zoom cover the same needs. |

### REQ-OUT-006 — Rendering to a browser, image or video

| | |
| --- | --- |
| **Level** | Won't |
| **Decision** | We shall not render the graph outside the terminal. |
| **Why not** | Out of scope for a terminal library. |
| **Instead** | `vhs` and `freeze` can capture the terminal externally. |

### REQ-OUT-007 — ARIA and screen-reader annotations

| | |
| --- | --- |
| **Level** | Won't |
| **Decision** | We shall not emit ARIA roles, labels or screen-reader descriptions. |
| **Why not** | Terminals have no accessibility tree, so ARIA attributes would be decorative fiction. |
| **Instead** | A complete keyboard model (REQ-QUAL-030) and a plain-text export of the graph (REQ-QUAL-032). |
| **Notes** | Svelte Flow's `ariaLabel`, `ariaRole` and `<A11yDescriptions/>` have no terminal analogue and are deliberately absent. |

### REQ-OUT-008 — Scaling text with zoom

| | |
| --- | --- |
| **Level** | Won't |
| **Decision** | We shall not scale glyphs with the zoom level. |
| **Why not** | Terminals cannot scale text. Any attempt would produce unreadable output. |
| **Instead** | Node frames scale; text is drawn at 1× and hidden below a zoom threshold (ADR-0005, REQ-RENDER-070). |

### REQ-OUT-009 — True vector graphics

| | |
| --- | --- |
| **Level** | Won't |
| **Decision** | We shall not use the Kitty graphics protocol, Sixel or iTerm2 inline images to draw edges or nodes. |
| **Why not** | It would break the promise that the library works in any terminal, over SSH, with no true colour and no graphics support. |
| **Instead** | Box-drawing glyphs, with an optional Braille (2×4 sub-cell) edge renderer for smoother curves (REQ-RENDER-039). |

### REQ-OUT-010 — A plugin system

| | |
| --- | --- |
| **Level** | Won't |
| **Decision** | We shall not build a plugin loader or marketplace. |
| **Why not** | Go interfaces *are* the extension mechanism. A plugin system would add a runtime dependency and a versioning problem for no benefit. |
| **Instead** | The `NodeRenderer` / `EdgeRenderer` / `Layout` registries (REQ-RENDER-023, REQ-RENDER-040, REQ-OUT-001). |

### REQ-OUT-011 — The minimap

| | |
| --- | --- |
| **Level** | Won't |
| **Decision** | We shall not implement a minimap. |
| **Why not** | It duplicates what the zoomed-out canvas already shows (ADR-0005: below the text threshold, the canvas degrades into a schematic overview of the whole graph). A minimap would be a second, smaller copy of the same information, competing for screen space with the graph itself. |
| **Instead** | Zoom out to see the whole graph. The background grid gives the scale reference a minimap would provide. |
| **Might change if** | Users find that zoomed-out framing is insufficient on very large graphs — in which case a *host-owned* minimap could be built on the public panel API (REQ-CHROME-020). |
| **Notes** | Recorded 2026-11-30 at the user's request. Affects batch 04's layer order, batch 07, `design/rendering.md` §6 and `design/architecture.md` §6. |

### REQ-OUT-012 — Sub-cell text rendering

| | |
| --- | --- |
| **Level** | Won't |
| **Decision** | We shall not render text at sub-cell resolution (half-block, braille text). |
| **Why not** | It is unreadable and conflicts with the edge rendering. |
| **Instead** | Text at 1×; the frame and edges may use braille. |

### REQ-OUT-013 — Node content measurement by the library

| | |
| --- | --- |
| **Level** | Won't |
| **Decision** | The library shall not measure rendered content to determine a node's size. |
| **Why not** | Terminals cannot measure text; a "measurement" would be an estimate that silently disagrees with what was drawn. |
| **Instead** | Sizes are declared (ADR-0004), or reported by the node's own renderer (REQ-RENDER-024). |
| **Notes** | Svelte Flow's `measured` field exists because the DOM reports its own size. |

---

## Additional candidates considered

| Candidate | Decision | Note |
| --- | --- | --- |
| Diffing/merging two graph documents | Deferred | A natural extension of the change stream. |
| Node-level animation / transitions | Deferred | ADR-0005 covers the viewport; per-node animation is extra. |
| Import from Mermaid / Graphviz DOT | Deferred | Needs a parser; `x/exp` has JSON/TOML helpers but not DOT. |
| Time-travel debugging of a graph | Won't | Out of scope. |
| A "command palette" | Host-owned | The panel API (REQ-CHROME-020) is enough for the host to build one. |
| Terminal bell on invalid actions | Deferred | Cheap to add; not specified yet. |

---

## Revision log

| Version | Date | Change |
| --- | --- | --- |
| v0.1 | 2026-11-30 | Initial batch. The minimap was removed from the feature set (REQ-OUT-011). SVG export confirmed out of scope; plain-text export added to batch 09. |
| v1.0 | 2026-12-01 | The `Layout` seam is in place, so that a host can plug in a layout engine. |
