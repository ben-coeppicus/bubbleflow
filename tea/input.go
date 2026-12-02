package tea

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/ben-coeppicus/bubbleflow/engine"
	"github.com/ben-coeppicus/bubbleflow/model"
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
func keyEvent(key tea.KeyPressMsg) model.KeyEvent {
	return model.KeyEvent{
		Key:  key.String(),
		Mods: modifiers(key.Mod),
	}
}

// modifiers translates Bubble Tea's modifiers into the engine's.
func modifiers(mod tea.KeyMod) model.Modifiers {
	var mods model.Modifiers
	if mod&tea.ModShift != 0 {
		mods |= model.ModShift
	}
	if mod&tea.ModAlt != 0 {
		mods |= model.ModAlt
	}
	if mod&tea.ModCtrl != 0 {
		mods |= model.ModCtrl
	}
	if mod&tea.ModSuper != 0 || mod&tea.ModMeta != 0 {
		mods |= model.ModSuper
	}
	return mods
}

// pointerEvent translates a mouse message into the engine's pointer event.
func pointerEvent(kind model.PointerKind, mouse tea.Mouse) model.PointerEvent {
	return model.PointerEvent{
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
func wheelEvent(mouse tea.Mouse) model.PointerEvent {
	event := pointerEvent(model.PointerWheel, mouse)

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
func button(b tea.MouseButton) model.MouseButton {
	switch b {
	case tea.MouseMiddle:
		return model.MouseMiddle
	case tea.MouseRight:
		return model.MouseRight
	default:
		return model.MouseLeft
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

	// The chrome is resolved before the event reaches the engine: a click
	// on a panel or a toolbar is not the graph's business, and a click on a
	// control performs the control's action (REQ-CHROME-011).
	if id, ok := m.chromeHit(mouse); ok {
		if m.handleChrome(id, pointerEvent(model.PointerDown, mouse)) {
			return true, nil
		}
	}

	if m.isDoubleClick(mouse) {
		m.lastClick = time.Time{}
		m.store.HandlePointer(model.PointerEvent{
			Kind:   model.PointerDoubleClick,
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

	m.store.HandlePointer(pointerEvent(model.PointerDown, mouse))
	m.panning = m.store.Gesture().Active()

	return true, nil
}

// chromeHit returns the id of the chrome element under the pointer.
func (m *Model) chromeHit(mouse tea.Mouse) (string, bool) {
	if m.lastFrame == nil {
		return "", false
	}
	return m.lastFrame.ChromeHit(mouse.X, mouse.Y)
}

// handleChrome deals with a pointer event that landed on the chrome.
//
// It reports whether the event was consumed: it always is, because a click on
// a panel must not clear the selection.
func (m *Model) handleChrome(id string, ev model.PointerEvent) bool {
	if strings.HasPrefix(id, "toolbar:") && m.opts.OnToolbarClick != nil {
		if m.opts.OnToolbarClick(id, ev) {
			return true
		}
	}

	if m.opts.OnChromeClick != nil {
		if m.opts.OnChromeClick(id, ev) {
			return true
		}
	}

	if strings.HasPrefix(id, engine.ControlIDPrefix) {
		m.store.ActivateControl(id)
		return true
	}

	// A panel: the event is swallowed, so that the graph does not see it.
	return true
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
