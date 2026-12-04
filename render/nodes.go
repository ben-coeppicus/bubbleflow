package render

import (
	"math"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/ben-coeppicus/bubbleflow/model"
	uv "github.com/charmbracelet/ultraviolet"
)

// nodes.go — drawing a node.
//
// A node is drawn as a box: a lipgloss border around the node's content. The
// whole box is rendered as one styled string and drawn in a single pass, which
// keeps the border's colours and the node's background consistent.

// nodeContent builds the text inside a node's frame.
//
// The content is a title line followed by the body lines, drawn inside the
// border (REQ-RENDER-022).
//
// The title is the node's label; the body lines follow. Everything is truncated
// to the interior width, because a terminal layout cannot afford to grow.
//
// A group is a container: it carries a title and nothing else (REQ-SUB-010).
func nodeContent(node model.Node, interiorWidth, maxRows int, theme Theme) []string {
	entry := theme.nodeTheme(node.Type)

	lines := make([]string, 0, len(node.Lines)+1)

	if node.Label != "" {
		lines = append(lines, truncate(node.Label, interiorWidth))
	}
	if !isGroupNode(node) {
		for _, line := range node.Lines {
			lines = append(lines, truncate(line, interiorWidth))
		}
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

// isGroupNode reports whether a node is a group: a container for other nodes.
func isGroupNode(node model.Node) bool {
	return node.Type == model.GroupType
}

// drawNode draws a node into the canvas.
//
// The node's rect is in screen space. A node type with a registered renderer
// draws itself; everything else uses the standard frame.
//
// The node is drawn as a rectangle of its effective size, with the border its
// type asks for (REQ-RENDER-020, REQ-RENDER-021).
//
// The node's own style wins; the type's style and the theme fill in the rest
// (REQ-RENDER-025). A selected node takes the theme's selected style, and a
// focused node carries the focus indicator as well (REQ-RENDER-026).
//
// showText says whether the node's content is drawn: below the text zoom
// threshold only the frame is drawn (REQ-RENDER-070).
func (r *Renderer) drawNode(canvas *lipgloss.Canvas, node model.Node, rect model.Rect, theme Theme, focused, showText bool) {
	width := int(math.Round(rect.Width))
	height := int(math.Round(rect.Height))
	if width < 1 || height < 1 {
		return
	}

	entry := theme.nodeTheme(node.Type)

	// A type the renderer does not know falls back to the default, and is
	// reported once (REQ-RENDER-023).
	if node.Type != "" && !model.IsBuiltInNodeType(node.Type) {
		if _, ok := r.nodeRenderers[node.Type]; !ok {
			r.warnOnce("node", node.Type)
		}
	}

	// The node's own style wins; the theme fills in the rest.
	style := inherit(theme.Node, entry.Style, node.Style)

	if node.Selected {
		style = inherit(style, theme.NodeSelected)
	}
	if focused {
		style = inherit(style, theme.NodeFocused)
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

	// A registered renderer draws the node itself.
	if fn, ok := r.nodeRenderers[node.Type]; ok {
		result := fn(NodeRenderContext{Node: node, Rect: rect, Theme: theme})

		if result.NoFrame {
			// The content is drawn on its own, without a frame: the
			// style's own border would otherwise frame it anyway.
			for i, line := range result.Lines {
				if i >= height {
					break
				}
				drawText(canvas, int(rect.X), int(rect.Y)+i, line, withoutBorder(style), width)
			}
			return
		}

		content := styleLines(result.Lines, node, interior, rows, theme, focused)
		box := style.
			Border(r.borderFor(entry)).
			Padding(0, padding).
			Width(width).
			Height(height).
			Render(strings.Join(content, "\n"))

		drawBox(canvas, box, rect, width, height)
		return
	}

	var content []string
	if showText {
		content = nodeContent(node, interior, rows, theme)
	} else {
		content = make([]string, maxInt(rows, 1))
	}

	// A node too small for a border degrades to its content.
	if width < 2 || height < 2 {
		for i, line := range content {
			if i >= height {
				break
			}
			drawText(canvas, int(rect.X), int(rect.Y)+i, line, style, width)
		}
		return
	}

	// Lip Gloss's Width and Height both include the border, so they are set
	// to the node's full size.
	style = style.
		Border(r.borderFor(entry)).
		Padding(0, padding).
		Width(width).
		Height(height)

	drawBox(canvas, style.Render(strings.Join(content, "\n")), rect, width, height)
}

// withoutBorder returns a style with no frame.
//
// A renderer that opts out of the frame draws its content on the canvas, and
// the theme's own border must not frame it anyway.
func withoutBorder(style lipgloss.Style) lipgloss.Style {
	return style.
		UnsetBorderStyle().
		UnsetBorderTop().
		UnsetBorderRight().
		UnsetBorderBottom().
		UnsetBorderLeft()
}

// borderFor returns the frame a node type is drawn with.
//
// The built-in types use rounded corners, and a group uses square corners and
// a lighter border (REQ-RENDER-021).
//
// The ASCII glyph set cannot draw box-drawing characters, so it uses its own
// frame (REQ-QUAL-043).
func (r *Renderer) borderFor(entry NodeTheme) lipgloss.Border {
	if r.glyphs.ascii {
		return asciiBorder
	}
	if entry.Border != (lipgloss.Border{}) {
		return entry.Border
	}
	return lipgloss.RoundedBorder()
}

// drawBox draws a rendered box into the canvas at a rect.
func drawBox(canvas *lipgloss.Canvas, box string, rect model.Rect, width, height int) {
	area := uv.Rectangle{
		Min: uv.Position{X: int(rect.X), Y: int(rect.Y)},
		Max: uv.Position{X: int(rect.X) + width, Y: int(rect.Y) + height},
	}
	uv.NewStyledString(box).Draw(canvas, area)
}

// styleLines applies the title and body styles to a set of content lines.
func styleLines(lines []string, node model.Node, interiorWidth, maxRows int, theme Theme, focused bool) []string {
	entry := theme.nodeTheme(node.Type)

	styled := make([]string, 0, len(lines))
	for i, line := range lines {
		line = truncate(line, interiorWidth)
		if i == 0 && node.Label != "" {
			title := entry.Title.Inherit(theme.NodeTitle)
			if focused {
				title = inherit(theme.Focus, title)
			}
			styled = append(styled, title.Render(line))
			continue
		}
		styled = append(styled, entry.Body.Inherit(theme.NodeBody).Render(line))
	}

	if len(styled) == 0 {
		styled = append(styled, "")
	}
	if maxRows > 0 && len(styled) > maxRows {
		styled = styled[:maxRows]
	}

	return styled
}

// drawHandlesFor draws a node's handles.
//
// Handles are only drawn when they are relevant: the node is hovered, selected
// or focused, or a connection is in progress (REQ-RENDER-051).
//
// A handle is drawn on the cell of the node's border at the position its side
// and offset give (REQ-RENDER-052), with the source and target styles
// (REQ-RENDER-053).
func (r *Renderer) drawHandlesFor(canvas *lipgloss.Canvas, node model.Node, rect model.Rect, theme Theme, g glyphs, visible bool) {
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
		if handle.Type == model.HandleSource {
			glyph = g.handleSource
			style = sourceStyle
		}

		setCell(canvas, int(screen.X), int(screen.Y), glyph, style)
	}
}

// maxInt returns the larger of two ints.
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
