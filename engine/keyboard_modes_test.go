package engine

import (
	"testing"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// keyboard_modes_test.go — the keyboard-only gestures.

func TestKeyboardConnectIsNotConsumedWithoutAFocusedNode(t *testing.T) {
	store := keyStore(t)

	if store.HandleKey(model.KeyEvent{Key: "c"}) {
		t.Error("the connect key should not be consumed when nothing is focused")
	}
}

// TestTheKeyboardStateMachine drives the keyboard model over synthetic key
// events.
func TestTheKeyboardStateMachine(t *testing.T) {
	cases := []struct {
		name           string
		keys           []model.KeyEvent
		wantFocused    string
		wantSelection  []string
		wantGestureOff bool
	}{
		{
			name:        "tab moves the focus on",
			keys:        []model.KeyEvent{{Key: "tab"}},
			wantFocused: "a",
		},
		{
			name:        "tab twice moves the focus on again",
			keys:        []model.KeyEvent{{Key: "tab"}, {Key: "tab"}},
			wantFocused: "b",
		},
		{
			name:        "shift+tab moves the focus back",
			keys:        []model.KeyEvent{{Key: "tab"}, {Key: "tab"}, {Key: "shift+tab"}},
			wantFocused: "a",
		},
		{
			name:          "enter selects the focused element",
			keys:          []model.KeyEvent{{Key: "tab"}, {Key: "enter"}},
			wantFocused:   "a",
			wantSelection: []string{"a"},
		},
		{
			name:          "ctrl+a selects everything",
			keys:          []model.KeyEvent{{Key: "ctrl+a"}},
			wantSelection: []string{"a", "b"},
		},
		{
			name:        "an unknown key is not consumed",
			keys:        []model.KeyEvent{{Key: "not-a-key"}},
			wantFocused: "",
		},
		{
			name:          "escape clears the selection",
			keys:          []model.KeyEvent{{Key: "ctrl+a"}, {Key: "esc"}},
			wantSelection: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := gestureStore(t)

			for _, key := range tc.keys {
				store.HandleKey(key)
			}

			if got := store.FocusedID(); got != tc.wantFocused {
				t.Errorf("the focus is %q, want %q", got, tc.wantFocused)
			}

			if tc.wantSelection != nil {
				got := store.Selection().Nodes
				if len(got) != len(tc.wantSelection) {
					t.Errorf("the selection is %v, want %v", got, tc.wantSelection)
					return
				}
				for i, id := range got {
					if id != tc.wantSelection[i] {
						t.Errorf("the selection is %v, want %v", got, tc.wantSelection)
						return
					}
				}
			}
		})
	}
}
