package render

import (
	"charm.land/lipgloss/v2"
)

// Theme holds the styles the renderer draws with.
//
// Every style is a lipgloss style, so a host can restyle the whole graph by
// replacing one value. A node's own style is merged over the theme's with
// [lipgloss.Style.Inherit], so the node always wins.
type Theme struct {
	// Background is the canvas background.
	Background lipgloss.Style

	// Node is the base style of every node: its border, its background and
	// its padding.
	Node lipgloss.Style

	// NodeSelected is merged into a selected node's style.
	NodeSelected lipgloss.Style

	// NodeFocused is merged into a focused node's style.
	NodeFocused lipgloss.Style

	// NodeTitle styles a node's title line.
	NodeTitle lipgloss.Style

	// NodeBody styles a node's body lines.
	NodeBody lipgloss.Style

	// Focus styles the title of the focused node. It is what makes the
	// keyboard focus visible (REQ-QUAL-031).
	Focus lipgloss.Style

	// NodePadding is the padding inside a node's border, in cells. The
	// renderer needs to know it to lay the content out, because a
	// lipgloss style does not expose its padding.
	NodePadding int

	// NodeTypes holds the per-type overrides.
	NodeTypes map[string]NodeTheme

	// Edge is the stroke of every edge.
	Edge lipgloss.Style

	// EdgeSelected is merged into a selected edge's style.
	EdgeSelected lipgloss.Style

	// EdgeLabel styles an edge's label.
	EdgeLabel lipgloss.Style

	// EdgeLabelBackground is painted behind an edge's label, so that the
	// label is readable over the edge it belongs to.
	EdgeLabelBackground lipgloss.Style

	// Handle styles a source handle; HandleTarget styles a target handle.
	Handle       lipgloss.Style
	HandleTarget lipgloss.Style

	// ConnectionLine is the live connection preview.
	ConnectionLine lipgloss.Style

	// ConnectionValid and ConnectionInvalid style the preview when it is over
	// a target that would, or would not, accept it.
	ConnectionValid   lipgloss.Style
	ConnectionInvalid lipgloss.Style

	// SelectionRect styles the rubber-band rectangle.
	SelectionRect lipgloss.Style

	// Controls and Panel style the chrome. They have an opaque background,
	// so that the graph does not show through them (REQ-CHROME-041).
	Controls lipgloss.Style
	Panel    lipgloss.Style

	// Toolbar styles a node or edge toolbar.
	Toolbar lipgloss.Style
}

// NodeTheme is the per-type appearance of a node.
type NodeTheme struct {
	// Style is merged into the node's own style.
	Style lipgloss.Style

	// Border is the frame around the node.
	Border lipgloss.Border

	// Title and Body style the node's content.
	Title lipgloss.Style
	Body  lipgloss.Style
}

// DefaultDarkTheme returns the theme used when none is given.
//
// Every colour is an ANSI colour, never a true-colour one: the theme
// therefore works on a 256-colour terminal, and the writer's own profile
// takes it down to 16 colours or to none at all (REQ-QUAL-041).
func DefaultDarkTheme() Theme {
	return Theme{
		Background: lipgloss.NewStyle(),
		Node: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")),
		NodePadding: 1,
		NodeSelected: lipgloss.NewStyle().
			BorderForeground(lipgloss.Color("39")),
		NodeFocused: lipgloss.NewStyle().
			BorderForeground(lipgloss.Color("213")),
		NodeTitle: lipgloss.NewStyle().Bold(true),
		NodeBody:  lipgloss.NewStyle(),
		Focus:     lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("213")),
		NodeTypes: map[string]NodeTheme{
			"input":  {Border: lipgloss.RoundedBorder()},
			"output": {Border: lipgloss.RoundedBorder()},
			"group": {
				Border: lipgloss.NormalBorder(),
				Style:  lipgloss.NewStyle().BorderForeground(lipgloss.Color("238")),
			},
		},
		Edge: lipgloss.NewStyle().Foreground(lipgloss.Color("245")),
		EdgeSelected: lipgloss.NewStyle().
			Foreground(lipgloss.Color("213")),
		EdgeLabel:           lipgloss.NewStyle().Foreground(lipgloss.Color("252")),
		EdgeLabelBackground: lipgloss.NewStyle().Background(lipgloss.Color("236")),
		Handle:              lipgloss.NewStyle().Foreground(lipgloss.Color("213")),
		HandleTarget:        lipgloss.NewStyle().Foreground(lipgloss.Color("213")),
		ConnectionLine:      lipgloss.NewStyle().Foreground(lipgloss.Color("245")),
		ConnectionValid: lipgloss.NewStyle().
			Foreground(lipgloss.Color("42")),
		ConnectionInvalid: lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")),
		SelectionRect: lipgloss.NewStyle().Foreground(lipgloss.Color("213")),
		Controls: lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")).
			Background(lipgloss.Color("236")),
		Panel: lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")).
			Background(lipgloss.Color("236")),
		Toolbar: lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")).
			Background(lipgloss.Color("236")),
	}
}

// DefaultLightTheme returns a theme for light terminals.
//
// It uses ANSI colours too, so that it degrades the same way
// (REQ-QUAL-041).
func DefaultLightTheme() Theme {
	dark := DefaultDarkTheme()

	dark.Node = dark.Node.BorderForeground(lipgloss.Color("250"))
	dark.NodePadding = 1
	dark.NodeSelected = dark.NodeSelected.BorderForeground(lipgloss.Color("26"))
	dark.NodeFocused = dark.NodeFocused.BorderForeground(lipgloss.Color("201"))
	dark.NodeTitle = lipgloss.NewStyle().Bold(true)
	dark.NodeBody = lipgloss.NewStyle()
	dark.Focus = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("201"))
	dark.Edge = dark.Edge.Foreground(lipgloss.Color("245"))
	dark.EdgeSelected = dark.EdgeSelected.Foreground(lipgloss.Color("201"))
	dark.EdgeLabel = dark.EdgeLabel.Foreground(lipgloss.Color("236"))
	dark.EdgeLabelBackground = lipgloss.NewStyle().Background(lipgloss.Color("255"))
	dark.Handle = dark.Handle.Foreground(lipgloss.Color("201"))
	dark.HandleTarget = dark.HandleTarget.Foreground(lipgloss.Color("201"))
	dark.ConnectionLine = dark.ConnectionLine.Foreground(lipgloss.Color("245"))
	dark.ConnectionValid = dark.ConnectionValid.Foreground(lipgloss.Color("28"))
	dark.ConnectionInvalid = dark.ConnectionInvalid.Foreground(lipgloss.Color("196"))
	dark.SelectionRect = dark.SelectionRect.Foreground(lipgloss.Color("201"))
	dark.Controls = dark.Controls.
		Foreground(lipgloss.Color("245")).
		Background(lipgloss.Color("255"))
	dark.Panel = dark.Panel.
		Foreground(lipgloss.Color("245")).
		Background(lipgloss.Color("255"))
	dark.Toolbar = dark.Toolbar.
		Foreground(lipgloss.Color("245")).
		Background(lipgloss.Color("255"))

	return dark
}

// nodeTheme returns the theme entry for a node type, falling back to the
// base node style.
func (t Theme) nodeTheme(nodeType string) NodeTheme {
	if entry, ok := t.NodeTypes[nodeType]; ok {
		return entry
	}
	return NodeTheme{Border: lipgloss.RoundedBorder()}
}
