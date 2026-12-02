package model

// gesture.go — what the user is doing.
//
// A gesture is the description of a manipulation in progress: a drag, a pan,
// a rubber-band selection, a connection. The engine owns the state; this is
// the vocabulary it uses to talk about it.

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

// ResizeCorner is one of a node's four resize corners.
//
// The signs say which edges the corner moves: -1 for the left or the top, 1
// for the right or the bottom.
type ResizeCorner struct {
	// X is -1 for the left edge, 1 for the right edge.
	X int

	// Y is -1 for the top edge, 1 for the bottom edge.
	Y int
}

// The four resize corners.
var (
	// ResizeTopLeft is the node's top left corner.
	ResizeTopLeft = ResizeCorner{X: -1, Y: -1}
	// ResizeTopRight is the node's top right corner.
	ResizeTopRight = ResizeCorner{X: 1, Y: -1}
	// ResizeBottomLeft is the node's bottom left corner.
	ResizeBottomLeft = ResizeCorner{X: -1, Y: 1}
	// ResizeBottomRight is the node's bottom right corner.
	ResizeBottomRight = ResizeCorner{X: 1, Y: 1}
)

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
//
// The state points at the nodes and handles it involves, so the engine hands
// out copies of it: a copy that shared those pointers would let a change to
// the store change a snapshot that was already taken (REQ-STORE-002,
// REQ-EVENT-002).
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

// Clone returns a connection state that shares nothing with the store.
//
// The copy owns its own nodes and pointers, so that a host cannot reach into
// the store through the value it was given (REQ-STORE-002, REQ-EVENT-002).
func (c ConnectionState) Clone() ConnectionState {
	out := c

	// The source node is a value, but it owns slices and pointers of its
	// own, so it is cloned like any other node.
	out.FromNode = c.FromNode.Clone()

	if c.ToNode != nil {
		node := c.ToNode.Clone()
		out.ToNode = &node
	}

	if c.ToHandle != nil {
		handle := *c.ToHandle
		out.ToHandle = &handle
	}

	if c.ToPos != nil {
		position := *c.ToPos
		out.ToPos = &position
	}

	if c.IsValid != nil {
		valid := *c.IsValid
		out.IsValid = &valid
	}

	return out
}
