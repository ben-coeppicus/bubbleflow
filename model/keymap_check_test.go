package model

import "testing"

// keymap_check_test.go — the key map's own check: no two actions on one key.

func TestTheDefaultKeyMapHasNoConflict(t *testing.T) {
	if err := CheckKeyMap(DefaultKeyMap()); err != nil {
		t.Errorf("the default key map has a conflict: %v", err)
	}
}

func TestTwoActionsOnOneKeyAreRejected(t *testing.T) {
	keymap := DefaultKeyMap()
	keymap.Delete = []string{"delete", "delete"}

	if err := CheckKeyMap(keymap); err == nil {
		t.Error("a key map with two actions on one key should be rejected")
	}
}

func TestTheKeyMapRolesAreNamed(t *testing.T) {
	roles := KeyMapRoles()
	if len(roles) == 0 {
		t.Fatal("the key map should have roles")
	}

	seen := map[string]bool{}
	for _, role := range roles {
		if role == "" {
			t.Error("a role should not be empty")
		}
		if seen[role] {
			t.Errorf("the role %q is listed twice", role)
		}
		seen[role] = true
	}
}
