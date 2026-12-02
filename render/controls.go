package render

import (
	"charm.land/lipgloss/v2"
	"github.com/ben-coeppicus/bubbleflow/engine"
)

// controls.go — the zoom, fit-view and lock buttons.
//
// The controls are the discoverable alternative to the keyboard: the same
// actions, one click away. Each button is its own layer, so that a pointer
// event can be resolved to the button that was clicked (REQ-CHROME-011).

// controlButton is one button of the control stack.
type controlButton struct {
	// ID is the button's id, which is also the id of its layer.
	ID string

	// Glyph is the character the button draws.
	Glyph rune
}

// controlButtons returns the buttons the options ask for.
//
// The lock button's glyph shows whether the graph is locked, so that the state
// is visible without activating it (REQ-CHROME-013).
func controlButtons(snapshot engine.Snapshot, g glyphs) []controlButton {
	controls := snapshot.Options().Chrome.Controls

	var buttons []controlButton
	if controls.ShowZoom {
		buttons = append(buttons,
			controlButton{ID: engine.ControlZoomIn.ID(), Glyph: g.controlZoomIn},
			controlButton{ID: engine.ControlZoomOut.ID(), Glyph: g.controlZoomOut},
		)
	}
	if controls.ShowFitView {
		buttons = append(buttons,
			controlButton{ID: engine.ControlFitView.ID(), Glyph: g.controlFit},
		)
	}
	if controls.ShowLock {
		glyph := g.controlLock
		if snapshot.Interactive() {
			glyph = g.controlUnlock
		}
		buttons = append(buttons,
			controlButton{ID: engine.ControlLock.ID(), Glyph: glyph},
		)
	}
	return buttons
}

// controlLayers returns the control stack as layers.
func (r *Renderer) controlLayers(snapshot engine.Snapshot) []*lipgloss.Layer {
	opts := snapshot.Options()
	if !opts.Chrome.Controls.Enabled {
		return nil
	}

	buttons := controlButtons(snapshot, r.glyphs)
	if len(buttons) == 0 {
		return nil
	}

	// Each button is three cells wide, so that the glyph has a cell of
	// padding on each side.
	const buttonWidth = 3

	stackWidth := buttonWidth
	stackHeight := len(buttons)
	if !opts.Chrome.Controls.Vertical {
		stackWidth = buttonWidth * len(buttons)
		stackHeight = 1
	}

	x, y := panelOrigin(opts.Chrome.Controls.Position, stackWidth, stackHeight, r.canvasWidth, r.canvasHeight)
	if x < 0 || y < 0 {
		return nil
	}

	layers := make([]*lipgloss.Layer, 0, len(buttons))
	focused := snapshot.ChromeFocus()

	for i, button := range buttons {
		style := r.theme.Controls
		if button.ID == focused {
			style = inherit(r.theme.Focus, style)
		}

		buttonX := x
		buttonY := y
		if opts.Chrome.Controls.Vertical {
			buttonY = y + i
		} else {
			buttonX = x + i*buttonWidth
		}

		content := style.Render(" " + string(button.Glyph) + " ")
		layers = append(layers, lipgloss.NewLayer(content).
			ID(button.ID).
			X(buttonX).Y(buttonY).Z(controlLayerZ))
	}

	return layers
}
