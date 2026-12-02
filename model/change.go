package model

// ChangeKind is the kind of a change.
type ChangeKind int

// The kinds of change.
const (
	// ChangeAdd adds an element.
	ChangeAdd ChangeKind = iota
	// ChangeRemove removes an element.
	ChangeRemove
	// ChangePosition moves an element.
	ChangePosition
	// ChangeDimensions resizes an element.
	ChangeDimensions
	// ChangeSelect changes an element's selection state.
	ChangeSelect
	// ChangeReplace replaces an element wholesale.
	ChangeReplace
	// ChangeUpdate changes some of an element's fields.
	ChangeUpdate
	// ChangeData changes an element's payload.
	ChangeData
)

// String returns the lower-case name of the change kind.
func (c ChangeKind) String() string {
	switch c {
	case ChangeAdd:
		return "add"
	case ChangeRemove:
		return "remove"
	case ChangePosition:
		return "position"
	case ChangeDimensions:
		return "dimensions"
	case ChangeSelect:
		return "select"
	case ChangeReplace:
		return "replace"
	case ChangeUpdate:
		return "update"
	case ChangeData:
		return "data"
	}
	return "unknown"
}

// Change describes a single mutation.
//
// A change is a record, not a command: the store has already applied it by the
// time a subscriber sees it.
type Change struct {
	// Kind is the kind of change.
	Kind ChangeKind

	// ID is the id of the element the change applies to.
	ID string

	// Node is set when the change applies to a node.
	Node *Node

	// Edge is set when the change applies to an edge.
	Edge *Edge

	// Position is set by a position change.
	Position *Point

	// Dimensions is set by a dimensions change.
	Dimensions *Dimensions

	// Selected is set by a selection change.
	Selected *bool

	// Data is set by a data change.
	Data any

	// Index is the element's index in its collection, when relevant.
	Index *int
}

// ChangeSet is everything that changed in one batch of mutations.
type ChangeSet struct {
	// NodeChanges are the changes to nodes.
	NodeChanges []Change

	// EdgeChanges are the changes to edges.
	EdgeChanges []Change

	// Selection is the selection after the changes.
	Selection Selection

	// Viewport is the viewport after the changes.
	Viewport Viewport

	// Focus is the focused element's id after the changes.
	Focus string
}

// Empty reports whether the change set contains no changes.
func (c ChangeSet) Empty() bool {
	return len(c.NodeChanges) == 0 && len(c.EdgeChanges) == 0
}
