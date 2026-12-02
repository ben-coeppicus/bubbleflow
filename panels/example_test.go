package panels_test

import (
	"fmt"

	"github.com/ben-coeppicus/bubbleflow/core"
	"github.com/ben-coeppicus/bubbleflow/panels"
)

// This example builds the three standard panels.
func Example() {
	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		panic(err)
	}
	store.SetSize(80, 30)

	build := core.NewNode("build", core.Point{X: 4, Y: 4}, "Build")
	build.WithSize(20, 3)
	if err := store.SetNodes([]core.Node{build}); err != nil {
		panic(err)
	}
	store.SetFocused("build")

	help := panels.NewHelpBar(panels.HelpOptions{
		KeyMap: core.DefaultKeyMap(),
		Width:  40,
	})
	inspector := panels.NewInspector(panels.InspectorOptions{
		Fields: []panels.Field{
			{Label: "Type", Value: func(n core.Node) string { return n.Type }},
			{Label: "Label", Value: func(n core.Node) string { return n.Label }},
		},
	})
	palette := panels.NewPalette(panels.PaletteOptions{
		Types: []panels.PaletteEntry{
			{Type: "default", Label: "Default"},
		},
	})

	fmt.Println(help.Position(), inspector.Position(), palette.Position())

	// Output:
	// bottom-center center-right center-left
}
