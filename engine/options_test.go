package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// options_test.go — the options, and how they merge with the defaults.

// TestAPartiallySpecifiedOptionsKeepsTheDefaults checks that mentioning one
// option group does not cost you the defaults of the others.
//
// The bug this guards against is silent: a host that set one zoom limit and
// nothing else ended up with dragging, connecting and the mouse all turned
// off, because the options were taken literally (REQ-STORE-001).
func TestAPartiallySpecifiedOptionsKeepsTheDefaults(t *testing.T) {
	store, err := NewStore(Options{Viewport: ViewportOptions{MinZoom: 0.5}})
	if err != nil {
		t.Fatal(err)
	}

	opts := store.Options()

	if opts.Viewport.MinZoom != 0.5 {
		t.Errorf("min zoom = %v, want 0.5", opts.Viewport.MinZoom)
	}

	if !opts.Nodes.Draggable || !opts.Nodes.Connectable || !opts.Nodes.Focusable {
		t.Errorf("the node defaults were lost: %+v", opts.Nodes)
	}

	if !opts.Interaction.EnableMouse || !opts.Interaction.PanOnDrag || !opts.Interaction.ZoomOnScroll {
		t.Errorf("the interaction defaults were lost: %+v", opts.Interaction)
	}

	if !opts.Interaction.ElementsSelectable {
		t.Error("the selection default was lost")
	}

	if opts.Interaction.ConnectionRadius != 1 {
		t.Errorf("connection radius = %v, want 1", opts.Interaction.ConnectionRadius)
	}

	if opts.Interaction.AutoPanMargin != 2 || opts.Interaction.AutoPanSpeed != 20 {
		t.Errorf("auto-pan = %v %v, want 2 20",
			opts.Interaction.AutoPanMargin, opts.Interaction.AutoPanSpeed)
	}

	if !opts.Chrome.Controls.Enabled {
		t.Error("the controls default was lost")
	}
}

// TestTheZeroOptionsAreTheDefaults checks that the zero options still mean
// the defaults (REQ-STORE-001).
func TestTheZeroOptionsAreTheDefaults(t *testing.T) {
	store, err := NewStore(Options{})
	if err != nil {
		t.Fatal(err)
	}

	if got, want := store.Options(), DefaultOptions(); !optionsEqual(got, want) {
		t.Errorf("the zero options are not the defaults:\ngot  %+v\nwant %+v", got, want)
	}
}

// TestADefaultOnBehaviourCanBeTurnedOff checks that the documented way of
// turning a default-on behaviour off works (REQ-STORE-001).
func TestADefaultOnBehaviourCanBeTurnedOff(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.EnableMouse = false

	store, err := NewStore(opts)
	if err != nil {
		t.Fatal(err)
	}

	if store.Options().Interaction.EnableMouse {
		t.Error("the mouse is still on")
	}

	// The rest of the group keeps its defaults.
	if !store.Options().Interaction.PanOnDrag {
		t.Error("the pan default was lost")
	}
}

// optionsEqual reports whether two option sets are the same.
//
// The comparison is by field rather than by ==, because Options holds
// function fields.
func optionsEqual(a, b Options) bool {
	if a.Viewport != b.Viewport {
		return false
	}
	if a.Nodes != b.Nodes {
		return false
	}
	if a.Edges.Default.ID != b.Edges.Default.ID {
		return false
	}
	if a.Edges.InteractionWidth != b.Edges.InteractionWidth {
		return false
	}
	if a.Interaction.ElementsSelectable != b.Interaction.ElementsSelectable ||
		a.Interaction.PanOnDrag != b.Interaction.PanOnDrag ||
		a.Interaction.SelectionOnDrag != b.Interaction.SelectionOnDrag ||
		a.Interaction.SelectionMode != b.Interaction.SelectionMode ||
		a.Interaction.ConnectionMode != b.Interaction.ConnectionMode ||
		a.Interaction.ConnectionRadius != b.Interaction.ConnectionRadius ||
		a.Interaction.AutoPanOnConnect != b.Interaction.AutoPanOnConnect ||
		a.Interaction.AutoPanOnNodeDrag != b.Interaction.AutoPanOnNodeDrag ||
		a.Interaction.AutoPanOnSelection != b.Interaction.AutoPanOnSelection ||
		a.Interaction.AutoPanMargin != b.Interaction.AutoPanMargin ||
		a.Interaction.AutoPanSpeed != b.Interaction.AutoPanSpeed ||
		a.Interaction.ZoomOnScroll != b.Interaction.ZoomOnScroll ||
		a.Interaction.PanOnScroll != b.Interaction.PanOnScroll ||
		a.Interaction.PanOnScrollMode != b.Interaction.PanOnScrollMode ||
		a.Interaction.ZoomOnDoubleClick != b.Interaction.ZoomOnDoubleClick ||
		a.Interaction.NodeDragThreshold != b.Interaction.NodeDragThreshold ||
		a.Interaction.PaneDragThreshold != b.Interaction.PaneDragThreshold ||
		a.Interaction.ClickConnect != b.Interaction.ClickConnect ||
		a.Interaction.EnableMouse != b.Interaction.EnableMouse {
		return false
	}
	if a.Chrome.Controls != b.Chrome.Controls {
		return false
	}
	if a.Chrome.Panels != b.Chrome.Panels {
		return false
	}
	return true
}

