package model

import (
	"fmt"
	"math/bits"
	"sort"
	"strings"
)

// keymap.go — checking the key map.
//
// Two actions bound to the same key is a bug in the host's configuration: the
// flow would have to pick one of them, and the user would have to guess which
// (REQ-INPUT-005).

// keyRoles are the key map's roles, in the order they are checked.
//
// The *modifier* roles — the ones that are held rather than pressed — are not
// in the list: a modifier and an action never conflict, because one is held
// while the other is pressed.
func keyRoles(keymap KeyMap) []struct {
	name string
	keys []string
} {
	return []struct {
		name string
		keys []string
	}{
		{"Delete", keymap.Delete},
		{"SelectAll", keymap.SelectAll},
		{"Confirm", keymap.Confirm},
		{"ToggleSelect", keymap.ToggleSelect},
		{"Connect", keymap.Connect},
		{"Reconnect", keymap.Reconnect},
		{"Resize", keymap.Resize},
		{"FocusNext", keymap.FocusNext},
		{"FocusPrev", keymap.FocusPrev},
		{"ChromeFocus", keymap.ChromeFocus},
		{"MoveUp", keymap.MoveUp},
		{"MoveDown", keymap.MoveDown},
		{"MoveLeft", keymap.MoveLeft},
		{"MoveRight", keymap.MoveRight},
		{"ZoomIn", keymap.ZoomIn},
		{"ZoomOut", keymap.ZoomOut},
		{"ZoomReset", keymap.ZoomReset},
		{"FitView", keymap.FitView},
		{"FocusSelection", keymap.FocusSelection},
		{"Cancel", keymap.Cancel},
		{"Quit", keymap.Quit},
	}
}

// matchRole returns the role whose binding matches the event.
//
// When several bindings could match, the most specific one wins: a binding
// that names its modifiers beats a bare one. So "shift+tab" is the focus-back
// binding rather than the focus-forward one, and "ctrl+a" is the select-all
// binding rather than a bare "a" (REQ-KEYS-004).
//
// A bare binding still matches a key that is pressed with a modifier the
// binding does not name, because a shift varies an action rather than
// replacing it: "right" matches "shift+right", and the action itself decides
// what a shift means (REQ-KEYS-006).
func MatchRole(keymap KeyMap, ev KeyEvent) (string, bool) {
	best := ""
	bestModifiers := -1

	for _, role := range keyRoles(keymap) {
		for _, binding := range role.keys {
			if !KeyMatches(binding, ev) {
				continue
			}
			if count := bindingModifiers(binding); count > bestModifiers {
				best = role.name
				bestModifiers = count
			}
		}
	}

	return best, best != ""
}

// bindingModifiers returns how many modifiers a binding names.
//
// It is what makes a binding more specific than another.
func bindingModifiers(binding string) int {
	_, mods := splitKey(binding)
	return bits.OnesCount8(uint8(mods))
}

// CheckKeyMap reports whether two actions are bound to the same key.
//
// The comparison is case-insensitive, because a terminal's key names are: `F`
// and `f` are the same key with a different shift.
func CheckKeyMap(keymap KeyMap) error {
	roles := keyRoles(keymap)

	owners := map[string]string{}

	for _, role := range roles {
		for _, key := range role.keys {
			name := strings.ToLower(key)
			if name == "" {
				continue
			}
			if owner, taken := owners[name]; taken {
				return fmt.Errorf("%w: the key %q is bound to both %s and %s",
					ErrInvalid, key, owner, role.name)
			}
			owners[name] = role.name
		}
	}

	return nil
}

// KeyMapRoles returns the names of the key map's roles, in the order they are
// checked.
//
// It is what the help bar and the documentation read.
func KeyMapRoles() []string {
	roles := keyRoles(DefaultKeyMap())

	names := make([]string, 0, len(roles))
	for _, role := range roles {
		names = append(names, role.name)
	}
	sort.Strings(names)
	return names
}
