package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// The chrome tests cover the controls: their ids, their keyboard focus, and
// the interactivity lock.

// chromeStore returns a store with the controls enabled and a node to drag.
func chromeStore(t *testing.T) *Store {
	t.Helper()

	store := newTestStore(t)
	store.SetSize(120, 40)

	a := model.NewNode("a", model.Point{X: 10, Y: 5}, "A")
	a.WithSize(20, 5)

	if err := store.SetNodes([]model.Node{a}); err != nil {
		t.Fatalf("SetNodes: %v", err)
	}
	return store
}

func TestTheControlIDsFollowTheOptions(t *testing.T) {
	store := chromeStore(t)

	ids := store.ControlIDs()
	want := []string{
		ControlZoomIn.ID(),
		ControlZoomOut.ID(),
		ControlFitView.ID(),
		ControlLock.ID(),
	}

	if len(ids) != len(want) {
		t.Fatalf("the control ids are %v, want %v", ids, want)
	}
	for i, id := range ids {
		if id != want[i] {
			t.Errorf("the control ids are %v, want %v", ids, want)
			break
		}
	}
}

func TestAHiddenControlIsNotListed(t *testing.T) {
	store := chromeStore(t)
	store.opts.Chrome.Controls.ShowFitView = false

	for _, id := range store.ControlIDs() {
		if id == ControlFitView.ID() {
			t.Error("the fit-view control should be hidden")
		}
	}
}

// TestTheDisabledControlsAreNotListed checks that the engine does not offer
// the keyboard focus targets of buttons the renderer does not draw.
//
// The renderer draws nothing when the controls are disabled, so the engine
// must not hand the keyboard a button that cannot be seen (REQ-CHROME-014).
func TestTheDisabledControlsAreNotListed(t *testing.T) {
	store := chromeStore(t)
	store.opts.Chrome.Controls.Enabled = false

	if ids := store.ControlIDs(); len(ids) != 0 {
		t.Errorf("the control ids are %v, want none", ids)
	}
}

// TestTheDisabledControlsCannotBeFocused checks that the chrome focus does
// not settle on a control that is not drawn.
func TestTheDisabledControlsCannotBeFocused(t *testing.T) {
	store := chromeStore(t)
	store.opts.Chrome.Controls.Enabled = false

	store.SetChromeFocus(ControlZoomIn.ID())

	if got := store.ChromeFocus(); got != "" {
		t.Errorf("the chrome focus is %q, want none", got)
	}
}

func TestTheChromeFocusReachesTheControls(t *testing.T) {
	store := chromeStore(t)

	if !store.HandleKey(model.KeyEvent{Key: "ctrl+g"}) {
		t.Fatal("the chrome focus key was not consumed")
	}
	if store.ChromeFocus() == "" {
		t.Fatal("the chrome focus did not move")
	}

	first := store.ChromeFocus()
	store.HandleKey(model.KeyEvent{Key: "ctrl+g"})
	if store.ChromeFocus() == first {
		t.Error("the chrome focus did not move to the next control")
	}
}

func TestEnterActivatesTheFocusedControl(t *testing.T) {
	store := chromeStore(t)

	store.HandleKey(model.KeyEvent{Key: "ctrl+g"})
	if store.ChromeFocus() != ControlZoomIn.ID() {
		t.Fatalf("the chrome focus is %q, want the zoom-in control", store.ChromeFocus())
	}

	before := store.Viewport().Zoom
	store.HandleKey(model.KeyEvent{Key: "enter"})

	if store.Viewport().Zoom <= before {
		t.Errorf("the zoom is %v, want it to have grown from %v", store.Viewport().Zoom, before)
	}
}

func TestTheLockStopsTheGestures(t *testing.T) {
	store := chromeStore(t)

	store.SetInteractive(false)

	start := screen(store, model.Point{X: 15, Y: 6})
	down(store, start)
	move(store, model.Point{X: start.X + 10, Y: start.Y})
	up(store, model.Point{X: start.X + 10, Y: start.Y})

	node, _ := store.Node("a")
	if node.Position.X != 10 {
		t.Errorf("the node is at x %v, want it to have stayed at 10", node.Position.X)
	}
}

func TestTheLockLeavesTheViewportAlone(t *testing.T) {
	store := chromeStore(t)
	store.SetInteractive(false)

	before := store.Viewport()
	store.HandleKey(model.KeyEvent{Key: "+"})

	if store.Viewport().Zoom == before.Zoom {
		t.Error("the zoom should still work while the graph is locked")
	}
}

func TestTheLockButtonTogglesTheLock(t *testing.T) {
	store := chromeStore(t)

	if !store.Interactive() {
		t.Fatal("the graph should start unlocked")
	}

	store.ActivateControl(ControlLock.ID())

	if store.Interactive() {
		t.Error("the lock button should have locked the graph")
	}
}

func TestActivatingAnUnknownControlDoesNothing(t *testing.T) {
	store := chromeStore(t)

	if store.ActivateControl("control:nope") {
		t.Error("an unknown control should not be activated")
	}
}
