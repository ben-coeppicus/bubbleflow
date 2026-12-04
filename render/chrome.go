package render

import (
	"charm.land/lipgloss/v2"
	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
)

// chrome.go — the panels, the toolbars and the controls.
//
// A panel is content: it produces the lines that belong in a block of the
// canvas. The renderer draws them, so a panel needs no drawing code of its own.
//
// The chrome is composited rather than painted onto the canvas, so that the
// renderer knows where every piece of it is: a pointer event can then be
// resolved against it, and a click on a toolbar button reaches the host
// instead of starting a node drag (REQ-CHROME-040).

// PanelContent is a block of content placed on the canvas.
//
// The panels package implements it, and so can a host.
type PanelContent interface {
	// ID identifies the panel.
	ID() string

	// Position is where the panel sits.
	Position() model.PanelPosition

	// Lines returns the panel's content for a snapshot.
	Lines(snapshot engine.Snapshot) []string
}

// Toolbar is a block of content anchored to an element.
//
// A toolbar is drawn next to the node or edge it belongs to, and is flipped so
// that it stays within the canvas (REQ-CHROME-030, REQ-CHROME-031,
// REQ-CHROME-032, REQ-RENDER-062).
type Toolbar struct {
	// ID identifies the toolbar. It is what a pointer event is resolved
	// against, so that the host knows which button was clicked.
	ID string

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
type ToolbarProvider func(snapshot engine.Snapshot) []Toolbar

// SetToolbars replaces the provider of the toolbars the renderer draws.
func (r *Renderer) SetToolbars(provider ToolbarProvider) {
	r.toolbars = provider
}

// StaticPanel is a panel with fixed content.
//
// It is the simplest thing a host can add: the lines do not change, so the
// panel is the same whatever the graph looks like (REQ-CHROME-021).
type StaticPanel struct {
	id       string
	position model.PanelPosition
	lines    []string
}

// NewStaticPanel returns a panel with the given content.
func NewStaticPanel(id string, position model.PanelPosition, lines []string) *StaticPanel {
	return &StaticPanel{id: id, position: position, lines: lines}
}

// ID identifies the panel.
func (p *StaticPanel) ID() string { return p.id }

// Position is where the panel sits.
func (p *StaticPanel) Position() model.PanelPosition { return p.position }

// Lines returns the panel's content.
func (p *StaticPanel) Lines(engine.Snapshot) []string { return p.lines }

// SetPanels replaces the panels the renderer draws.
func (r *Renderer) SetPanels(panels []PanelContent) {
	r.panels = panels
}

// Panels returns the panels the renderer draws.
func (r *Renderer) Panels() []PanelContent {
	return append([]PanelContent(nil), r.panels...)
}

// The z-indexes of the chrome layers. The panels are above the toolbars,
// which are above the controls, so that a panel is never hidden by a
// toolbar.
//
// A panel is a large opaque box and a control is a small one, so a panel
// that lands on a control hides less of the chrome than the other way round.
const (
	controlLayerZ = 1
	toolbarLayerZ = 2
	panelLayerZ   = 3
)

// chromeLayers returns the chrome of the frame, as composited layers.
func (r *Renderer) chromeLayers(snapshot engine.Snapshot) []*lipgloss.Layer {
	layers := make([]*lipgloss.Layer, 0, 8)
	layers = append(layers, r.controlLayers(snapshot)...)
	layers = append(layers, r.toolbarLayers(snapshot)...)
	layers = append(layers, r.panelLayers(snapshot)...)
	return layers
}

// panelLayers returns the panels as layers.
//
// A panel that would land on top of a panel that is already drawn is not
// drawn at all: two panels on top of each other are unreadable, and the
// first one is the one the host asked for first (REQ-CHROME-017).
func (r *Renderer) panelLayers(snapshot engine.Snapshot) []*lipgloss.Layer {
	layers := make([]*lipgloss.Layer, 0, len(r.panels))
	placed := make([]model.Rect, 0, len(r.panels))

	for _, panel := range r.panels {
		if panel == nil {
			continue
		}

		lines := panel.Lines(snapshot)
		if len(lines) == 0 {
			continue
		}

		width := 0
		for _, line := range lines {
			if w := ansiWidth(line); w > width {
				width = w
			}
		}
		width += 4
		height := len(lines) + 2

		// A panel larger than the canvas is clipped to it.
		if width > r.canvasWidth {
			width = r.canvasWidth
		}
		if height > r.canvasHeight {
			height = r.canvasHeight
		}
		if width < 2 || height < 2 {
			continue
		}
		if len(lines) > height-2 {
			lines = lines[:height-2]
		}

		x, y := panelOrigin(panel.Position(), width, height, r.canvasWidth, r.canvasHeight)
		if x < 0 || y < 0 {
			continue
		}

		// The panel is skipped when it would land on one that is already
		// drawn (REQ-CHROME-017).
		box := model.Rect{X: float64(x), Y: float64(y), Width: float64(width), Height: float64(height)}
		if overlapsAny(placed, box) {
			continue
		}
		placed = append(placed, box)

		content := boxContent(lines, width, height, r.theme.Panel)
		layers = append(layers, lipgloss.NewLayer(content).
			ID("panel:"+panel.ID()).
			X(x).Y(y).Z(panelLayerZ))
	}

	return layers
}

// overlapsAny reports whether the box overlaps any of the boxes.
func overlapsAny(boxes []model.Rect, box model.Rect) bool {
	for _, other := range boxes {
		if box.Intersects(other) {
			return true
		}
	}
	return false
}

// toolbarLayers returns the toolbars as layers.
//
// A toolbar is anchored above its element, and centred on it. When there is
// no room above, it is drawn below instead; and when it would hang off the
// right of the canvas, it is flipped to the left of its element.
//
// The flip is what keeps a toolbar within the canvas (REQ-CHROME-032).
func (r *Renderer) toolbarLayers(snapshot engine.Snapshot) []*lipgloss.Layer {
	if r.toolbars == nil {
		return nil
	}

	layers := make([]*lipgloss.Layer, 0, 4)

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

		if width > r.canvasWidth {
			width = r.canvasWidth
		}
		if height > r.canvasHeight {
			height = r.canvasHeight
		}
		if width < 2 || height < 2 {
			continue
		}

		// Above the element, and centred on it.
		x := int(anchor.X) + int(anchor.Width)/2 - width/2
		y := int(anchor.Y) - height

		// Below, if there is no room above.
		if y < 0 {
			y = int(anchor.Y) + int(anchor.Height)
		}

		// Flipped to the left of the element, if it would otherwise hang
		// off the right of the canvas.
		if x+width > r.canvasWidth {
			x = int(anchor.X) + int(anchor.Width) - width
		}

		// And within the canvas, whatever happens.
		if x < 0 {
			x = 0
		}
		if x+width > r.canvasWidth {
			x = r.canvasWidth - width
		}
		if x < 0 {
			x = 0
		}
		if y+height > r.canvasHeight {
			y = r.canvasHeight - height
		}
		if y < 0 {
			y = 0
		}

		id := toolbar.ID
		if id == "" {
			id = "toolbar:" + toolbar.NodeID + ":" + toolbar.EdgeID
		}

		box := boxContent(toolbar.Lines, width, height, r.theme.Toolbar)
		layers = append(layers, lipgloss.NewLayer(box).
			ID(id).
			X(x).Y(y).Z(toolbarLayerZ))
	}

	return layers
}

