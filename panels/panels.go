// Package panels provides the standard chrome panels: the key-binding help bar,
// the node inspector and the node palette.
//
// The standard panels live in their own package, and not inside the renderer,
// so that the renderer stays a pure rasteriser (REQ-CHROME-023a). They are
// the help bar, the node inspector and the node palette (REQ-CHROME-022).
//
// A panel is content, not drawing: it produces the lines that belong in a block
// of the canvas. The renderer draws them, which keeps this package free of
// any drawing code.
//
// A host that wants different panels supplies its own; see
// [render.PanelContent].
package panels

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
	"github.com/ben-coeppicus/bubbleflow/render"
)

// Panel is a block of content placed on the canvas.
//
// It is [render.PanelContent]: the panels package implements the renderer's
// contract, so a host can mix the standard panels with its own.
type Panel = render.PanelContent

// ── The help bar ────────────────────────────────────────────────────────────

// HelpOptions configures the help bar.
type HelpOptions struct {
	// KeyMap is the key map the bar describes. It is the same map the flow
	// uses, so the bar can never drift from the real bindings.
	//
	// The zero value means the default key map.
	KeyMap model.KeyMap

	// Width is the maximum width of the bar, in cells. Zero means no
	// limit.
	Width int
}

// NewHelpBar returns the key-binding help bar.
//
// The help bar shows the current key bindings, so that the keyboard model is
// discoverable (REQ-CHROME-022).
func NewHelpBar(opts HelpOptions) Panel {
	return &helpBar{opts: opts}
}

type helpBar struct {
	opts HelpOptions
}

func (h *helpBar) ID() string                    { return "help" }
func (h *helpBar) Position() model.PanelPosition { return model.PanelBottomCenter }

func (h *helpBar) Lines(snapshot engine.Snapshot) []string {
	keymap := h.opts.KeyMap
	if isZeroKeyMap(keymap) {
		keymap = model.DefaultKeyMap()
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

	// While a connection is being drawn, the connection bindings are the
	// ones that matter (REQ-CHROME-024).
	if snapshot.ConnectionState().InProgress {
		bindings = append(bindings,
			struct {
				keys  []string
				label string
			}{keymap.Confirm, "connect"},
			struct {
				keys  []string
				label string
			}{keymap.Cancel, "cancel"},
		)
	}

	parts := make([]string, 0, len(bindings))
	for _, binding := range bindings {
		if len(binding.keys) == 0 {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s %s", formatKeys(binding.keys), binding.label))
	}

	line := strings.Join(parts, " · ")
	if h.opts.Width > 0 {
		// The width is in cells, and the cut is on a rune boundary: the
		// text holds a multi-byte separator, and cutting it in half would
		// leave the bar with an invalid character in it (REQ-CHROME-024).
		line = ansi.Truncate(line, h.opts.Width, "…")
	}

	return []string{line}
}

// isZeroKeyMap reports whether a key map is entirely unset.
//
// A host that rebinds a single key hands over a map with only that key set,
// and the bar must show the host's map rather than the default one.
func isZeroKeyMap(keymap model.KeyMap) bool {
	return len(keymap.Delete) == 0 &&
		len(keymap.SelectAll) == 0 &&
		len(keymap.MultiSelect) == 0 &&
		len(keymap.SelectionBox) == 0 &&
		len(keymap.PanActivation) == 0 &&
		len(keymap.ZoomActivation) == 0 &&
		len(keymap.MoveUp) == 0 &&
		len(keymap.MoveDown) == 0 &&
		len(keymap.MoveLeft) == 0 &&
		len(keymap.MoveRight) == 0 &&
		len(keymap.FocusNext) == 0 &&
		len(keymap.FocusPrev) == 0 &&
		len(keymap.ChromeFocus) == 0 &&
		len(keymap.Confirm) == 0 &&
		len(keymap.ToggleSelect) == 0 &&
		len(keymap.Connect) == 0 &&
		len(keymap.Reconnect) == 0 &&
		len(keymap.Resize) == 0 &&
		len(keymap.ZoomIn) == 0 &&
		len(keymap.ZoomOut) == 0 &&
		len(keymap.ZoomReset) == 0 &&
		len(keymap.FitView) == 0 &&
		len(keymap.FocusSelection) == 0 &&
		len(keymap.Cancel) == 0 &&
		keymap.MoveStep == 0 &&
		keymap.MoveStepLarge == 0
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
	Value func(n model.Node) string
}

// InspectorOptions configures the inspector.
type InspectorOptions struct {
	// Fields are the rows the inspector shows. When it is empty the
	// inspector shows the node's id, type and label.
	Fields []Field
}

// NewInspector returns the node inspector.
//
// The inspector shows the focused node's properties (REQ-CHROME-022).
func NewInspector(opts InspectorOptions) Panel {
	return &inspector{opts: opts}
}

type inspector struct {
	opts InspectorOptions
}

func (i *inspector) ID() string                    { return "inspector" }
func (i *inspector) Position() model.PanelPosition { return model.PanelCenterRight }

func (i *inspector) Lines(snapshot engine.Snapshot) []string {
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
		{Label: "ID", Value: func(n model.Node) string { return n.ID }},
		{Label: "Type", Value: func(n model.Node) string { return n.Type }},
		{Label: "Label", Value: func(n model.Node) string { return n.Label }},
		{Label: "Position", Value: func(n model.Node) string {
			return fmt.Sprintf("%.0f, %.0f", n.Position.X, n.Position.Y)
		}},
		{Label: "At", Value: func(n model.Node) string {
			return fmt.Sprintf("%.0f, %.0f", n.AbsolutePosition().X, n.AbsolutePosition().Y)
		}},
		{Label: "Parent", Value: func(n model.Node) string { return n.ParentID }},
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

// PaletteRegistry lists the node types the palette offers.
//
// The renderer's registry satisfies it, so that the palette and the registry
// cannot disagree: registering a node type adds it to the palette
// (REQ-CHROME-025).
type PaletteRegistry interface {
	// NodeTypes returns the names of the registered node types.
	NodeTypes() []string

	// NodeTypeInfo returns a node type's display name and description.
	// Either may be empty.
	NodeTypeInfo(nodeType string) (name, description string)
}

// PaletteOptions configures the palette.
type PaletteOptions struct {
	// Types are the entries the palette lists. They are used when there
	// is no registry.
	Types []PaletteEntry

	// Registry is the node-type registry the palette reads. When it is
	// nil the palette lists [PaletteOptions.Types].
	Registry PaletteRegistry
}

// NewPalette returns the node palette.
//
// The palette lists the registered node types (REQ-CHROME-022).
func NewPalette(opts PaletteOptions) Panel {
	return &palette{opts: opts}
}

type palette struct {
	opts PaletteOptions
}

func (p *palette) ID() string                    { return "palette" }
func (p *palette) Position() model.PanelPosition { return model.PanelCenterLeft }

func (p *palette) Lines(snapshot engine.Snapshot) []string {
	entries := p.entries()

	if len(entries) == 0 {
		return []string{"no node types"}
	}

	lines := make([]string, 0, len(entries))
	for _, entry := range entries {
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

// entries returns the palette's entries.
func (p *palette) entries() []PaletteEntry {
	if p.opts.Registry == nil {
		return p.opts.Types
	}

	types := p.opts.Registry.NodeTypes()
	entries := make([]PaletteEntry, 0, len(types))
	for _, nodeType := range types {
		name, description := p.opts.Registry.NodeTypeInfo(nodeType)
		entries = append(entries, PaletteEntry{
			Type:        nodeType,
			Label:       name,
			Description: description,
		})
	}
	return entries
}
