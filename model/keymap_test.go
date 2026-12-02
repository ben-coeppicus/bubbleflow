package model

import (
	"testing"
)

// keymap_test.go — the key map and the key events.

func TestDefaultKeyMap(t *testing.T) {
	k := DefaultKeyMap()

	if len(k.Delete) != 2 {
		t.Errorf("delete bindings = %v", k.Delete)
	}
	if k.MoveStep != 1 || k.MoveStepLarge != 5 {
		t.Errorf("move steps = %v %v", k.MoveStep, k.MoveStepLarge)
	}
}

// TestTheKeyEventHelpers checks the key event.
func TestTheKeyEventHelpers(t *testing.T) {
	if (KeyEvent{Key: "a"}).IsDown() != true {
		t.Error("a key press is down")
	}
	if (KeyEvent{Key: "a", Released: true}).IsDown() != false {
		t.Error("a key release is not down")
	}
}
