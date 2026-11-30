//go:build bubbleflow_pending

// Command markdown-node renders a node's content with Glamour.
//
// A node's content is just a list of lines, so anything that can be turned
// into lines can be a node. Glamour turns Markdown into styled terminal
// text; the node renderer puts those lines in the node's box.
//
// Run it with:
//
//	go run ./examples/markdown-node
//
// The build tag is temporary. It is removed once the `render` and `tea`
// packages land — see examples/README.md.
package main

import (
	"fmt"
	"log"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"

	"github.com/bencoeppicus/bubbleflow/core"
	"github.com/bencoeppicus/bubbleflow/render"
	flowtea "github.com/bencoeppicus/bubbleflow/tea"
)

// readme is the Markdown that goes inside the node.
const readme = "# Release\n\n" +
	"Tag **v1.2.0** is signed.\n\n" +
	"- build `ok`\n" +
	"- tests `ok`\n" +
	"- publish *skipped*\n"

func main() {
	store, err := core.NewStore(core.DefaultOptions())
	if err != nil {
		log.Fatal(err)
	}

	// Render the Markdown once, at start-up, and keep the lines on the node.
	lines, err := renderMarkdown(readme, 28)
	if err != nil {
		log.Fatal(err)
	}

	note := core.NewNode("release", core.Point{X: 4, Y: 4}, "Release notes")
	note.WithType("markdown").WithSize(32, float64(len(lines))+2).WithLines(lines...)

	if err := store.SetNodes([]core.Node{note}); err != nil {
		log.Fatal(err)
	}

	renderer := render.New(render.Options{Theme: render.DefaultDarkTheme()})
	renderer.RegisterNodeType("markdown", func(ctx render.NodeRenderContext) render.NodeRenderResult {
		return render.NodeRenderResult{
			Frame: true,
			Lines: ctx.Node.Lines,
		}
	})

	m := flowtea.New(flowtea.Options{
		Store:    store,
		Renderer: renderer,
	})

	if _, err := tea.NewProgram(m).Run(); err != nil {
		log.Fatal(err)
	}
}

// renderMarkdown turns Markdown into styled terminal lines.
//
// Glamour emits a single string with escape sequences and newlines; a node
// holds a slice of lines, so the string is split on newlines.
func renderMarkdown(md string, width int) ([]string, error) {
	r, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
		glamour.WithWordWrap(width),
	)
	if err != nil {
		return nil, fmt.Errorf("glamour renderer: %w", err)
	}
	defer r.Close()

	out, err := r.Render(md)
	if err != nil {
		return nil, fmt.Errorf("glamour render: %w", err)
	}

	return strings.Split(strings.TrimRight(out, "\n"), "\n"), nil
}
