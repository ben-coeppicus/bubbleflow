package render

import (
	"charm.land/lipgloss/v2"
	"github.com/ben-coeppicus/bubbleflow/model"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
)

// A lipgloss.Style is opaque: it does not expose its colours or attributes. To
// draw text cell by cell we therefore convert it once into a uv.Style, by
// rendering a single character into a scratch canvas and reading the style back
// out of the cell.

// inherit composes styles from the lowest precedence to the highest.
//
// [lipgloss.Style.Inherit] copies the argument's values onto the receiver
// *only where the receiver has none*, so the highest-precedence style has to
// be the receiver and the lowest has to be the last argument:
//
//	inherit(base, type, own) == own.Inherit(type.Inherit(base))
//
// Getting this the wrong way round silently drops every state style: the
// theme's border colour would win over the selection colour, and the selected
// node would look exactly like an unselected one.
func inherit(styles ...lipgloss.Style) lipgloss.Style {
	if len(styles) == 0 {
		return lipgloss.NewStyle()
	}

	result := styles[len(styles)-1]
	for i := len(styles) - 2; i >= 0; i-- {
		result = result.Inherit(styles[i])
	}
	return result
}

// styleOf converts a lipgloss style into the cell style ultraviolet uses.
//
// The conversion costs one ANSI round trip, so it is worth caching: the renderer
// converts each theme style once per render pass.
func styleOf(style lipgloss.Style) uv.Style {
	scratch := lipgloss.NewCanvas(1, 1)
	area := uv.Rectangle{Min: uv.Position{X: 0, Y: 0}, Max: uv.Position{X: 1, Y: 1}}
	uv.NewStyledString(style.Render("X")).Draw(scratch, area)

	if cell := scratch.CellAt(0, 0); cell != nil {
		return cell.Style
	}
	return uv.Style{}
}

// cell builds a cell holding a single rune.
func cell(r rune, style uv.Style) *uv.Cell {
	width := ansi.StringWidth(string(r))
	if width == 0 {
		width = 1
	}
	return &uv.Cell{
		Content: string(r),
		Width:   width,
		Style:   style,
	}
}

// setCell writes a glyph into the canvas.
//
// The write is clipped to the canvas bounds: a cell outside the canvas is
// dropped rather than written, so a node dragged off the screen cannot
// corrupt the buffer (REQ-RENDER-004).
func setCell(canvas *lipgloss.Canvas, x, y int, r rune, style uv.Style) {
	if x < 0 || y < 0 || x >= canvas.Width() || y >= canvas.Height() {
		return
	}
	canvas.SetCell(x, y, cell(r, style))
}

// fillRect fills a rectangle with a style.
//
// A cell with a background but no content is a space, so the rectangle shows the
// background colour.
func fillRect(canvas *lipgloss.Canvas, rect model.Rect, style uv.Style) {
	for y := int(rect.Y); y < int(rect.Y+rect.Height); y++ {
		for x := int(rect.X); x < int(rect.X+rect.Width); x++ {
			if x < 0 || y < 0 || x >= canvas.Width() || y >= canvas.Height() {
				continue
			}
			canvas.SetCell(x, y, &uv.Cell{
				Content: " ",
				Width:   1,
				Style:   style,
			})
		}
	}
}

// drawText writes a styled string at a position and returns the width it
// occupied.
//
// The text is truncated to maxWidth columns. Truncation is ANSI-aware, so a
// styled string is never cut in the middle of an escape sequence.
func drawText(canvas *lipgloss.Canvas, x, y int, text string, style lipgloss.Style, maxWidth int) int {
	if text == "" || maxWidth <= 0 {
		return 0
	}

	if ansi.StringWidth(text) > maxWidth {
		text = ansi.Truncate(text, maxWidth, "…")
	}

	width := ansi.StringWidth(text)
	if width <= 0 {
		return 0
	}

	area := uv.Rectangle{
		Min: uv.Position{X: x, Y: y},
		Max: uv.Position{X: x + width, Y: y + 1},
	}
	uv.NewStyledString(style.Render(text)).Draw(canvas, area)

	return width
}

// truncate shortens a string to a width, marking the cut with an ellipsis.
func truncate(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(text) <= width {
		return text
	}
	return ansi.Truncate(text, width, "…")
}
