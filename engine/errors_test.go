package engine

import (
	"errors"
	"testing"
	"time"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// errors_test.go — the error channel.

func TestOnErrorFiresForADanglingEdge(t *testing.T) {
	store := eventStore(t)

	var id string
	store.opts.Events.OnError = func(edgeID, message string) {
		id = edgeID
	}

	if err := store.SetEdges([]model.Edge{model.NewEdge("x-y", "x", "y")}); err != nil {
		t.Fatalf("SetEdges: %v", err)
	}

	if id != "x-y" {
		t.Errorf("the error reported %q, want %q", id, "x-y")
	}
}

// TestTheErrorIsReportedOnce checks REQ-EVENT-011.
func TestTheErrorIsReportedOnce(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	reports := 0
	store.OnError(func(id, message string) {
		reports++
	})

	if err := store.AddEdge(model.NewEdge("e", "a", "missing")); err != nil {
		t.Fatal(err)
	}

	if reports != 1 {
		t.Errorf("the dangling edge was reported %d times, want 1", reports)
	}
}

// TestTheErrorListenerCanBeRemoved checks REQ-STORE-004a.
func TestTheErrorListenerCanBeRemoved(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	reports := 0
	unsubscribe := store.OnError(func(id, message string) {
		reports++
	})

	_ = store.AddEdge(model.NewEdge("e", "a", "missing"))
	if reports != 1 {
		t.Errorf("the listener was called %d times, want 1", reports)
	}

	unsubscribe()

	_ = store.AddEdge(model.NewEdge("e2", "a", "missing"))
	if reports != 1 {
		t.Errorf("the listener was called %d times after unsubscribing, want 1", reports)
	}
}

// TestTheErrorListenerCanBeRemovedFromInsideACallback checks
// REQ-STORE-004a: unsubscribing from within the callback must not deadlock.
func TestTheErrorListenerCanBeRemovedFromInsideACallback(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	var unsubscribe func()
	unsubscribe = store.OnError(func(id, message string) {
		// Unsubscribing from inside the callback must not deadlock.
		unsubscribe()
	})

	done := make(chan struct{})
	go func() {
		_ = store.AddEdge(model.NewEdge("e", "a", "missing"))
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("unsubscribing from inside the callback deadlocked")
	}
}

// TestAnErrorHandlerMayCallBackIntoTheStore checks REQ-STORE-004: the error
// channel must not fire under the lock.
func TestAnErrorHandlerMayCallBackIntoTheStore(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	store.OnError(func(id, message string) {
		// Calling back into the store from inside the handler must not
		// deadlock.
		_ = store.Nodes()
		close(done)
	})

	go func() {
		n := model.NewNode("a", model.Point{}, "A")
		n.ParentID = "ghost"
		_ = store.AddNode(n)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the error handler deadlocked when it called back into the store")
	}
}

// TestAPanicInAnErrorHandlerLeavesTheStoreUsable checks REQ-STORE-050.
func TestAPanicInAnErrorHandlerLeavesTheStoreUsable(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}

	store.OnError(func(id, message string) {
		panic("the host's handler panicked")
	})

	func() {
		defer func() {
			_ = recover()
		}()
		n := model.NewNode("a", model.Point{}, "A")
		n.ParentID = "ghost"
		_ = store.AddNode(n)
	}()

	// The store must still work. Reading it would deadlock if the lock had
	// been left held.
	done := make(chan struct{})
	go func() {
		_ = store.Nodes()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the store was left locked after a panic in a handler")
	}
}

// TestTheStoreReportsRealErrors checks REQ-STORE-051.
func TestTheStoreReportsRealErrors(t *testing.T) {
	store, err := NewStore(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.AddNode(model.NewNode("a", model.Point{}, "A")); err != nil {
		t.Fatal(err)
	}

	err = store.AddNode(model.NewNode("a", model.Point{}, "A"))
	if !errors.Is(err, model.ErrDuplicateID) {
		t.Errorf("the error is %v, want ErrDuplicateID", err)
	}
}
