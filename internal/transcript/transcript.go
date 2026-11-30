// Package transcript normalises a VHS transcript.
//
// A VHS `.ascii` transcript is the whole session: every frame the recorder
// captured, separated by a line of dashes. How many times an identical frame
// appears depends on how long the program was on screen and on where the
// recorder's sampling happened to land, so two runs of the same tape produce
// transcripts with the same *content* but a different number of repeated
// frames.
//
// For a transcript to be a golden file, that difference has to be normalised
// away. The rule is simple: consecutive identical frames collapse into one.
//
// The frames themselves are also cleaned up: the ANSI escape sequences are
// stripped, the trailing spaces on each line are removed, and empty frames are
// dropped.
package transcript

import (
	"bufio"
	"bytes"
	"io"
	"strings"
)

// Separator is the character VHS draws between two frames. A separator line is
// a run of these.
const Separator = '─'

// Normalise reads a raw VHS transcript and writes its canonical form.
//
// The output is deterministic: two runs of the same tape that show the same
// thing produce the same normalised transcript.
func Normalise(r io.Reader, w io.Writer) error {
	frames, err := Parse(r)
	if err != nil {
		return err
	}

	for _, frame := range frames {
		if _, err := io.WriteString(w, frame); err != nil {
			return err
		}
		if _, err := io.WriteString(w, "\n"); err != nil {
			return err
		}
	}
	return nil
}

// Parse reads a raw VHS transcript and returns its distinct frames, in order.
//
// A frame is the text between two separator lines, with the ANSI escape
// sequences stripped and the trailing spaces on each line removed. Empty
// frames are dropped, and a frame that is the same as the one before it is
// dropped too.
func Parse(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	var (
		frames []string
		lines  []string
	)

	flush := func() {
		frame := strings.Join(lines, "\n")
		lines = nil

		if strings.TrimSpace(frame) == "" {
			return
		}
		if len(frames) > 0 && frames[len(frames)-1] == frame {
			return
		}
		frames = append(frames, frame)
	}

	for scanner.Scan() {
		line := stripANSI(scanner.Text())

		if isSeparator(line) {
			flush()
			continue
		}

		lines = append(lines, strings.TrimRight(line, " "))
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	flush()

	return frames, nil
}

// isSeparator reports whether a line is one of the rules VHS draws between
// two frames.
func isSeparator(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return false
	}
	for _, r := range trimmed {
		if r != Separator {
			return false
		}
	}
	return true
}

// stripANSI removes the escape sequences from a line.
func stripANSI(line string) string {
	if !strings.ContainsRune(line, 0x1b) {
		return line
	}

	var out bytes.Buffer
	out.Grow(len(line))

	for i := 0; i < len(line); {
		if line[i] != 0x1b {
			out.WriteByte(line[i])
			i++
			continue
		}

		// An escape sequence runs until its final byte.
		j := i + 1
		if j < len(line) && line[j] == '[' {
			j++
			for j < len(line) && !(line[j] >= '@' && line[j] <= '~') {
				j++
			}
			if j < len(line) {
				j++
			}
		} else if j < len(line) {
			// A two-character escape, such as ESC followed by a single byte.
			j++
		}
		i = j
	}

	return out.String()
}
