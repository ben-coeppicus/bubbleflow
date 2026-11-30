// Package panels provides the standard chrome panels: the key-binding help bar,
// the node inspector and the node palette.
//
// A panel is content, not drawing: it produces the lines that belong in a block
// of the canvas. The renderer draws them, which keeps this package free of any
// drawing code and free of a dependency on the renderer.
//
// A host that wants different panels supplies its own; see
// [render.PanelContent].
package panels

import (
	"fmt"
	"strings"

	"github.com/ben-coeppicus/bubbleflow/core"
)

// Panel is a block of content placed on the canvas.
type Panel interface {
	// ID identifies the panel, so a host can replace it.
	ID() string

	// Position is where the panel sits on the canvas.
	Position() core.PanelPosition

	// Lines returns the panel's content for a given snapshot.
	Lines(snapshot core.Snapshot) []string
}

// ── The help bar ────────────────────────────────────────────────────────────

// HelpOptions configures the help bar.
type HelpOptions struct {
	// KeyMap is the key map the bar describes. It is the same map the flow
	// uses, so the bar can never drift from the real bindings.
	KeyMap core.KeyMap

	// Width is the maximum width of the bar, in cells. Zero means no
	// limit.
	Width int
}

// NewHelpBar returns the key-binding help bar.
func NewHelpBar(opts HelpOptions) Panel {
	return &helpBar{opts: opts}
}

type helpBar struct {
	opts HelpOptions
}

func (h *helpBar) ID() string                   { return "help" }
func (h *helpBar) Position() core.PanelPosition { return core.PanelBottomCenter }

func (h *helpBar) Lines(snapshot core.Snapshot) []string {
	keymap := h.opts.KeyMap
	if keymap.MoveStep == 0 {
		keymap = core.DefaultKeyMap()
	}

	bindings := []struct {
		keys  []string
		label string
	}{
		{keymap.FocusNext, "focus"},
		{keymap.MoveUp, "move"},
		{keymap.MultiSelect, "multi-select"},
		{keymap.SelectionBox, "box-select"},
		{keymap.Delete, "delete"},
		{keymap.ZoomIn, "zoom"},
		{keymap.FitView, "fit"},
	}

	parts := make([]string, 0, len(bindings))
	for _, binding := range bindings {
		if len(binding.keys) == 0 {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s %s", formatKeys(binding.keys), binding.label))
	}

	line := strings.Join(parts, " · ")
	if h.opts.Width > 0 && len(line) > h.opts.Width {
		line = line[:h.opts.Width]
	}

	return []string{line}
}

// formatKeys renders a list of key names compactly.
func formatKeys(keys []string) string {
	if len(keys) == 0 {
		return ""
	}
	if len(keys) == 1 {
		return keys[0]
	}
	return keys[0] + "/" + keys[len(keys)-1]
}

// ── The inspector ───────────────────────────────────────────────────────────

// Field is one row of the inspector.
type Field struct {
	// Label is the row's name.
	Label string

	// Value returns the row's value for a node.
	Value func(n core.Node) string
}

// InspectorOptions configures the inspector.
type InspectorOptions struct {
	// Fields are the rows the inspector shows. When it is empty the
	// inspector shows the node's id, type and label.
	Fields []Field
}

// NewInspector returns the node inspector.
func NewInspector(opts InspectorOptions) Panel {
	return &inspector{opts: opts}
}

type inspector struct {
	opts InspectorOptions
}

func (i *inspector) ID() string                   { return "inspector" }
func (i *inspector) Position() core.PanelPosition { return core.PanelCenterRight }

func (i *inspector) Lines(snapshot core.Snapshot) []string {
	focused := snapshot.FocusedID()
	if focused == "" {
		return []string{"no node focused"}
	}

	node, ok := snapshot.Node(focused)
	if !ok {
		return []string{"no node focused"}
	}

	fields := i.opts.Fields
	if len(fields) == 0 {
		fields = defaultFields()
	}

	lines := make([]string, 0, len(fields)+1)
	lines = append(lines, node.Label)
	if node.Label == "" {
		lines = append(lines, focused)
	}

	for _, field := range fields {
		value := ""
		if field.Value != nil {
			value = field.Value(node)
		}
		lines = append(lines, fmt.Sprintf("%s: %s", field.Label, value))
	}

	return lines
}

// defaultFields are the rows the inspector shows when the host does not
// describe its own.
func defaultFields() []Field {
	return []Field{
		{Label: "ID", Value: func(n core.Node) string { return n.ID }},
		{Label: "Type", Value: func(n core.Node) string { return n.Type }},
		{Label: "Label", Value: func(n core.Node) string { return n.Label }},
		{Label: "Position", Value: func(n core.Node) string {
			return fmt.Sprintf("%.0f, %.0f", n.Position.X, n.Position.Y)
		}},
	}
}

// ── The palette ─────────────────────────────────────────────────────────────

// PaletteEntry is one node type the palette offers.
type PaletteEntry struct {
	// Type is the node type, as the renderer registers it.
	Type string

	// Label is the entry's name.
	Label string

	// Description says what the node is for.
	Description string
}

// PaletteOptions configures the palette.
type PaletteOptions struct {
	// Types are the entries the palette lists.
	Types []PaletteEntry
}

// NewPalette returns the node palette.
func NewPalette(opts PaletteOptions) Panel {
	return &palette{opts: opts}
}

type palette struct {
	opts PaletteOptions
}

func (p *palette) ID() string                   { return "palette" }
func (p *palette) Position() core.PanelPosition { return core.PanelCenterLeft }

func (p *palette) Lines(snapshot core.Snapshot) []string {
	if len(p.opts.Types) == 0 {
		return []string{"no node types"}
	}

	lines := make([]string, 0, len(p.opts.Types))
	for _, entry := range p.opts.Types {
		line := entry.Label
		if line == "" {
			line = entry.Type
		}
		if entry.Description != "" {
			line += " — " + entry.Description
		}
		lines = append(lines, line)
	}

	return lines
}
