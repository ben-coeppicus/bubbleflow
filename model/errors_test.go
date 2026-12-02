package model

import (
	"errors"
	"testing"
)

// errors_test.go — the error sentinels.

func TestErrorSentinels(t *testing.T) {
	if !errors.Is(ErrNotFound, ErrNotFound) {
		t.Error("sentinels should match themselves")
	}
	if errors.Is(ErrNotFound, ErrDuplicateID) {
		t.Error("different sentinels should not match")
	}
}
