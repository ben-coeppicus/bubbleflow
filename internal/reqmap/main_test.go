package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// main_test.go — the map generator: the citations it reads and the report it
// writes.

// TestTheRequirementsAreFound checks that the ids are read out of a document.
func TestTheRequirementsAreFound(t *testing.T) {
	text := "see REQ-VIEW-001 and REQ-INPUT-066b, but not REQ-NOT-A-REAL-1"

	got := requirementsIn(text)

	want := []string{"REQ-INPUT-066b", "REQ-VIEW-001"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("requirementsIn = %v, want %v", got, want)
	}
}

// TestTheLevelIsFound checks that a requirement's level is read out of the
// document.
func TestTheLevelIsFound(t *testing.T) {
	text := "" +
		"### REQ-VIEW-001 — Project\n" +
		"\n" +
		"| | |\n" +
		"| --- | --- |\n" +
		"| **Level** | Must |\n" +
		"| **Statement** | Something. |\n" +
		"\n" +
		"### REQ-QUAL-033 — No ARIA\n" +
		"\n" +
		"| | |\n" +
		"| --- | --- |\n" +
		"| **Level** | Won't |\n" +
		"| **Statement** | Something. |\n"

	if got := levelOf(text, "REQ-VIEW-001"); got != "Must" {
		t.Errorf("the level of REQ-VIEW-001 = %q, want %q", got, "Must")
	}
	if got := levelOf(text, "REQ-QUAL-033"); got != "Won't" {
		t.Errorf("the level of REQ-QUAL-033 = %q, want %q", got, "Won't")
	}
	if got := levelOf(text, "REQ-MODEL-999"); got != "" {
		t.Errorf("the level of an unknown requirement = %q, want the empty string", got)
	}
}

// TestTheNonGoalsAreRecognised checks that a requirement the library shall
// *not* implement is never reported as uncited.
func TestTheNonGoalsAreRecognised(t *testing.T) {
	cases := []struct {
		id    string
		level string
		want  bool
	}{
		{"REQ-OUT-002", "Won't", true},
		{"REQ-QUAL-033", "Won't", true},
		{"REQ-VIEW-001", "Must", false},
		{"REQ-QUAL-025", "Should", false},
	}

	for _, c := range cases {
		if got := nonGoal(c.id, c.level); got != c.want {
			t.Errorf("nonGoal(%q, %q) = %v, want %v", c.id, c.level, got, c.want)
		}
	}
}

// TestEveryRequirementIsCited checks that every requirement of the library is
// cited by the code that implements it.
//
// This is the map's own promise: a requirement with no citation is a
// requirement that is not implemented, or one that is implemented without
// saying so.
func TestEveryRequirementIsCited(t *testing.T) {
	root := filepath.Join("..", "..")

	text, err := build(root)
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	const section = "## Requirements with no citation"
	start := strings.Index(text, section)
	if start < 0 {
		t.Fatalf("the map has no %q section", section)
	}

	rest := text[start:]
	if end := strings.Index(rest, "\n## "); end >= 0 {
		rest = rest[:end]
	}

	if !strings.Contains(rest, "None: every requirement is cited.") {
		t.Errorf("some requirements have no citation:\n%s", rest)
	}
}
