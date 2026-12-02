package render

import (
	"strings"
	"testing"
)

// theme_test.go — the theme.

func TestTheLightThemeIsUsable(t *testing.T) {
	store := buildStore(t, 60, 12)

	r := New(Options{Theme: DefaultLightTheme()})
	frame := r.Render(store.Snapshot(), 60, 12)

	if !strings.Contains(frame.String(), "Build") {
		t.Error("the graph should be drawn in the light theme")
	}
}

func TestTheThemeStylesAreConverted(t *testing.T) {
	theme := DefaultDarkTheme()

	converted := styleOf(theme.Edge)
	if converted.Fg == nil && converted.Bg == nil {
		t.Error("the edge's style should have been converted")
	}
}
