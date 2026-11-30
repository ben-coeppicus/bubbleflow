package render

import (
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/ben-coeppicus/bubbleflow/core"
)

// overlays.go — the things drawn on top of the graph.

// drawOverlays draws the selection rectangle and the live connection line.
func (r *Renderer) drawOverlays(canvas *lipgloss.Canvas, snapshot core.Snapshot) {
	r.drawSelectionRect(canvas, snapshot)
	r.drawConnectionLine(canvas, snapshot)
}

// drawSelectionRect draws the rubber-band rectangle.
//
// The engine keeps the rectangle's anchor, but the renderer is told where it
// ended through the snapshot's gesture state.
func (r *Renderer) drawSelectionRect(canvas *lipgloss.Canvas, snapshot core.Snapshot) {
	rect, ok := snapshot.SelectionRect()
	if !ok || rect.IsEmpty() {
		return
	}

	style := styleOf(r.theme.SelectionRect)

	top := int(rect.Y)
	bottom := int(rect.Y+rect.Height) - 1
	left := int(rect.X)
	right := int(rect.X+rect.Width) - 1

	for x := left; x <= right; x++ {
		setCell(canvas, x, top, r.glyphs.backgroundLineH, style)
		setCell(canvas, x, bottom, r.glyphs.backgroundLineH, style)
	}
	for y := top; y <= bottom; y++ {
		setCell(canvas, left, y, r.glyphs.backgroundLineV, style)
		setCell(canvas, right, y, r.glyphs.backgroundLineV, style)
	}
}

// drawConnectionLine draws the live connection preview.
func (r *Renderer) drawConnectionLine(canvas *lipgloss.Canvas, snapshot core.Snapshot) {
	state := snapshot.ConnectionState()
	if !state.InProgress {
		return
	}

	style := r.theme.ConnectionLine
	switch {
	case state.IsValid == nil:
		// The pointer is not over a handle.
	case *state.IsValid:
		style = style.Inherit(r.theme.ConnectionValid)
	default:
		style = style.Inherit(r.theme.ConnectionInvalid)
	}

	from := snapshot.Viewport().Project(state.From)
	to := snapshot.Viewport().Project(state.To)

	mask := newEdgeMask()
	mask.walkSegment(from, to)

	for key := range mask.cardinal {
		glyph, ok := mask.glyphFor(key[0], key[1], r.glyphs)
		if !ok {
			continue
		}
		setCell(canvas, key[0], key[1], glyph, styleOf(style))
	}
	for key := range mask.diagonal {
		glyph, ok := mask.glyphFor(key[0], key[1], r.glyphs)
		if !ok {
			continue
		}
		setCell(canvas, key[0], key[1], glyph, styleOf(style))
	}
}

// ansiWidth returns the display width of a string.
func ansiWidth(s string) int {
	return ansi.StringWidth(s)
}
