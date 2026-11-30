// Command normalise prints the canonical form of a VHS transcript.
//
// A raw `.ascii` transcript holds every frame the recorder captured, so it
// repeats the same screen as many times as the recorder sampled it. The
// normalised form collapses consecutive identical frames, which is what makes
// a transcript a usable golden file — and a usable accessibility
// description.
//
// Run it with:
//
//	go run ./internal/transcript/cmd/normalise testdata/tapes/basic.ascii
//
// With no arguments it normalises every transcript in testdata/tapes.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ben-coeppicus/bubbleflow/internal/transcript"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "normalise:", err)
		os.Exit(1)
	}
}

// run normalises the transcripts named in args, or every transcript in
// testdata/tapes when args is empty.
func run(args []string, out io.Writer) error {
	paths := args
	if len(paths) == 0 {
		matches, err := filepath.Glob(filepath.Join("testdata", "tapes", "*.ascii"))
		if err != nil {
			return err
		}
		paths = matches
	}

	for _, path := range paths {
		fh, err := os.Open(path)
		if err != nil {
			return err
		}

		text, err := normalise(fh)
		_ = fh.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}

		if _, err := fmt.Fprintf(out, "──── %s ────\n%s", path, text); err != nil {
			return err
		}
	}

	return nil
}

// normalise reads a raw transcript and returns its canonical form.
func normalise(r io.Reader) (string, error) {
	var buf strings.Builder

	if err := transcript.Normalise(r, &buf); err != nil {
		return "", err
	}

	return buf.String(), nil
}