// toolbarAnchor returns the rectangle a toolbar is anchored to.
func (r *Renderer) toolbarAnchor(snapshot engine.Snapshot, toolbar Toolbar) (model.Rect, bool) {
	if toolbar.NodeID != "" {
		node, ok := snapshot.Node(toolbar.NodeID)
		if !ok {
			return model.Rect{}, false
		}
		return r.nodeRect(snapshot, node), true
	}

	if toolbar.EdgeID != "" {
		edge, ok := snapshot.Edge(toolbar.EdgeID)
		if !ok {
			return model.Rect{}, false
		}
		path, ok := r.edgePath(snapshot, edge)
		if !ok {
			return model.Rect{}, false
		}
		point := snapshot.Viewport().Project(path.LabelPos)
		return model.Rect{X: point.X, Y: point.Y, Width: 1, Height: 1}, true
	}

	return model.Rect{}, false
}

// boxContent renders a block of lines in a bordered box of an exact size.
//
// Lip Gloss's Width and Height are the box's total size, border included, so
// they are the size the box should be.
func boxContent(lines []string, width, height int, base lipgloss.Style) string {
	style := base.
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Width(width).
		Height(height)

	return style.Render(joinLines(lines))
}

// panelOrigin returns the top-left corner of a panel of the given size at a
// position on a canvas of the given size.
func panelOrigin(position model.PanelPosition, width, height, canvasWidth, canvasHeight int) (int, int) {
	switch position {
	case model.PanelTopLeft:
		return 0, 0
	case model.PanelTopCenter:
		return (canvasWidth - width) / 2, 0
	case model.PanelTopRight:
		return canvasWidth - width, 0
	case model.PanelBottomLeft:
		return 0, canvasHeight - height
	case model.PanelBottomCenter:
		return (canvasWidth - width) / 2, canvasHeight - height
	case model.PanelBottomRight:
		return canvasWidth - width, canvasHeight - height
	case model.PanelCenterLeft:
		return 0, (canvasHeight - height) / 2
	case model.PanelCenter:
		return (canvasWidth - width) / 2, (canvasHeight - height) / 2
	case model.PanelCenterRight:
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
