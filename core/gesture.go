package core

// GestureKind is the kind of gesture in progress.
type GestureKind int

// The gesture kinds.
const (
	// GestureNone means no gesture is in progress.
	GestureNone GestureKind = iota
	// GestureDragNodes is dragging one or more nodes.
	GestureDragNodes
	// GesturePan is dragging the viewport.
	GesturePan
	// GestureSelect is drawing a rubber-band selection.
	GestureSelect
	// GestureConnect is dragging a new connection.
	GestureConnect
	// GestureReconnect is dragging an existing edge to a new handle.
	GestureReconnect
	// GestureResize is resizing a node.
	GestureResize
)

// String returns the lower-case name of the gesture.
func (g GestureKind) String() string {
	switch g {
	case GestureDragNodes:
		return "drag-nodes"
	case GesturePan:
		return "pan"
	case GestureSelect:
		return "select"
	case GestureConnect:
		return "connect"
	case GestureReconnect:
		return "reconnect"
	case GestureResize:
		return "resize"
	}
	return "none"
}

// Gesture is the gesture currently in progress.
type Gesture struct {
	// Kind is the kind of gesture.
	Kind GestureKind

	// Nodes are the ids of the nodes a node-drag is moving.
	Nodes []string

	// NodeID is the id of the node being resized or dragged.
	NodeID string

	// EdgeID is the id of the edge being reconnected.
	EdgeID string
}

// Active reports whether a gesture is in progress.
func (g Gesture) Active() bool { return g.Kind != GestureNone }

// ConnectionState describes a connection that is in progress, or the absence
// of one.
type ConnectionState struct {
	// InProgress reports whether a connection is being drawn.
	InProgress bool

	// From is the source handle's position, in flow space.
	From Point

	// FromHandle is the source handle.
	FromHandle Handle

	// FromNode is the node the source handle belongs to.
	FromNode Node

	// FromPos is the side the source handle sits on.
	FromPos Position

	// To is the current pointer position, in flow space.
	To Point

	// ToHandle is the handle the pointer is over, if any.
	ToHandle *Handle

	// ToNode is the node the pointer is over, if any.
	ToNode *Node

	// ToPos is the side the hovered handle sits on, if any.
	ToPos *Position

	// IsValid is whether the hovered target would be accepted. It is nil
	// when the pointer is not over a handle.
	IsValid *bool

	// Pointer is the pointer's position, in screen space.
	Pointer Point
}

// Empty reports whether no connection is in progress.
func (c ConnectionState) Empty() bool { return !c.InProgress }
