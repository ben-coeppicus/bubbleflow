package render

import (
	"testing"

	"charm.land/lipgloss/v2"
)

// style_test.go — the styles: how they are composed and how they are read.

func TestTheStylesAreInheritedFromTheLowestToTheHighest(t *testing.T) {
	base := lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	own := lipgloss.NewStyle().Bold(true)

	got := inherit(base, own)

	// The highest-precedence style wins where it has a value...
	if !got.GetBold() {
		t.Error("the own style's bold was lost")
	}
	// ...and the lowest fills in the rest.
	if got.GetForeground() != lipgloss.Color("1") {
		t.Errorf("the foreground = %v, want the base's", got.GetForeground())
	}
}

func TestInheritingNothingGivesAnEmptyStyle(t *testing.T) {
	got := inherit()

	if got.GetBold() {
		t.Error("an empty style should not be bold")
	}
	if got.GetForeground() != (lipgloss.NoColor{}) {
		t.Errorf("the foreground = %v, want none", got.GetForeground())
	}
}
