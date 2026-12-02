package model

import "strings"

// keys.go — key names.
//
// A key binding is written as a name: "up", "shift+right", "ctrl+g". The
// model owns the vocabulary: the key map is part of it, and the help bar
// renders it, so the names and the matching rules belong here rather than in
// the engine that reads them.

// KeyMatches reports whether a binding names the event's key.
//
// The event is expected to be normalised, so that its modifiers are in
// `Mods` and its key is the bare name.
//
// The base key must be the same. The modifiers must then agree:
//
//   - every modifier the binding names must be held;
//   - no *command* modifier — ctrl, alt or super — may be held unless the
//     binding names it.
//
// Shift is not a command modifier: it varies an action rather than replacing
// it, so the binding "right" matches "shift+right", and the action itself
// decides what a shift means. That is how "shift+right" nudges further than
// "right" (REQ-KEYS-006).
func KeyMatches(binding string, ev KeyEvent) bool {
	bindingBase, bindingMods := splitKey(binding)

	if !sameKey(bindingBase, ev.Key) {
		return false
	}

	// Every modifier the binding names must be held.
	if bindingMods&^ev.Mods != 0 {
		return false
	}

	// No command modifier may be held unless the binding names it.
	const commandMods = ModCtrl | ModAlt | ModSuper
	return ev.Mods&commandMods&^bindingMods == 0
}

// splitKey splits a key name into its base key and its modifiers.
//
// The base key is the part after the modifiers, so "ctrl+shift+a" is the key
// "a" with the ctrl and shift modifiers.
func splitKey(name string) (string, Modifiers) {
	name = strings.ToLower(name)

	var mods Modifiers

	for {
		prefix, rest, ok := strings.Cut(name, "+")
		if !ok {
			break
		}

		switch prefix {
		case "ctrl", "control":
			mods |= ModCtrl
		case "alt", "option":
			mods |= ModAlt
		case "shift":
			mods |= ModShift
		case "cmd", "command", "super", "meta":
			mods |= ModSuper
		default:
			// Not a modifier: the rest of the name is the key.
			return name, mods
		}

		name = rest
	}

	return name, mods
}

// sameKey reports whether two key names are the same.
//
// The comparison is case-insensitive, and "cmd" and "super" are aliases for
// "meta" (REQ-KEYS-011).
func sameKey(a, b string) bool {
	return strings.EqualFold(a, b)
}
