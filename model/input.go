package model

import "time"

// PointerKind is the kind of a pointer event.
type PointerKind int

// The pointer event kinds.
const (
	// PointerDown is a button being pressed.
	PointerDown PointerKind = iota
	// PointerUp is a button being released.
	PointerUp
	// PointerMove is the pointer moving.
	PointerMove
	// PointerWheel is the wheel turning.
	PointerWheel
	// PointerDoubleClick is a double click.
	PointerDoubleClick
)

// String returns the lower-case name of the event kind.
func (p PointerKind) String() string {
	switch p {
	case PointerDown:
		return "down"
	case PointerUp:
		return "up"
	case PointerMove:
		return "move"
	case PointerWheel:
		return "wheel"
	case PointerDoubleClick:
		return "doubleclick"
	}
	return "unknown"
}

// MouseButton is a mouse button.
type MouseButton int

// The mouse buttons.
const (
	MouseLeft MouseButton = iota
	MouseMiddle
	MouseRight
)

// String returns the lower-case name of the button.
func (m MouseButton) String() string {
	switch m {
	case MouseMiddle:
		return "middle"
	case MouseRight:
		return "right"
	}
	return "left"
}

// Modifiers is a bitmask of the modifier keys that were held.
type Modifiers uint8

// The modifier keys.
const (
	ModShift Modifiers = 1 << iota
	ModAlt
	ModCtrl
	ModSuper
)

// Has reports whether the mask contains the given modifier.
func (m Modifiers) Has(mod Modifiers) bool { return m&mod != 0 }

// PointerEvent is a normalised pointer event.
//
// The engine speaks only this type, which is what makes it testable without a
// terminal and portable between TUI stacks (REQ-INPUT-001, REQ-STORE-041).
//
// The event carries the pointer kind, the button, the position, the modifiers,
// the click count and the time (REQ-INPUT-002). The click count is supplied by
// the adapter: the engine never infers a double click from timing
// (REQ-INPUT-122).
type PointerEvent struct {
	// Kind is the kind of event.
	Kind PointerKind

	// Button is the button the event refers to.
	Button MouseButton

	// X and Y are the pointer's position in screen cells.
	//
	// The engine converts them to flow space with the current viewport
	// (REQ-INPUT-003, REQ-STORE-042).
	X, Y float64

	// Mods are the modifier keys that were held.
	Mods Modifiers

	// Count is the click count: 1 for a single click, 2 for a double click.
	Count int

	// Time is when the event happened.
	Time time.Time
}

// KeyEvent is a normalised key press.
type KeyEvent struct {
	// Key is the key's canonical name, such as "ctrl+a", "shift+tab", "+"
	// or "esc".
	Key string

	// Mods are the modifier keys that were held.
	Mods Modifiers

	// Released is true for a key being released. The zero value is a key
	// press, which is what a host that does not report releases sends.
	Released bool
}

// IsDown reports whether the event is a key press rather than a release.
func (e KeyEvent) IsDown() bool { return !e.Released }

// Normalised returns the event with its modifiers and its key name in
// agreement.
//
// A host may report the modifiers in the key name ("shift+right") or in the
// modifiers field, or in both. The normalised event reports them in both,
// so that the rest of the engine only has to look in one place.
func (e KeyEvent) Normalised() KeyEvent {
	base, mods := splitKey(e.Key)
	e.Key = base
	e.Mods |= mods
	return e
}
