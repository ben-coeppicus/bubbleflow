package render

import (
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"github.com/ben-coeppicus/bubbleflow/core"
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

// Toolbar is a block of content anchored to an element.
//
// A toolbar is drawn next to the node or edge it belongs to, and is flipped so
// that it stays within the canvas.
type Toolbar struct {
	// NodeID is the node the toolbar belongs to.
	NodeID string

	// EdgeID is the edge the toolbar belongs to.
	EdgeID string

	// Lines are the toolbar's content.
	Lines []string
}

// ToolbarProvider produces the toolbars for a snapshot.
//
// A host that wants toolbars supplies one; the renderer draws whatever it
// returns.
type ToolbarProvider func(snapshot core.Snapshot) []Toolbar

// SetToolbars replaces the provider of the toolbars the renderer draws.
func (r *Renderer) SetToolbars(provider ToolbarProvider) {
	r.toolbars = provider
}

// drawToolbars draws the toolbars on top of the graph.
//
// A toolbar is anchored above its element, and centred on it. When there is no
// room above, it is drawn below instead; and when it would hang off the right
// of the canvas, it is flipped to the left of its element.
func (r *Renderer) drawToolbars(canvas *lipgloss.Canvas, snapshot core.Snapshot) {
	if r.toolbars == nil {
		return
	}

	for _, toolbar := range r.toolbars(snapshot) {
		if len(toolbar.Lines) == 0 {
			continue
		}

		anchor, ok := r.toolbarAnchor(snapshot, toolbar)
		if !ok {
			continue
		}

		// The box is the content, plus a cell of padding on each side,
		// plus the border.
		width := 0
		for _, line := range toolbar.Lines {
			if w := ansiWidth(line); w > width {
				width = w
			}
		}
		width += 4
		height := len(toolbar.Lines) + 2

		// Above the element, and centred on it.
		x := int(anchor.X) + int(anchor.Width)/2 - width/2
		y := int(anchor.Y) - height

		// Below, if there is no room above.
		if y < 0 {
			y = int(anchor.Y) + int(anchor.Height)
		}

		// Flipped to the left of the element, if it would otherwise hang
		// off the right of the canvas.
		if x+width > canvas.Width() {
			x = int(anchor.X) + int(anchor.Width) - width
		}

		// And within the canvas, whatever happens.
		if x < 0 {
			x = 0
		}
		if x+width > canvas.Width() {
			x = canvas.Width() - width
		}
		if x < 0 {
			x = 0
		}
		if y+height > canvas.Height() {
			y = canvas.Height() - height
		}
		if y < 0 {
			y = 0
		}

		r.drawBox(canvas, x, y, width, height, toolbar.Lines, r.theme.Toolbar)
	}
}

// toolbarAnchor returns the rectangle a toolbar is anchored to.
func (r *Renderer) toolbarAnchor(snapshot core.Snapshot, toolbar Toolbar) (core.Rect, bool) {
	if toolbar.NodeID != "" {
		node, ok := snapshot.Node(toolbar.NodeID)
		if !ok {
			return core.Rect{}, false
		}
		return r.nodeRect(snapshot, node), true
	}

	if toolbar.EdgeID != "" {
		edge, ok := snapshot.Edge(toolbar.EdgeID)
		if !ok {
			return core.Rect{}, false
		}
		path, ok := r.edgePath(snapshot, edge)
		if !ok {
			return core.Rect{}, false
		}
		point := snapshot.Viewport().Project(path.LabelPos)
		return core.Rect{X: point.X, Y: point.Y, Width: 1, Height: 1}, true
	}

	return core.Rect{}, false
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
	// The box is the content, plus a cell of padding on each side, plus
	// the border.
	width := 0
	for _, line := range lines {
		if w := ansiWidth(line); w > width {
			width = w
		}
	}
	width += 4
	height := len(lines) + 2

	x, y := panelOrigin(position, width, height, canvas.Width(), canvas.Height())
	if x < 0 || y < 0 {
		return
	}

	r.drawBox(canvas, x, y, width, height, lines, r.theme.Panel)
}

// drawBox draws a block of lines in a bordered box at an exact position.
func (r *Renderer) drawBox(canvas *lipgloss.Canvas, x, y, width, height int, lines []string, base lipgloss.Style) {
	if width < 2 || height < 2 {
		return
	}

	// Lip Gloss's Width and Height are the box's total size, border
	// included, so they are the size the box should be.
	style := base.
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Width(width).
		Height(height)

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
