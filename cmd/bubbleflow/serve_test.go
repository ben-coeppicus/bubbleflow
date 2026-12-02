package main

import (
	"testing"

	flowtea "github.com/ben-coeppicus/bubbleflow/tea"
)

// serve_test.go — the SSH server.

func TestTheFlowModelHoldsItsGraph(t *testing.T) {
	m, _, err := newFlowModel()
	if err != nil {
		t.Fatalf("newFlowModel: %v", err)
	}

	flow, ok := m.(*flowtea.Model)
	if !ok {
		t.Fatalf("the model is a %T, want a *flowtea.Model", m)
	}

	store := flow.Store()
	if len(store.Nodes()) == 0 {
		t.Error("the flow has no nodes")
	}
	if len(store.Edges()) == 0 {
		t.Error("the flow has no edges")
	}
}
