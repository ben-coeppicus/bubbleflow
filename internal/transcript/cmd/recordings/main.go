// Command recordings writes the recordings page.
//
// The page pairs every GIF with its transcript, so that the documentation
// works without seeing a frame: a GIF is opaque to a screen reader and to a
// text browser, and a transcript is plain text.
//
// The order and the titles come from the tape manifest, which is the index of
// what is recorded; the prose comes from this command.
//
// Run it with:
//
//	go run ./internal/transcript/cmd/recordings
//
// With --check it writes nothing and fails if the page is out of date.
package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ben-coeppicus/bubbleflow/internal/transcript"
)

const (
	// manifestPath is the tape manifest: the index of what is recorded.
	manifestPath = "tapes/manifest.md"

	// pagePath is the page this command writes.
	pagePath = "docs/recordings.md"

	// transcriptDir is where the recorded transcripts live.
	transcriptDir = "testdata/tapes"
)

// recording is one row of the manifest.
type recording struct {
	// title is the feature area, which is the heading of the section.
	title string

	// gif is the recorded GIF.
	gif string

	// transcript is the recorded transcript. It is empty for a tape that
	// is recorded for documentation only.
	transcript string
}

// prose is what each section says about its recording.
//
// It lives here rather than in the manifest because it is prose: the
// manifest is an index, and an index does not explain.
var prose = map[string]string{
	"The basic graph":         "Two nodes and an edge, drawn on the canvas.",
	"Moving a node":           "The focused node is nudged with the arrow keys, and the edge follows it.",
	"Connecting two nodes":    "The connect key starts a connection on the source node; the same key completes it on the target.",
	"Reconnecting an edge":    "The reconnect key detaches an edge's target end; the same key re-attaches it elsewhere.",
	"Selecting elements":      "Enter selects the focused element, Ctrl+A selects everything, Escape clears the selection.",
	"Selecting more than one": "Ctrl+Space adds the focused element to the selection, and takes it out again.",
	"Deleting the selection":  "The selected node is deleted, and the focus moves on.",
	"Zooming the viewport":    "The zoom keys, which are bound to + and -.",
	"Framing the graph":       "A graph that starts too large for the canvas, framed by the fit-view key.",
	"The keyboard model":      "Tab cycles the focus, Shift+Tab goes back, and the arrow keys nudge the focused node.",
	"Resizing a node":         "The resize key turns the arrow keys into a resize of the focused node.",
	"Nested groups":           "A group containing two nodes, and an edge that leaves the group.",
	"Background and controls": "The dotted background pattern and the zoom controls.",
	"The standard panels":     "The help bar, the inspector for the focused node, and the palette of node types.",
	"Edge types":              "The four built-in edge types: orthogonal (the default), straight, smoothstep and bezier.",
	"Edge markers":            "The five marker shapes, one per edge: arrow, closed arrow, circle, square and diamond.",
	"Animated edges":          "An animated edge, whose dash pattern moves along the path.",
	"Node and edge toolbars":  "A toolbar appears for the selected element, the way Svelte Flow's toolbars do.",
	"The zoomed-out overview": "Zoomed out past the text threshold, where only the frames are drawn.",
	"The text export":         "The graph as an indented plain-text tree — the terminal's answer to the accessibility tree.",
}

// header is the page's introduction.
//
// The backticks are written as « so that the text can be a raw string.
const header = `# Recordings

Every feature area of bubbleflow has a recording. Each one is a GIF for the
documentation and an «.ascii» transcript for the regression check, and both
are committed.

The transcript is the accessible equivalent of the GIF: a GIF is opaque to a
screen reader and to a text browser, and the transcript is plain text. It is
shown below every recording, so this page works without seeing a single
frame.

The transcripts are normalised — consecutive identical frames are collapsed —
so that they are readable and so that a difference in how many times the
recorder sampled the screen is not a difference in what was shown. The
canonical form of a transcript is what

~~~sh
go run ./internal/transcript/cmd/normalise testdata/tapes/basic.ascii
~~~

prints, and it is what is shown below.

To regenerate them:

~~~sh
task tapes
~~~

To check that they have not drifted:

~~~sh
task check-transcripts
~~~

This page is generated:

~~~sh
task recordings
~~~

The tapes themselves live in [../tapes/](../tapes), and the index of which
recording covers which requirement is in
[../tapes/manifest.md](../tapes/manifest.md).
`

