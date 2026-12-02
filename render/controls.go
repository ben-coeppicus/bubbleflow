package render

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/charmbracelet/x/ansi"
)

// controls.go — the zoom, fit-view and lock buttons.
//
// The controls are the discoverable alternative to the keyboard: the same
// actions, one click away. Each button is its own layer, so that a pointer
// event can be resolved to the button that was clicked (REQ-CHROME-011).
//
// Every button is drawn as a one-cell glyph in a button of the same width, so
// that the stack is a column of equal-sized buttons (REQ-CHROME-010,
// REQ-CHROME-016).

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

	// The buttons are as wide as their widest glyph, plus a cell of padding
	// on each side, so that a glyph never overflows the button it is drawn
	// in (REQ-CHROME-016).
	buttonWidth := controlButtonWidth(buttons)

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

		content := style.Render(controlContent(button.Glyph, buttonWidth))
		layers = append(layers, lipgloss.NewLayer(content).
			ID(button.ID).
			X(buttonX).Y(buttonY).Z(controlLayerZ))
	}

	return layers
}

// controlButtonWidth returns the width of the control buttons, in cells.
//
// The width is derived from the glyphs rather than hardcoded, so that every
// button is the same size and no glyph can stick out of its own button
// (REQ-CHROME-016).
func controlButtonWidth(buttons []controlButton) int {
	width := 0
	for _, button := range buttons {
		if w := ansi.StringWidth(string(button.Glyph)); w > width {
			width = w
		}
	}
	return width + 2
}

// controlContent returns a button's content: the glyph, centred in the
// button with the rest of the cells filled with spaces.
func controlContent(glyph rune, width int) string {
	glyphWidth := ansi.StringWidth(string(glyph))

	left := (width - glyphWidth) / 2
	if left < 0 {
		left = 0
	}
	right := width - glyphWidth - left
	if right < 0 {
		right = 0
	}

	return strings.Repeat(" ", left) + string(glyph) + strings.Repeat(" ", right)
}
