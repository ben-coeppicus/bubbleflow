package render

import (
	"strings"

	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/bencoeppicus/bubbleflow/core"
)

// nodes.go — drawing a node.
//
// A node is drawn as a box: a lipgloss border around the node's content. The
// whole box is rendered as one styled string and drawn in a single pass, which
// keeps the border's colours and the node's background consistent.

// nodeContent builds the text inside a node's frame.
//
// The title is the node's label; the body lines follow. Everything is truncated
// to the interior width, because a terminal layout cannot afford to grow.
func nodeContent(node core.Node, interiorWidth, maxRows int, theme Theme) []string {
	entry := theme.nodeTheme(node.Type)

	lines := make([]string, 0, len(node.Lines)+1)

	if node.Label != "" {
		lines = append(lines, truncate(node.Label, interiorWidth))
	}
	for _, line := range node.Lines {
		lines = append(lines, truncate(line, interiorWidth))
	}
	if len(lines) == 0 {
		lines = append(lines, "")
	}
	if maxRows > 0 && len(lines) > maxRows {
		lines = lines[:maxRows]
	}

	// Style the first line as the title.
	for i := range lines {
		if i == 0 && node.Label != "" {
			lines[i] = entry.Title.Inherit(theme.NodeTitle).Render(lines[i])
			continue
		}
		lines[i] = entry.Body.Inherit(theme.NodeBody).Render(lines[i])
	}

	return lines
}

// drawNode draws a node into the canvas.
//
// The node's rect is in screen space.
func (r *Renderer) drawNode(canvas *lipgloss.Canvas, node core.Node, rect core.Rect, theme Theme, focused bool) {
	width := int(rect.Width)
	height := int(rect.Height)
	if width < 2 || height < 2 {
		return
	}

	entry := theme.nodeTheme(node.Type)

	// The node's own style wins; the theme fills in the rest.
	style := node.Style.Inherit(theme.Node)
	style = style.Inherit(entry.Style)

	if node.Selected {
		style = style.Inherit(theme.NodeSelected)
	}
	if focused {
		style = style.Inherit(theme.NodeFocused)
	}

	padding := theme.NodePadding
	if padding < 0 {
		padding = 0
	}

	// The border takes one cell on each side, and the padding one more.
	interior := width - 2 - 2*padding
	if interior < 0 {
		interior = 0
	}
	rows := height - 2 - 2*padding
	if rows < 0 {
		rows = 0
	}
	content := nodeContent(node, interior, rows, theme)

	// Lip Gloss's Width and Height both include the border, so they are set
	// to the node's full size.
	style = style.
		Border(entry.Border).
		Padding(0, padding).
		Width(width).
		Height(height)

	box := style.Render(strings.Join(content, "\n"))

	area := uv.Rectangle{
		Min: uv.Position{X: int(rect.X), Y: int(rect.Y)},
		Max: uv.Position{X: int(rect.X) + width, Y: int(rect.Y) + height},
	}
	uv.NewStyledString(box).Draw(canvas, area)
}

// drawHandles draws a node's handles.
//
// Handles are only drawn when they are relevant: the node is hovered, selected
// or focused, or a connection is in progress.
func (r *Renderer) drawHandles(canvas *lipgloss.Canvas, node core.Node, rect core.Rect, theme Theme, g glyphs, visible bool) {
	if !visible {
		return
	}

	sourceStyle := styleOf(theme.Handle)
	targetStyle := styleOf(theme.HandleTarget)

	for _, handle := range node.EffectiveHandles() {
		position := node.HandlePosition(handle)
		screen := r.viewport.Project(position)

		glyph := g.handleTarget
		style := targetStyle
		if handle.Type == core.HandleSource {
			glyph = g.handleSource
			style = sourceStyle
		}

		setCell(canvas, int(screen.X), int(screen.Y), glyph, style)
	}
}
