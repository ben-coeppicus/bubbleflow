package main

import (
	"bytes"
	"testing"
)

// demo_test.go — the demo command.

func TestTheDemoProgramHoldsTheDemoGraph(t *testing.T) {
	m, err := demoProgram()
	if err != nil {
		t.Fatalf("demoProgram: %v", err)
	}

	store := m.Store()
	if len(store.Nodes()) == 0 {
		t.Error("the demo program has no nodes")
	}
	if len(store.Edges()) == 0 {
		t.Error("the demo program has no edges")
	}
}

func TestTheDemoCommandTakesNoArguments(t *testing.T) {
	cmd := demoCommand()
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))

	if err := cmd.Args(cmd, []string{"nope"}); err == nil {
		t.Error("the demo command should reject an argument")
	}
}
