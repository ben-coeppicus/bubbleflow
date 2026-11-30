package tea

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/ben-coeppicus/bubbleflow/core"
)

// doubleClickWindow is how long two clicks may be apart and still count as a
// double click.
const doubleClickWindow = 400 * time.Millisecond

// doubleClickDistance is how far apart two clicks may be, in cells, and still
// count as a double click.
const doubleClickDistance = 1

// keyEvent translates a key press into the engine's key event.
//
// The engine works with key *names* rather than key codes, so the same key map
// works with any adapter.
func keyEvent(key tea.KeyPressMsg) core.KeyEvent {
	return core.KeyEvent{
		Key:  key.String(),
		Mods: modifiers(key.Mod),
	}
}

// modifiers translates Bubble Tea's modifiers into the engine's.
func modifiers(mod tea.KeyMod) core.Modifiers {
	var mods core.Modifiers
	if mod&tea.ModShift != 0 {
		mods |= core.ModShift
	}
	if mod&tea.ModAlt != 0 {
		mods |= core.ModAlt
	}
	if mod&tea.ModCtrl != 0 {
		mods |= core.ModCtrl
	}
	if mod&tea.ModSuper != 0 || mod&tea.ModMeta != 0 {
		mods |= core.ModSuper
	}
	return mods
}

// pointerEvent translates a mouse message into the engine's pointer event.
func pointerEvent(kind core.PointerKind, mouse tea.Mouse) core.PointerEvent {
	return core.PointerEvent{
		Kind:   kind,
		Button: button(mouse.Button),
		X:      float64(mouse.X),
		Y:      float64(mouse.Y),
		Mods:   modifiers(mouse.Mod),
		Count:  1,
	}
}

// wheelEvent translates a wheel message into the engine's pointer event.
//
// The wheel arrives as a button rather than a direction, so the direction
// becomes the event's count: one for up, minus one for down.
func wheelEvent(mouse tea.Mouse) core.PointerEvent {
	event := pointerEvent(core.PointerWheel, mouse)

	switch mouse.Button {
	case tea.MouseWheelUp:
		event.Count = 1
	case tea.MouseWheelDown:
		event.Count = -1
	default:
		event.Count = 0
	}

	return event
}

// button translates a mouse button into the engine's.
func button(b tea.MouseButton) core.MouseButton {
	switch b {
	case tea.MouseMiddle:
		return core.MouseMiddle
	case tea.MouseRight:
		return core.MouseRight
	default:
		return core.MouseLeft
	}
}

// handleClick turns a press into a press, or into a double click when it
// follows another press closely enough.
//
// Bubble Tea reports presses, not double clicks, so the timing is kept here —
// the engine is told the click count and never has to infer it.
//
// Only the press is forwarded. The release arrives separately, as a
// MouseReleaseMsg, and a drag is a press, some motions and a release.
func (m *Model) handleClick(msg tea.MouseClickMsg) (bool, tea.Cmd) {
	mouse := tea.Mouse(msg)

	if m.isDoubleClick(mouse) {
		m.lastClick = time.Time{}
		m.store.HandlePointer(core.PointerEvent{
			Kind:   core.PointerDoubleClick,
			Button: button(mouse.Button),
			X:      float64(mouse.X),
			Y:      float64(mouse.Y),
			Mods:   modifiers(mouse.Mod),
			Count:  2,
		})
		return true, nil
	}

	m.lastClick = time.Now()
	m.lastClickX, m.lastClickY = mouse.X, mouse.Y

	m.store.HandlePointer(pointerEvent(core.PointerDown, mouse))
	return true, nil
}

// isDoubleClick reports whether this click follows another closely enough to
// be a double click.
func (m *Model) isDoubleClick(mouse tea.Mouse) bool {
	if m.lastClick.IsZero() {
		return false
	}
	if time.Since(m.lastClick) > doubleClickWindow {
		return false
	}
	if abs(mouse.X-m.lastClickX) > doubleClickDistance {
		return false
	}
	if abs(mouse.Y-m.lastClickY) > doubleClickDistance {
		return false
	}
	return true
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
