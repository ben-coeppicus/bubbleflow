package core

import (
	"fmt"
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
		{"ZoomIn", keymap.ZoomIn},
		{"ZoomOut", keymap.ZoomOut},
		{"ZoomReset", keymap.ZoomReset},
		{"FitView", keymap.FitView},
		{"FocusSelection", keymap.FocusSelection},
		{"Cancel", keymap.Cancel},
	}
}

// checkKeyMap reports whether two actions are bound to the same key.
//
// The comparison is case-insensitive, because a terminal's key names are: `F`
// and `f` are the same key with a different shift.
func checkKeyMap(keymap KeyMap) error {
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
