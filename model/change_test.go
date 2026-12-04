package model

import "testing"

// change_test.go — the change set: the record of what the store did.
//
// The change model is unit-tested here (REQ-QUAL-020).

func TestAChangeSetIsEmptyWhenNothingChanged(t *testing.T) {
	var set ChangeSet
	if !set.Empty() {
		t.Error("a change set with no changes should be empty")
	}

	set.NodeChanges = append(set.NodeChanges, Change{Kind: ChangeAdd, ID: "a"})
	if set.Empty() {
		t.Error("a change set with a node change should not be empty")
	}

	set = ChangeSet{}
	set.EdgeChanges = append(set.EdgeChanges, Change{Kind: ChangeAdd, ID: "e"})
	if set.Empty() {
		t.Error("a change set with an edge change should not be empty")
	}
}

func TestTheChangeKindIsNamed(t *testing.T) {
	cases := map[ChangeKind]string{
		ChangeAdd:        "add",
		ChangeRemove:     "remove",
		ChangePosition:   "position",
		ChangeDimensions: "dimensions",
		ChangeSelect:     "select",
		ChangeReplace:    "replace",
		ChangeUpdate:     "update",
		ChangeData:       "data",
	}

	for kind, want := range cases {
		if got := kind.String(); got != want {
			t.Errorf("the change kind %d = %q, want %q", kind, got, want)
		}
	}
}
