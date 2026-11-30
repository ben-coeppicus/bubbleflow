# ADR-0012 — Drawing into cells: Lip Gloss for boxes, Ultraviolet for glyphs

- **Status:** Accepted
- **Date:** 2026-11-30
- **Deciders:** ben-coeppicus

## Context

The renderer has to put a graph into a cell buffer. ADR-0007 settled the *target*
(`lipgloss.Canvas`); this ADR settles *how the pixels get there*.

Two facts about Lip Gloss v2 shape the answer:

1. **A `lipgloss.Style` is opaque.** It does not expose its colours or its
   attributes — there are no `GetForeground()`-style accessors. So we cannot ask a
   style what it looks like in order to draw it cell by cell.
2. **Lip Gloss's `Width` and `Height` both include the border.** A style with
   `Width(16)` and a border renders sixteen columns wide, border included. This is
   easy to get wrong, and getting it wrong makes every node the wrong size.

Ultraviolet, underneath, exposes the cell model directly: `uv.Cell` with a
`Content`, a `Width`, a `uv.Style` and a `uv.Link`. `uv.NewStyledString(s)` parses
an ANSI string into drawable cells, and `uv.NewContext(canvas)` writes text with a
style the caller supplies.

## Decision

### 1. Styles are converted once, by rendering a probe

```go
func styleOf(style lipgloss.Style) uv.Style {
    scratch := lipgloss.NewCanvas(1, 1)
    uv.NewStyledString(style.Render("X")).Draw(scratch, area)
    return scratch.CellAt(0, 0).Style
}
```

One ANSI round trip per style, cached for the render pass. After that, every
glyph can be written straight into a cell with a `uv.Style`.

### 2. Node boxes are rendered whole, by Lip Gloss

A node is a box: a border around some content. That is exactly what Lip Gloss is
for, so the node is built as one styled string and drawn in a single pass:

```go
box := style.Border(entry.Border).Padding(0, padding).Width(w).Height(h).Render(content)
uv.NewStyledString(box).Draw(canvas, area)
```

This keeps the border's colours, the node's background and the content's
styling consistent, and it gives us Lip Gloss's border shapes — rounded corners for
nodes, square corners for groups — for free.

Because `Width` and `Height` include the border, the renderer sets them to the
node's **full** size, and computes the content area itself as
`size - 2 (border) - 2 * padding`.

The padding has to be known to the renderer, so it lives in the theme as
`Theme.NodePadding` rather than inside the style, where it would be invisible.

### 3. Everything else is drawn cell by cell

Edges, handles, markers, the background pattern and the selection rectangle are
single glyphs with a style. Writing them cell by cell avoids an ANSI round trip
per glyph.

### 4. Edges are rasterised with direction masks

An edge arrives as a polyline in flow space. It is transformed to screen space
and walked cell by cell with Bresenham. Each cell records the set of directions
the line passes through:

- a cell in the middle of a horizontal run connects east and west, so its mask is
  `E|W` and it draws `─`;
- a cell where the line turns connects only the two directions it actually uses,
  so a right-then-down corner is `W|S` and draws `┐`.

The mask is looked up in a table of box-drawing glyphs. Diagonal connections are
kept in a separate mask, because a cell with a diagonal connection reads better
as a diagonal glyph whatever else it has — which is also how a rounded smoothstep
corner comes out as `╲`.

The junction table is per glyph set, so the ASCII set can use `+` and `-` and the
Nerd Font set can use its icons.

## Consequences

- A node's rendered size is exactly its declared size, which is what the hit
  testing and the bounds calculations assume.
- The renderer depends on `lipgloss/v2` and `ultraviolet` directly, and on
  `x/ansi` for width measurement and truncation.
- The theme must know the node padding, because the style cannot be asked.
- Styles are converted once per render pass; a renderer is not safe for
  concurrent use, but a *frame* is a value and may be shared.
- The edge glyph table is the one piece of genuinely fiddly logic in the
  renderer, so it has its own unit tests rather than being checked only through
  the golden pictures.
