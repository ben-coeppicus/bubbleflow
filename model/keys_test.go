package model

import "testing"

// keys_test.go — the key names, and how a binding matches an event.

func TestTheCommandKeyBindingsAreLive(t *testing.T) {
	// The names the terminal actually reports.
	for _, name := range []string{"meta+a", "super+a"} {
		if !KeyMatches("cmd+a", KeyEvent{Key: name}.Normalised()) {
			t.Errorf("%q does not match %q", "cmd+a", name)
		}
	}
	if !KeyMatches("meta+a", KeyEvent{Key: "cmd+a"}.Normalised()) {
		t.Error("\"cmd+a\" does not match \"meta+a\"")
	}
}

func TestAShiftedKeyStillMatchesItsBinding(t *testing.T) {
	// The binding "right" matches a plain right and a shifted one.
	if !KeyMatches("right", KeyEvent{Key: "right"}.Normalised()) {
		t.Error("\"right\" does not match \"right\"")
	}
	if !KeyMatches("right", KeyEvent{Key: "shift+right"}.Normalised()) {
		t.Error("\"right\" does not match \"shift+right\"")
	}

	// But a command modifier is a different command.
	if KeyMatches("right", KeyEvent{Key: "ctrl+right"}.Normalised()) {
		t.Error("\"right\" matched \"ctrl+right\"")
	}

	// A binding that names a modifier needs it.
	if KeyMatches("ctrl+a", KeyEvent{Key: "a"}.Normalised()) {
		t.Error("\"ctrl+a\" matched a plain \"a\"")
	}
	if !KeyMatches("ctrl+a", KeyEvent{Key: "ctrl+a"}.Normalised()) {
		t.Error("\"ctrl+a\" does not match \"ctrl+a\"")
	}
}

func TestTheMostSpecificBindingWins(t *testing.T) {
	// A binding that names its modifiers beats a bare one, so that
	// "shift+tab" moves the focus back rather than forward (REQ-KEYS-004).
	keymap := DefaultKeyMap()

	role, ok := MatchRole(keymap, KeyEvent{Key: "shift+tab"}.Normalised())
	if !ok {
		t.Fatal("the binding did not match")
	}
	if role != "FocusPrev" {
		t.Errorf("the role = %q, want FocusPrev", role)
	}

	// A bare tab still moves the focus forward.
	role, ok = MatchRole(keymap, KeyEvent{Key: "tab"}.Normalised())
	if !ok {
		t.Fatal("the binding did not match")
	}
	if role != "FocusNext" {
		t.Errorf("the role = %q, want FocusNext", role)
	}
}
