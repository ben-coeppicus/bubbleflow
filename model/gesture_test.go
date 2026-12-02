package model

import (
	"testing"
)

// gesture_test.go — the connection state.

// TestTheConnectionStateHelpers checks the connection state.
func TestTheConnectionStateHelpers(t *testing.T) {
	if !(ConnectionState{}).Empty() {
		t.Error("an empty connection state is empty")
	}
	if (ConnectionState{InProgress: true}).Empty() {
		t.Error("a connection in progress is not empty")
	}
}
