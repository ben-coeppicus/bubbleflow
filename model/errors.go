package model

import "errors"

// The errors the store can return. Use [errors.Is] to test for them.
var (
	// ErrNotFound means the element does not exist.
	ErrNotFound = errors.New("bubbleflow: not found")

	// ErrDuplicateID means an element with that id already exists.
	ErrDuplicateID = errors.New("bubbleflow: duplicate id")

	// ErrInvalid means the mutation would break an invariant.
	ErrInvalid = errors.New("bubbleflow: invalid")
)
