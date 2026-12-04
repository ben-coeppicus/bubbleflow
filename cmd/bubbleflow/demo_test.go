package main

import (
	"bytes"
	"testing"

	tea "charm.land/bubbletea/v2"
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

// TestTheDemoQuitsOnTheQuitKeys checks that the demo model ends the program
// when a quit key is pressed.
//
// The keys are the ones a terminal reports: "q" is a printable character,
// and "ctrl+c" is the control code with the control modifier.
func TestTheDemoQuitsOnTheQuitKeys(t *testing.T) {
	m, err := demoProgram()
	if err != nil {
		t.Fatalf("demoProgram: %v", err)
	}

	keys := []tea.KeyPressMsg{
		{Code: 'q', Text: "q"},
		{Code: 'c', Mod: tea.ModCtrl},
	}

	for _, key := range keys {
		model := &demoModel{Model: m}

		_, cmd := model.Update(key)
		if cmd == nil {
			t.Errorf("the demo does not quit on %q", key.String())
		}
	}
}

// TestTheDemoPassesTheOtherKeysOn checks that a key that is not a quit key
// reaches the flow: the tab key moves the focus.
func TestTheDemoPassesTheOtherKeysOn(t *testing.T) {
	m, err := demoProgram()
	if err != nil {
		t.Fatalf("demoProgram: %v", err)
	}

	model := &demoModel{Model: m}

	before := m.Store().FocusedID()
	model.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	after := m.Store().FocusedID()

	if before == after {
		t.Error("the tab key did not reach the flow")
	}
}
