package model

// KeyMap binds the keyboard actions.
//
// Every binding in the library lives in this one value, and there is one
// field per action (REQ-KEYS-001).
//
// Every action holds a list of key names, so an action can have several
// bindings. An empty list disables the action, which is how a host claims a
// key for itself.
//
// Key names use Bubble Tea's canonical form: "ctrl+a", "shift+tab", "+",
// "esc", "backspace" (REQ-KEYS-011).
type KeyMap struct {
	// Delete deletes the selection. Defaults to "delete" and "backspace".
	Delete []string

	// SelectAll selects every element. Defaults to "ctrl+a".
	SelectAll []string

	// MultiSelect toggles an element's membership in the selection.
	// Defaults to "ctrl" on most systems.
	MultiSelect []string

	// SelectionBox starts a rubber-band selection. Defaults to "shift".
	SelectionBox []string

	// PanActivation temporarily pans instead of acting. Defaults to "space".
	PanActivation []string

	// ZoomActivation allows the wheel to zoom when scroll-pan is on.
	// Defaults to "ctrl".
	ZoomActivation []string

	// MoveUp, MoveDown, MoveLeft and MoveRight nudge the selection.
	// Defaults to the arrow keys.
	MoveUp    []string
	MoveDown  []string
	MoveLeft  []string
	MoveRight []string

	// MoveStep is how far a nudge moves, in cells. Defaults to 1.
	MoveStep float64

	// MoveStepLarge is how far a nudge with the large-step modifier moves,
	// in cells. Defaults to 5.
	MoveStepLarge float64

	// FocusNext and FocusPrev cycle the keyboard focus. Defaults to "tab"
	// and "shift+tab".
	FocusNext []string
	FocusPrev []string

	// ChromeFocus moves the focus onto the chrome, so that the controls can
	// be reached from the keyboard. Defaults to "ctrl+g". The focus cycles
	// through the controls, and Enter activates the focused one.
	ChromeFocus []string

	// Confirm selects the focused element. Defaults to "enter".
	Confirm []string

	// ToggleSelect toggles the focused element's membership in the
	// selection. Defaults to "ctrl+enter".
	ToggleSelect []string

	// Connect starts a connection from the focused node and completes it on
	// the next focused node. Defaults to "c".
	//
	// It is the keyboard equivalent of the pointer's connection drag
	// (REQ-KEYS-011a).
	Connect []string

	// Reconnect detaches the focused edge's target end and re-attaches it to
	// the next focused node. Defaults to "r".
	//
	// It is the keyboard equivalent of the pointer's reconnect drag
	// (REQ-KEYS-011a).
	Reconnect []string

	// Resize turns the arrow keys into a resize of the focused node, and
	// back again. Defaults to "s".
	//
	// It is the keyboard equivalent of the pointer's resize drag
	// (REQ-KEYS-011a).
	Resize []string

	// ZoomIn and ZoomOut change the zoom. Defaults to "+" and "-".
	ZoomIn  []string
	ZoomOut []string

	// ZoomReset resets the zoom to 1. Defaults to "0".
	ZoomReset []string

	// FitView frames the whole graph. Defaults to "1".
	FitView []string

	// FocusSelection frames the current selection. Defaults to "f".
	FocusSelection []string

	// Cancel cancels a gesture or clears the selection. Defaults to "esc".
	Cancel []string

	// Quit asks the program to end. Defaults to "q" and "ctrl+c".
	//
	// It is a program action and not a graph action, so the help bar does
	// not show it: the bar lists the keys that act on the graph, and it is
	// at the width limit already.
	//
	// An empty list disables it, which is how a host keeps the key for
	// itself (REQ-KEYS-014).
	Quit []string
}

// DefaultKeyMap returns the default key bindings.
//
// The map is the single place every binding is defined (REQ-KEYS-001), and
// the bindings it returns are the ones REQ-KEYS-003 lists.
//
// The modifier names are the canonical ones the terminal reports: "ctrl",
// "alt", "shift", "meta" and "super". The "meta" and "super" bindings are
// what a Mac's Command key arrives as, so "cmd" is accepted as an alias
// (REQ-KEYS-003, REQ-KEYS-011).
//
// The *modifier* roles — the ones that are held rather than pressed — use
// "cmd" rather than "meta", because that is the name a user knows. It
// covers the Command key however the terminal reports it.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Delete:         []string{"delete", "backspace"},
		SelectAll:      []string{"ctrl+a", "meta+a", "super+a"},
		MultiSelect:    []string{"ctrl", "cmd"},
		SelectionBox:   []string{"shift"},
		PanActivation:  []string{"space"},
		ZoomActivation: []string{"ctrl", "cmd"},
		MoveUp:         []string{"up"},
		MoveDown:       []string{"down"},
		MoveLeft:       []string{"left"},
		MoveRight:      []string{"right"},
		MoveStep:       1,
		MoveStepLarge:  5,
		FocusNext:      []string{"tab"},
		FocusPrev:      []string{"shift+tab"},
		ChromeFocus:    []string{"ctrl+g"},
		Confirm:        []string{"enter", "space"},
		ToggleSelect:   []string{"ctrl+enter", "ctrl+space", "meta+enter", "meta+space"},
		Connect:        []string{"c"},
		Reconnect:      []string{"r"},
		Resize:         []string{"s"},
		ZoomIn:         []string{"+", "="},
		ZoomOut:        []string{"-"},
		ZoomReset:      []string{"0"},
		FitView:        []string{"1", "ctrl+0", "meta+0", "super+0"},
		FocusSelection: []string{"f"},
		Cancel:         []string{"esc"},
		Quit:           []string{"q", "ctrl+c"},
	}
}
