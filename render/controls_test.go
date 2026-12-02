package render

import (
	"strings"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/charmbracelet/x/ansi"
)

// controls_test.go — the zoom, fit-view and lock buttons.

// TestTheControlsAreReachableAndOpaque checks REQ-CHROME-041: the chrome has
// an opaque background, so it never occludes the graph.
func TestTheControlsAreReachableAndOpaque(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	store.SetSize(40, 10)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 40, 10)

	// The controls are drawn.
	if !strings.Contains(frame.String(), "⊕") {
		t.Errorf("the controls are not on the frame:\n%s", frame.String())
	}

	// And they have a background colour, so they are opaque.
	if !strings.Contains(frame.String(), "48;") {
		t.Errorf("the controls have no background:\n%q", frame.String())
	}
}

// TestTheControlsAreDrawn checks REQ-CHROME-010: the controls are drawn as
// glyphs, one cell wide each.
func TestTheControlsAreDrawn(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	text := screenText(frame)
	if !strings.Contains(text, "⊕") {
		t.Error("the zoom-in control should be drawn")
	}
	if !strings.Contains(text, "⊖") {
		t.Error("the zoom-out control should be drawn")
	}
}

func TestTheControlsCanBeHidden(t *testing.T) {
	opts := engine.DefaultOptions()
	opts.Chrome.Controls.Enabled = false

	store, err := engine.NewStore(opts)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(60, 20)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 60, 20)

	text := screenText(frame)
	if strings.Contains(text, "⤢") {
		t.Error("the controls should not be drawn")
	}
}

// TestTheControlGlyphsAreOneCellWide checks REQ-CHROME-016: a control glyph
// is one cell wide, so that every button of the stack is the same size.
//
// The padlock emoji was two cells wide, which made the lock button wider
// than the rest of the stack and pushed it out of its own box.
func TestTheControlGlyphsAreOneCellWide(t *testing.T) {
	sets := []struct {
		name string
		set  glyphs
	}{
		{"unicode", unicodeGlyphs()},
		{"ascii", asciiGlyphs()},
		{"nerd font", nerdFontGlyphs()},
	}

	for _, s := range sets {
		buttons := []struct {
			what  string
			glyph rune
		}{
			{"zoom in", s.set.controlZoomIn},
			{"zoom out", s.set.controlZoomOut},
			{"fit view", s.set.controlFit},
			{"lock", s.set.controlLock},
			{"unlock", s.set.controlUnlock},
		}

		for _, button := range buttons {
			if width := ansi.StringWidth(string(button.glyph)); width != 1 {
				t.Errorf("the %s set draws the %s glyph %d cells wide, want 1",
					s.name, button.what, width)
			}
		}
	}
}

// TestTheControlButtonsAreTheSameSize checks REQ-CHROME-016: every control
// button is the same width, so that the stack is a column of equal-sized
// buttons.
func TestTheControlButtonsAreTheSameSize(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(40, 10)

	r := New(Options{})
	frame := r.Render(store.Snapshot(), 40, 10)

	widths := chromeWidths(frame)
	if len(widths) != 4 {
		t.Fatalf("got %d control buttons, want 4: %v", len(widths), widths)
	}

	for id, width := range widths {
		if width != 3 {
			t.Errorf("the %s button is %d cells wide, want 3", id, width)
		}
	}
}

// TestTheLockButtonShowsTheLockState checks REQ-CHROME-013: the lock button's
// glyph says whether the graph is locked.
func TestTheLockButtonShowsTheLockState(t *testing.T) {
	store, err := engine.NewStore(engine.DefaultOptions())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	store.SetSize(40, 10)

	r := New(Options{})

	unlocked := screenText(r.Render(store.Snapshot(), 40, 10))
	if !strings.Contains(unlocked, "▢") {
		t.Errorf("the unlocked button should show the open glyph:\n%s", unlocked)
	}
	if strings.Contains(unlocked, "▣") {
		t.Errorf("the unlocked button should not show the closed glyph:\n%s", unlocked)
	}

	store.SetInteractive(false)

	locked := screenText(r.Render(store.Snapshot(), 40, 10))
	if !strings.Contains(locked, "▣") {
		t.Errorf("the locked button should show the closed glyph:\n%s", locked)
	}
	if strings.Contains(locked, "▢") {
		t.Errorf("the locked button should not show the open glyph:\n%s", locked)
	}
}

// chromeWidths returns the width of every chrome element on the frame, in
// cells.
//
// The width is the distance between the leftmost and the rightmost cell that
// the element covers.
func chromeWidths(frame *Frame) map[string]int {
	first := map[string]int{}
	last := map[string]int{}

	for y := 0; y < frame.Height(); y++ {
		for x := 0; x < frame.Width(); x++ {
			id, ok := frame.ChromeHit(x, y)
			if !ok {
				continue
			}
			if _, seen := first[id]; !seen {
				first[id] = x
				last[id] = x
				continue
			}
			last[id] = x
		}
	}

	widths := make(map[string]int, len(first))
	for id, x := range first {
		widths[id] = last[id] - x + 1
	}
	return widths
}
