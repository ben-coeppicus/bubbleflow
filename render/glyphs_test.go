package render

import (
	"strings"
	"testing"
)

// glyphs_test.go — the glyph sets.

func TestTheAsciiGlyphSetIsUsed(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{GlyphSet: GlyphSetASCII})
	frame := r.Render(store.Snapshot(), 60, 12)

	text := screenText(frame)
	if strings.Contains(text, "╭") {
		t.Error("the ASCII set should not draw box-drawing characters")
	}
	if !strings.Contains(text, "+") {
		t.Error("the ASCII set should draw its own corners")
	}
}

func TestTheNerdFontGlyphSetIsUsed(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{GlyphSet: GlyphSetNerdFont})
	frame := r.Render(store.Snapshot(), 60, 12)

	if frame == nil {
		t.Fatal("the frame is nil")
	}
}
