package model

import "testing"

// events_test.go — the event payloads the host's handlers receive.

func TestTheSecondaryTargetNamesItsKind(t *testing.T) {
	// The pane is the empty canvas; the node and the edge are the
	// elements a secondary click can land on.
	if SecondaryTargetPane != 0 {
		t.Error("the pane should be the first kind")
	}
}

func TestTheZeroEventHandlersAreUsable(t *testing.T) {
	// A host that registers no handlers must not crash the engine: the
	// store checks each one before it calls it.
	var handlers EventHandlers

	if handlers.OnNodeClick != nil {
		t.Error("the zero handlers should have no callbacks")
	}
}
