package render

import (
	"charm.land/lipgloss/v2"
	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/charmbracelet/x/ansi"
)

// overlays.go — the things drawn on top of the graph.

// drawOverlays draws the selection rectangle and the live connection line.
func (r *Renderer) drawOverlays(canvas *lipgloss.Canvas, snapshot engine.Snapshot) {
	r.drawSelectionRect(canvas, snapshot)
	r.drawConnectionLine(canvas, snapshot)
}

// drawSelectionRect draws the rubber-band rectangle.
//
// The rectangle is drawn with the theme's selection-rectangle style, while
// the rubber band is in progress (REQ-RENDER-060).
//
// The rectangle is in flow space, so it is projected before it is drawn.
func (r *Renderer) drawSelectionRect(canvas *lipgloss.Canvas, snapshot engine.Snapshot) {
	rect, ok := snapshot.SelectionRect()
	if !ok || rect.IsEmpty() {
		return
	}

	style := styleOf(r.theme.SelectionRect)

	topLeft := snapshot.Viewport().Project(model.Point{X: rect.X, Y: rect.Y})
	bottomRight := snapshot.Viewport().Project(model.Point{X: rect.X + rect.Width, Y: rect.Y + rect.Height})

	top := int(topLeft.Y)
	bottom := int(bottomRight.Y)
	left := int(topLeft.X)
	right := int(bottomRight.X)

	for x := left; x <= right; x++ {
		setCell(canvas, x, top, r.glyphs.selectionH, style)
		setCell(canvas, x, bottom, r.glyphs.selectionH, style)
	}
	for y := top; y <= bottom; y++ {
		setCell(canvas, left, y, r.glyphs.selectionV, style)
		setCell(canvas, right, y, r.glyphs.selectionV, style)
	}
}

// drawConnectionLine draws the live connection preview.
//
// While a connection is in progress a line is drawn from the source handle to
// the current pointer position, with the theme's connection style: the valid
// style over a target that would be accepted, and the invalid style over one
// that would be refused (REQ-RENDER-061).
func (r *Renderer) drawConnectionLine(canvas *lipgloss.Canvas, snapshot engine.Snapshot) {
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
