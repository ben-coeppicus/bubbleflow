package model

import "testing"

// input_test.go — the input events: the keys and the pointer.

func TestTheKeyEventHelpers(t *testing.T) {
	if !(KeyEvent{Key: "a"}).IsDown() {
		t.Error("a key press is down")
	}
	if (KeyEvent{Key: "a", Released: true}).IsDown() {
		t.Error("a key release is not down")
	}
}

func TestTheKeyEventIsNormalised(t *testing.T) {
	// A host may report the modifiers in the key name, in the modifiers
	// field, or in both.
	event := KeyEvent{Key: "shift+right"}.Normalised()

	if event.Key != "right" {
		t.Errorf("the key = %q, want right", event.Key)
	}
	if !event.Mods.Has(ModShift) {
		t.Error("the shift should be in the modifiers")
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
		if got := kind.String(); got != want {
			t.Errorf("the pointer kind %d = %q, want %q", kind, got, want)
		}
	}
}

func TestTheMouseButtonsAreNamed(t *testing.T) {
	cases := map[MouseButton]string{
		MouseLeft:   "left",
		MouseMiddle: "middle",
		MouseRight:  "right",
	}

	for button, want := range cases {
		if got := button.String(); got != want {
			t.Errorf("the mouse button %d = %q, want %q", button, got, want)
		}
	}
}

func TestTheModifiersAreHeld(t *testing.T) {
	mods := ModCtrl | ModShift

	if !mods.Has(ModCtrl) {
		t.Error("the ctrl should be held")
	}
	if !mods.Has(ModShift) {
		t.Error("the shift should be held")
	}
	if mods.Has(ModAlt) {
		t.Error("the alt should not be held")
	}
}
