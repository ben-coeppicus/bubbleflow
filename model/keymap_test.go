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

// TestTheDefaultKeyMapBindsTheQuitKey checks that the default key map
// leaves the program (REQ-KEYS-014).
func TestTheDefaultKeyMapBindsTheQuitKey(t *testing.T) {
	k := DefaultKeyMap()

	if len(k.Quit) != 2 {
		t.Errorf("quit bindings = %v", k.Quit)
	}
}
