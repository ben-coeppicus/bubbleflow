package tea

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// input_test.go — the translation from Bubble Tea's messages into the
// engine's events.

func TestTheKeyIsTranslated(t *testing.T) {
	event := keyEvent(tea.KeyPressMsg{Code: 'a', Text: "a"})

	if event.Key != "a" {
		t.Errorf("the key = %q, want a", event.Key)
	}
	if event.Mods != 0 {
		t.Errorf("the modifiers = %v, want none", event.Mods)
	}
}

func TestTheModifiersAreTranslated(t *testing.T) {
	event := keyEvent(tea.KeyPressMsg{Code: 'a', Text: "a", Mod: tea.ModShift | tea.ModCtrl})

	if !event.Mods.Has(model.ModShift) {
		t.Error("the shift was lost")
	}
	if !event.Mods.Has(model.ModCtrl) {
		t.Error("the ctrl was lost")
	}
	if event.Mods.Has(model.ModAlt) {
		t.Error("the alt was not pressed")
	}
}

func TestTheMetaKeyIsTheSuperKey(t *testing.T) {
	event := keyEvent(tea.KeyPressMsg{Code: 'a', Text: "a", Mod: tea.ModMeta})

	if !event.Mods.Has(model.ModSuper) {
		t.Error("the meta key should be the super key")
	}
}

func TestTheMouseButtonsAreTranslated(t *testing.T) {
	cases := map[tea.MouseButton]model.MouseButton{
		tea.MouseLeft:   model.MouseLeft,
		tea.MouseMiddle: model.MouseMiddle,
		tea.MouseRight:  model.MouseRight,
	}

	for pressed, want := range cases {
		if got := button(pressed); got != want {
			t.Errorf("the button %v = %v, want %v", pressed, got, want)
		}
	}
}

func TestTheWheelDirectionIsTheCount(t *testing.T) {
	up := wheelEvent(tea.Mouse{Button: tea.MouseWheelUp})
	if up.Kind != model.PointerWheel {
		t.Errorf("the kind = %v, want a wheel", up.Kind)
	}
	if up.Count != 1 {
		t.Errorf("the count of an upward wheel = %d, want 1", up.Count)
	}

	down := wheelEvent(tea.Mouse{Button: tea.MouseWheelDown})
	if down.Count != -1 {
		t.Errorf("the count of a downward wheel = %d, want -1", down.Count)
	}
}
