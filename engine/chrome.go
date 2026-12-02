package engine

import "slices"

// chrome.go — the chrome: the background, the controls and the panels.
//
// The chrome is the fixed furniture around the graph. Two things live here
// that the graph itself does not know about:
//
//   - the *chrome focus*, which is a second kind of focus: the graph has an
//     element focus (a node or an edge), and the chrome has its own, so that
//     the controls can be reached from the keyboard (REQ-CHROME-012);
//   - the *interactivity lock*, which stops pointer gestures from changing
//     the graph while leaving panning and zooming alone (REQ-CHROME-013).

// ControlAction is what a control button does.
type ControlAction int

// The control actions.
const (
	// ControlZoomIn zooms the viewport in.
	ControlZoomIn ControlAction = iota
	// ControlZoomOut zooms the viewport out.
	ControlZoomOut
	// ControlFitView frames the whole graph.
	ControlFitView
	// ControlLock toggles the interactivity lock.
	ControlLock
)

// String returns the lower-case name of the action.
func (a ControlAction) String() string {
	switch a {
	case ControlZoomIn:
		return "zoom-in"
	case ControlZoomOut:
		return "zoom-out"
	case ControlFitView:
		return "fit-view"
	case ControlLock:
		return "lock"
	}
	return "unknown"
}

// ID returns the id of the control button that performs the action.
//
// The id is what the renderer gives the button's layer and what a pointer
// event is resolved against, so the two never have to agree out of band.
func (a ControlAction) ID() string {
	return "control:" + a.String()
}

// ControlIDPrefix is the prefix of every control button's id.
const ControlIDPrefix = "control:"

// controlActions returns the actions the options ask for, in the order they
// are drawn.
//
// The list is empty when the controls are disabled: the renderer draws
// nothing, so the engine must not offer the buttons to the keyboard either
// (REQ-CHROME-015).
func controlActions(opts Options) []ControlAction {
	controls := opts.Chrome.Controls
	if !controls.Enabled {
		return nil
	}

	var actions []ControlAction
	if controls.ShowZoom {
		actions = append(actions, ControlZoomIn, ControlZoomOut)
	}
	if controls.ShowFitView {
		actions = append(actions, ControlFitView)
	}
	if controls.ShowLock {
		actions = append(actions, ControlLock)
	}
	return actions
}

// ControlIDs returns the ids of the control buttons that are drawn.
//
// The renderer uses them as the layers' ids, and the keyboard uses them as
// the focus targets, so that the two can never disagree.
func (s *Store) ControlIDs() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.controlIDsLocked()
}

// controlIDsLocked returns the ids of the control buttons that are drawn.
//
// The caller holds the lock.
func (s *Store) controlIDsLocked() []string {
	actions := controlActions(s.opts)

	ids := make([]string, 0, len(actions))
	for _, action := range actions {
		ids = append(ids, action.ID())
	}
	return ids
}

// SetChromeFocus moves the chrome focus to the element with the given id.
//
// An empty id clears the chrome focus. The id is one of the control ids
// returned by [Store.ControlIDs].
func (s *Store) SetChromeFocus(id string) {
	s.mu.Lock()

	if id != "" && !slices.Contains(s.controlIDsLocked(), id) {
		s.mu.Unlock()
		return
	}

	if s.chromeFocus == id && s.focusedID == "" {
		s.mu.Unlock()
		return
	}

	s.chromeFocus = id
	if id != "" {
		// The chrome has the focus, so the graph does not.
		s.focusedID = ""
	}
	s.revision++

	s.mu.Unlock()

	s.finish()
}

// ChromeFocus returns the id of the focused chrome element, if any.
func (s *Store) ChromeFocus() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.chromeFocus
}

// SetInteractive locks or unlocks the graph.
//
// While the graph is locked, no pointer gesture changes it: dragging a node
// does nothing, and no edge is created. Panning and zooming still work, so
// that the graph can be inspected (REQ-CHROME-013).
func (s *Store) SetInteractive(interactive bool) {
	s.mu.Lock()

	if s.interactive == interactive {
		s.mu.Unlock()
		return
	}

	s.interactive = interactive
	s.revision++

	s.mu.Unlock()

	s.finish()
}

// Interactive reports whether pointer gestures may change the graph.
func (s *Store) Interactive() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.interactive
}

// ActivateControl performs a control action, as if its button had been
// clicked.
//
// It reports whether the id names a control.
func (s *Store) ActivateControl(id string) bool {
	s.mu.Lock()

	var d deferred
	handled := s.activateControlLocked(id, &d)
	s.events = append(s.events, d.commit...)
	s.mu.Unlock()

	s.runEvents()
	s.publish()

	return handled
}

// activateControlLocked performs a control action.
//
// The caller holds the lock.
func (s *Store) activateControlLocked(id string, d *deferred) bool {
	switch id {
	case ControlZoomIn.ID():
		s.zoomAtLocked(s.opts.Viewport.ZoomStep, s.anchorPointLocked())
		return true
	case ControlZoomOut.ID():
		s.zoomAtLocked(1/s.opts.Viewport.ZoomStep, s.anchorPointLocked())
		return true
	case ControlFitView.ID():
		return s.fitViewLocked(FitViewOptions{}) == nil
	case ControlLock.ID():
		s.interactive = !s.interactive
		s.revision++
		return true
	}
	return false
}
