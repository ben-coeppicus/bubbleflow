package model

import (
	"testing"
)

// enums_test.go — the enumerations and their names.

func TestEnumStrings(t *testing.T) {
	cases := map[string]string{
		PositionTop.String():    "top",
		PositionRight.String():  "right",
		PositionBottom.String(): "bottom",
		PositionLeft.String():   "left",
		HandleSource.String():   "source",
		HandleTarget.String():   "target",
		MarkerArrow.String():    "arrow",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// TestTheEnumStrings checks the names the enums report.
func TestTheEnumStrings(t *testing.T) {
	cases := []struct {
		got  string
		want string
	}{
		{PositionTop.String(), "top"},
		{PositionRight.String(), "right"},
		{PositionBottom.String(), "bottom"},
		{PositionLeft.String(), "left"},
		{HandleSource.String(), "source"},
		{HandleTarget.String(), "target"},
		{HandleModeAuto.String(), "auto"},
		{MarkerNone.String(), "none"},
		{MarkerArrow.String(), "arrow"},
		{SelectionFull.String(), "full"},
		{SelectionPartial.String(), "partial"},
		{ConnectionStrict.String(), "strict"},
		{ConnectionLoose.String(), "loose"},
		{PanScrollFree.String(), "free"},
		{PanScrollVertical.String(), "vertical"},
		{PanScrollHorizontal.String(), "horizontal"},
		{GestureNone.String(), "none"},
		{GestureDragNodes.String(), "drag-nodes"},
		{GesturePan.String(), "pan"},
		{GestureSelect.String(), "select"},
		{GestureConnect.String(), "connect"},
		{GestureReconnect.String(), "reconnect"},
		{GestureResize.String(), "resize"},
		{ChangeAdd.String(), "add"},
		{ChangeRemove.String(), "remove"},
		{ChangeReplace.String(), "replace"},
		{ChangeUpdate.String(), "update"},
		{ChangePosition.String(), "position"},
		{ChangeDimensions.String(), "dimensions"},
		{ChangeSelect.String(), "select"},
		{ChangeData.String(), "data"},
	}

	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("the name is %q, want %q", c.got, c.want)
		}
	}
}

// TestThePositionHelpers checks the sides and their opposites.
func TestThePositionHelpers(t *testing.T) {
	if PositionTop.Opposite() != PositionBottom {
		t.Error("the opposite of the top is the bottom")
	}
	if PositionLeft.Opposite() != PositionRight {
		t.Error("the opposite of the left is the right")
	}
	if !PositionLeft.IsHorizontal() || !PositionRight.IsHorizontal() {
		t.Error("the left and the right are horizontal")
	}
	if PositionTop.IsHorizontal() || PositionBottom.IsHorizontal() {
		t.Error("the top and the bottom are not horizontal")
	}
}

func TestTheMouseButtonsAreNamed(t *testing.T) {
	if MouseLeft.String() != "left" {
		t.Error("the left button is left")
	}
	if MouseMiddle.String() != "middle" {
		t.Error("the middle button is middle")
	}
	if MouseRight.String() != "right" {
		t.Error("the right button is right")
	}
}

func TestThePointerKindsAreNamed(t *testing.T) {
	cases := map[PointerKind]string{
		PointerDown:        "down",
		PointerUp:          "up",
		PointerMove:        "move",
		PointerWheel:       "wheel",
		PointerDoubleClick: "doubleclick",
	}

	for kind, want := range cases {
		if kind.String() != want {
			t.Errorf("the name is %q, want %q", kind.String(), want)
		}
	}
}