// TestTheZeroOptionsMakeAUsableStore checks REQ-STORE-001.
func TestTheZeroOptionsMakeAUsableStore(t *testing.T) {
	store, err := NewStore(Options{})
	if err != nil {
		t.Fatalf("NewStore(Options{}): %v", err)
	}
	if store == nil {
		t.Fatal("the store is nil")
	}

	// The defaults are in place.
	if got := store.Options().Viewport.MinZoom; got != 0.2 {
		t.Errorf("MinZoom = %v, want 0.2", got)
	}
	if got := store.Options().Interaction.NodeDragThreshold; got != 1 {
		t.Errorf("NodeDragThreshold = %v, want 1", got)
	}

	// And the store works.
	n := model.NewNode("a", model.Point{X: 1, Y: 1}, "A")
	if err := store.AddNode(n); err != nil {
		t.Fatalf("AddNode: %v", err)
	}
}

// TestAPartiallySpecifiedOptionsIsAccepted checks that an Options with only
// some fields set is still usable.
func TestAPartiallySpecifiedOptionsIsAccepted(t *testing.T) {
	store, err := NewStore(Options{Viewport: ViewportOptions{MinZoom: 0.5}})
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if got := store.Options().Viewport.ZoomStep; got != 1.2 {
		t.Errorf("ZoomStep = %v, want the default 1.2", got)
	}
	if got := store.Options().Viewport.MaxZoom; got != 5 {
		t.Errorf("MaxZoom = %v, want the default 5", got)
	}
}

func TestDefaultOptions(t *testing.T) {
	o := DefaultOptions()

	if o.Viewport.MinZoom != 0.2 || o.Viewport.MaxZoom != 5 {
		t.Errorf("zoom limits = %v..%v", o.Viewport.MinZoom, o.Viewport.MaxZoom)
	}
	if o.Viewport.ZoomStep != 1.2 || o.Viewport.WheelZoomStep != 1.1 {
		t.Errorf("zoom steps = %v %v", o.Viewport.ZoomStep, o.Viewport.WheelZoomStep)
	}
	if o.Interaction.ConnectionRadius != 1 {
		t.Errorf("connection radius = %v", o.Interaction.ConnectionRadius)
	}
	if o.Interaction.AutoPanMargin != 2 || o.Interaction.AutoPanSpeed != 20 {
		t.Errorf("auto-pan = %v %v", o.Interaction.AutoPanMargin, o.Interaction.AutoPanSpeed)
	}
	if o.Nodes.DefaultWidth != 20 || o.Nodes.DefaultHeight != 3 {
		t.Errorf("default node = %vx%v", o.Nodes.DefaultWidth, o.Nodes.DefaultHeight)
	}
}

func TestNewStoreRejectsBadOptions(t *testing.T) {
	opts := DefaultOptions()
	opts.Viewport.MinZoom = 3
	opts.Viewport.MaxZoom = 1
	if _, err := NewStore(opts); err == nil {
		t.Error("an inverted zoom range should be rejected")
	}

	opts = DefaultOptions()
	opts.Viewport.ZoomStep = 1
	if _, err := NewStore(opts); err == nil {
		t.Error("a zoom step of 1 should be rejected")
	}
}

// TestTheKeyMapHasNoDuplicateBindings checks REQ-KEYS-003: the key map is
// checked when the store is created.
func TestTheKeyMapHasNoDuplicateBindings(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.KeyMap.Delete = []string{"delete", "delete"}

	if _, err := NewStore(opts); err == nil {
		t.Error("a key map with a duplicate binding was accepted")
	}
}

// TestTwoActionsCannotShareAKey checks the key map's consistency.
func TestTwoActionsCannotShareAKey(t *testing.T) {
	opts := DefaultOptions()
	opts.Interaction.KeyMap.Connect = []string{"x"}
	opts.Interaction.KeyMap.Reconnect = []string{"x"}

	if _, err := NewStore(opts); err == nil {
		t.Error("two actions bound to the same key should be rejected")
	}
}

// TestTheDefaultKeyMapHasNoConflicts checks the shipped key map.
func TestTheDefaultKeyMapHasNoConflicts(t *testing.T) {
	if _, err := NewStore(DefaultOptions()); err != nil {
		t.Errorf("the default key map has a conflict: %v", err)
	}
}
