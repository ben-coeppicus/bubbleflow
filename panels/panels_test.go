package panels

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/core"
)

func snapshotWith(t *testing.T, nodes []core.Node, focused string) core.Snapshot {
	t.Helper()

	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if err := store.SetNodes(nodes); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}
	if focused != "" {
		store.SetFocused(focused)
	}
	return store.Snapshot()
}

func TestHelpBarDescribesTheBindings(t *testing.T) {
	bar := NewHelpBar(HelpOptions{KeyMap: core.DefaultKeyMap()})

	lines := bar.Lines(snapshotWith(t, nil, ""))
	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d", len(lines))
	}

	for _, want := range []string{"tab", "focus", "delete", "zoom"} {
		if !strings.Contains(lines[0], want) {
			t.Errorf("the help bar does not mention %q: %s", want, lines[0])
		}
	}
}

func TestHelpBarFollowsTheKeyMap(t *testing.T) {
	keymap := core.DefaultKeyMap()
	keymap.Delete = []string{"x"}

	bar := NewHelpBar(HelpOptions{KeyMap: keymap})
	lines := bar.Lines(snapshotWith(t, nil, ""))

	if !strings.Contains(lines[0], "x delete") {
		t.Errorf("the help bar does not show the rebound key: %s", lines[0])
	}
}

func TestHelpBarIsBottomCentre(t *testing.T) {
	bar := NewHelpBar(HelpOptions{})
	if got := bar.Position(); got != core.PanelBottomCenter {
		t.Errorf("position = %v, want bottom centre", got)
	}
}

func TestInspectorShowsTheFocusedNode(t *testing.T) {
	node := core.NewNode("a", core.Point{X: 1, Y: 2}, "Build")

	inspector := NewInspector(InspectorOptions{})
	lines := inspector.Lines(snapshotWith(t, []core.Node{node}, "a"))

	joined := strings.Join(lines, "\n")
	for _, want := range []string{"Build", "ID", "Type", "Label", "Position"} {
		if !strings.Contains(joined, want) {
			t.Errorf("the inspector does not show %q:\n%s", want, joined)
		}
	}
}

func TestInspectorUsesTheHostsFields(t *testing.T) {
	node := core.NewNode("a", core.Point{X: 1, Y: 2}, "Build")

	inspector := NewInspector(InspectorOptions{
		Fields: []Field{
			{Label: "Kind", Value: func(n core.Node) string { return "service" }},
		},
	})
	lines := inspector.Lines(snapshotWith(t, []core.Node{node}, "a"))

	if !strings.Contains(strings.Join(lines, "\n"), "Kind: service") {
		t.Errorf("the inspector does not use the host's field:\n%v", lines)
	}
}

func TestInspectorWithNoFocus(t *testing.T) {
	inspector := NewInspector(InspectorOptions{})
	lines := inspector.Lines(snapshotWith(t, nil, ""))

	if len(lines) != 1 || !strings.Contains(lines[0], "no node focused") {
		t.Errorf("expected a 'no node focused' line, got %v", lines)
	}
}

func TestPaletteListsTheTypes(t *testing.T) {
	palette := NewPalette(PaletteOptions{
		Types: []PaletteEntry{
			{Type: "input", Label: "Input", Description: "where the flow starts"},
			{Type: "service", Label: "Service"},
		},
	})

	lines := palette.Lines(snapshotWith(t, nil, ""))
	joined := strings.Join(lines, "\n")

	if !strings.Contains(joined, "Input") || !strings.Contains(joined, "where the flow starts") {
		t.Errorf("the palette does not list the entries:\n%s", joined)
	}
	if !strings.Contains(joined, "Service") {
		t.Errorf("the palette does not list the entries:\n%s", joined)
	}
}

func TestPanelIDs(t *testing.T) {
	cases := map[string]Panel{
		"help":      NewHelpBar(HelpOptions{}),
		"inspector": NewInspector(InspectorOptions{}),
		"palette":   NewPalette(PaletteOptions{}),
	}

	for want, panel := range cases {
		if got := panel.ID(); got != want {
			t.Errorf("id = %q, want %q", got, want)
		}
	}
}
