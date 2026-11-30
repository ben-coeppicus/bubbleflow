// Command check-transcripts compares the recorded VHS transcripts with the
// committed ones.
//
// The transcripts are normalised first, so that a difference in how many times
// a frame was sampled is not a difference in what was shown.
//
// It is run by `task check-transcripts`.
package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ben-coeppicus/bubbleflow/internal/transcript"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: check-transcripts <recorded-dir> <committed-dir>")
		os.Exit(2)
	}

	recorded, committed := os.Args[1], os.Args[2]

	entries, err := os.ReadDir(recorded)
	if err != nil {
		fmt.Fprintf(os.Stderr, "check-transcripts: %v\n", err)
		os.Exit(1)
	}

	failed := false
	checked := 0

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".ascii" {
			continue
		}

		checked++

		got, err := normalise(filepath.Join(recorded, entry.Name()))
		if err != nil {
			fmt.Fprintf(os.Stderr, "check-transcripts: %s: %v\n", entry.Name(), err)
			failed = true
			continue
		}

		// A recording that captured nothing is a failure, not a diff: it
		// means the application never drew, or the recorder missed it.
		if len(bytes.TrimSpace(got)) == 0 {
			fmt.Printf("transcript is empty: %s\n", entry.Name())
			failed = true
			continue
		}

		want, err := normalise(filepath.Join(committed, entry.Name()))
		if err != nil {
			fmt.Fprintf(os.Stderr, "check-transcripts: %s: %v\n", entry.Name(), err)
			failed = true
			continue
		}

		if !bytes.Equal(got, want) {
			fmt.Printf("transcript changed: %s\n", entry.Name())
			printDiff(want, got)
			failed = true
		}
	}

	if failed {
		fmt.Fprintln(os.Stderr, "\nThe recordings changed. Review the difference and commit the new transcripts.")
		os.Exit(1)
	}

	fmt.Printf("%d transcripts are unchanged.\n", checked)
}

// normalise reads a transcript and returns its canonical form.
func normalise(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var out bytes.Buffer
	if err := transcript.Normalise(file, &out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// printDiff writes the first differing lines of the two transcripts.
func printDiff(want, got []byte) {
	wantLines := bytes.Split(want, []byte("\n"))
	gotLines := bytes.Split(got, []byte("\n"))

	shown := 0
	for i := 0; i < len(wantLines) || i < len(gotLines); i++ {
		var w, g []byte
		if i < len(wantLines) {
			w = wantLines[i]
		}
		if i < len(gotLines) {
			g = gotLines[i]
		}
		if bytes.Equal(w, g) {
			continue
		}

		fmt.Printf("  line %d\n    - %s\n    + %s\n", i+1, w, g)
		shown++
		if shown >= 8 {
			fmt.Println("  ...")
			return
		}
	}
}