func main() {
	check := false
	for _, arg := range os.Args[1:] {
		if arg == "--check" {
			check = true
		}
	}

	if err := run(check, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "recordings:", err)
		os.Exit(1)
	}
}

// run writes the page, or checks that it is up to date.
func run(check bool, log *os.File) error {
	recordings, err := parseManifest(manifestPath)
	if err != nil {
		return err
	}

	var page bytes.Buffer
	page.WriteString(header)

	for _, rec := range recordings {
		text, ok := prose[rec.title]
		if !ok {
			return fmt.Errorf("no prose for %q", rec.title)
		}

		fmt.Fprintf(&page, "\n\n## %s\n\n%s\n\n![%s](assets/%s)\n", rec.title, text, rec.title, rec.gif)

		if rec.transcript == "" {
			// A tape that is recorded for documentation only has no
			// transcript to show.
			continue
		}

		body, err := normaliseFile(filepath.Join(transcriptDir, rec.transcript))
		if err != nil {
			return err
		}

		fmt.Fprintf(&page, `
<details>
<summary>The transcript</summary>

~~~text
%s
~~~

</details>
`, body)
	}

	// The page is written with placeholders, so that the backticks of the
	// Markdown fences do not have to be escaped.
	text := strings.ReplaceAll(page.String(), "~~~", "```")
	text = strings.ReplaceAll(text, "«", "`")

	if check {
		want, err := os.ReadFile(pagePath)
		if err != nil {
			return err
		}
		if !bytes.Equal(want, []byte(text)) {
			return fmt.Errorf("%s is out of date — run `task recordings`", pagePath)
		}
		return nil
	}

	if err := os.WriteFile(pagePath, []byte(text), 0o644); err != nil {
		return err
	}

	fmt.Fprintf(log, "%s written: %d recordings\n", pagePath, len(recordings))

	return nil
}

// parseManifest reads the manifest and returns its recordings, in order.
func parseManifest(path string) ([]recording, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var (
		recordings  []recording
		implemented bool
	)

	for _, line := range strings.Split(string(raw), "\n") {
		switch {
		case strings.HasPrefix(line, "## Implemented"):
			implemented = true
			continue
		case strings.HasPrefix(line, "## "):
			implemented = false
			continue
		}

		if !implemented {
			continue
		}

		rec, ok := parseRow(line)
		if !ok {
			continue
		}

		recordings = append(recordings, rec)
	}

	if len(recordings) == 0 {
		return nil, fmt.Errorf("%s has no recordings", path)
	}

	return recordings, nil
}

// parseRow reads one row of the manifest's table.
func parseRow(line string) (recording, bool) {
	if !strings.HasPrefix(line, "|") {
		return recording{}, false
	}

	cells := strings.Split(line, "|")
	if len(cells) < 6 {
		return recording{}, false
	}

	cell := func(i int) string {
		return strings.TrimSpace(strings.Trim(strings.TrimSpace(cells[i]), "`"))
	}

	title := cell(1)
	gif := cell(3)
	transcript := cell(4)

	if title == "" || !strings.HasSuffix(gif, ".gif") {
		return recording{}, false
	}

	// A tape that is recorded for documentation only has no transcript.
	if !strings.HasSuffix(transcript, ".ascii") {
		transcript = ""
	}

	return recording{title: title, gif: gif, transcript: transcript}, true
}

// normaliseFile reads a transcript and returns its canonical form.
func normaliseFile(path string) (string, error) {
	fh, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer fh.Close()

	var buf bytes.Buffer
	if err := transcript.Normalise(fh, &buf); err != nil {
		return "", err
	}

	return buf.String(), nil
}
