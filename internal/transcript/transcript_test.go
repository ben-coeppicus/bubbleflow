package transcript

import (
	"bytes"
	"strings"
	"testing"
)

const separator = "────────────────────────────────────────"

func TestParseCollapsesRepeatedFrames(t *testing.T) {
	raw := strings.Join([]string{
		"frame one",
		separator,
		"frame one",
		separator,
		"frame two",
		separator,
		"frame two",
		separator,
		"frame two",
	}, "\n")

	frames, err := Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if len(frames) != 2 {
		t.Fatalf("expected 2 distinct frames, got %d: %q", len(frames), frames)
	}
	if frames[0] != "frame one" || frames[1] != "frame two" {
		t.Errorf("unexpected frames: %q", frames)
	}
}

func TestParseDropsEmptyFrames(t *testing.T) {
	raw := strings.Join([]string{
		"",
		separator,
		"   ",
		separator,
		"content",
		separator,
		"",
	}, "\n")

	frames, err := Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if len(frames) != 1 || frames[0] != "content" {
		t.Errorf("unexpected frames: %q", frames)
	}
}

func TestParseStripsANSI(t *testing.T) {
	raw := "\x1b[38;5;240mhello\x1b[0m\n"

	frames, err := Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if len(frames) != 1 || frames[0] != "hello" {
		t.Errorf("unexpected frames: %q", frames)
	}
}

func TestParseTrimsTrailingSpaces(t *testing.T) {
	raw := "hello      \n"

	frames, err := Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if frames[0] != "hello" {
		t.Errorf("unexpected frame: %q", frames[0])
	}
}

func TestNormaliseIsStable(t *testing.T) {
	raw := strings.Join([]string{
		"one",
		separator,
		"one",
		separator,
		"two",
	}, "\n")

	var first, second bytes.Buffer
	if err := Normalise(strings.NewReader(raw), &first); err != nil {
		t.Fatalf("Normalise: %v", err)
	}
	if err := Normalise(strings.NewReader(raw), &second); err != nil {
		t.Fatalf("Normalise: %v", err)
	}

	if first.String() != second.String() {
		t.Error("two normalisations of the same input differ")
	}
}

func TestNormaliseOfAnEmptyTranscript(t *testing.T) {
	var out bytes.Buffer
	if err := Normalise(strings.NewReader(""), &out); err != nil {
		t.Fatalf("Normalise: %v", err)
	}
	if out.Len() != 0 {
		t.Errorf("expected nothing, got %q", out.String())
	}
}
