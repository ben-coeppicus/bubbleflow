package render

import (
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/bencoeppicus/bubbleflow/core"
)

// chrome.go — the panels and the controls.
//
// A panel is content: it produces the lines that belong in a block of the
// canvas. The renderer draws them, so a panel needs no drawing code of its own.

// PanelContent is a block of content placed on the canvas.
//
// The panels package implements it, and so can a host.
type PanelContent interface {
	// ID identifies the panel.
	ID() string

	// Position is where the panel sits.
	Position() core.PanelPosition

	// Lines returns the panel's content for a snapshot.
	Lines(snapshot core.Snapshot) []string
}

// SetPanels replaces the panels the renderer draws.
func (r *Renderer) SetPanels(panels []PanelContent) {
	r.panels = panels
}

// drawPanels draws the panels on top of the graph.
func (r *Renderer) drawPanels(canvas *lipgloss.Canvas, snapshot core.Snapshot) {
	for _, panel := range r.panels {
		if panel == nil {
			continue
		}

		lines := panel.Lines(snapshot)
		if len(lines) == 0 {
			continue
		}

		r.drawPanel(canvas, panel.Position(), lines)
	}
}

// drawPanel draws a block of lines in a bordered box at a position.
func (r *Renderer) drawPanel(canvas *lipgloss.Canvas, position core.PanelPosition, lines []string) {
	width := 0
	for _, line := range lines {
		if w := ansiWidth(line); w > width {
			width = w
		}
	}
	width += 2
	height := len(lines) + 2

	x, y := panelOrigin(position, width, height, canvas.Width(), canvas.Height())
	if x < 0 || y < 0 {
		return
	}

	style := r.theme.Panel.
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Width(width - 2).
		Height(height - 2)

	box := style.Render(joinLines(lines))

	area := uv.Rectangle{
		Min: uv.Position{X: x, Y: y},
		Max: uv.Position{X: x + width, Y: y + height},
	}
	uv.NewStyledString(box).Draw(canvas, area)
}

// panelOrigin returns the top-left corner of a panel of the given size at a
// position on a canvas of the given size.
func panelOrigin(position core.PanelPosition, width, height, canvasWidth, canvasHeight int) (int, int) {
	switch position {
	case core.PanelTopLeft:
		return 0, 0
	case core.PanelTopCenter:
		return (canvasWidth - width) / 2, 0
	case core.PanelTopRight:
		return canvasWidth - width, 0
	case core.PanelBottomLeft:
		return 0, canvasHeight - height
	case core.PanelBottomCenter:
		return (canvasWidth - width) / 2, canvasHeight - height
	case core.PanelBottomRight:
		return canvasWidth - width, canvasHeight - height
	case core.PanelCenterLeft:
		return 0, (canvasHeight - height) / 2
	case core.PanelCenterRight:
		return canvasWidth - width, (canvasHeight - height) / 2
	}
	return 0, 0
}

// joinLines joins the lines of a panel.
func joinLines(lines []string) string {
	out := ""
	for i, line := range lines {
		if i > 0 {
			out += "\n"
		}
		out += line
	}
	return out
}
