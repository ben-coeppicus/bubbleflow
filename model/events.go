package model

// EventHandlers holds the host's callbacks.
//
// Each field is optional; a nil handler means "not handled". Handlers receive
// immutable snapshots of the element they describe, never a pointer into the
// store.
type EventHandlers struct {
	// OnInit fires once, after the first render.
	OnInit func()

	// OnError receives engine errors that cannot be returned to a caller.
	OnError func(id, message string)

	// OnNodeClick fires when a node is clicked.
	OnNodeClick func(node Node, ev PointerEvent)

	// OnNodeDoubleClick fires on a double click on a node.
	OnNodeDoubleClick func(node Node, ev PointerEvent)

	// OnNodeDragStart fires at the beginning of a node drag.
	OnNodeDragStart func(node Node, ev PointerEvent)

	// OnNodeDrag fires during a node drag.
	OnNodeDrag func(node Node, ev PointerEvent)

	// OnNodeDragStop fires at the end of a node drag.
	OnNodeDragStop func(node Node, ev PointerEvent)

	// OnNodePointerEnter fires when the hovered node changes.
	OnNodePointerEnter func(node Node, ev PointerEvent)

	// OnNodePointerLeave fires when the hovered node changes.
	OnNodePointerLeave func(node Node, ev PointerEvent)

	// OnEdgeClick fires when an edge is clicked.
	OnEdgeClick func(edge Edge, ev PointerEvent)

	// OnEdgePointerEnter fires when the hovered edge changes.
	OnEdgePointerEnter func(edge Edge, ev PointerEvent)

	// OnEdgePointerLeave fires when the hovered edge changes.
	OnEdgePointerLeave func(edge Edge, ev PointerEvent)

	// OnConnectStart fires when a connection gesture starts.
	OnConnectStart func(node Node, handle Handle, ev PointerEvent)

	// OnBeforeConnect fires before a connection creates an edge. It may
	// modify the connection, or return false to veto it.
	OnBeforeConnect func(conn Connection) (Connection, bool)

	// OnConnect fires after a connection has created an edge.
	OnConnect func(conn Connection)

	// OnConnectEnd fires when a connection gesture ends, whether it
	// succeeded or not.
	OnConnectEnd func(state ConnectionState)

	// OnReconnectStart fires when a reconnect gesture starts.
	OnReconnectStart func(edge Edge, ev PointerEvent)

	// OnBeforeReconnect fires before a reconnect is applied. It may modify
	// the connection, or return false to veto it.
	OnBeforeReconnect func(edge Edge, conn Connection) (Connection, bool)

	// OnReconnect fires after a reconnect has been applied.
	OnReconnect func(edge Edge, conn Connection)

	// OnReconnectEnd fires when a reconnect gesture ends.
	OnReconnectEnd func(edge Edge, ev PointerEvent)

	// OnSelectionChange fires whenever the selection changes.
	OnSelectionChange func(nodes []Node, edges []Edge)

	// OnSelectionDragStart fires at the beginning of a rubber-band
	// selection.
	OnSelectionDragStart func(ev PointerEvent)

	// OnSelectionDrag fires during a rubber-band selection.
	OnSelectionDrag func(ev PointerEvent)

	// OnSelectionDragStop fires at the end of a rubber-band selection.
	OnSelectionDragStop func(ev PointerEvent)

	// OnPaneClick fires when empty canvas is clicked.
	OnPaneClick func(ev PointerEvent)

	// OnSecondaryClick fires on a secondary (right) click.
	OnSecondaryClick func(target SecondaryTarget, ev PointerEvent)

	// OnMoveStart fires when the viewport begins to move.
	OnMoveStart func(v Viewport)

	// OnMove fires when the viewport moves.
	OnMove func(v Viewport)

	// OnMoveEnd fires when the viewport stops moving.
	OnMoveEnd func(v Viewport)

	// OnBeforeDelete fires before a deletion. It may veto the deletion
	// entirely by returning false, or return a filtered subset of the nodes
	// and edges to delete instead.
	OnBeforeDelete func(nodes []Node, edges []Edge) (bool, []Node, []Edge)

	// OnDelete fires after elements have been deleted.
	OnDelete func(nodes []Node, edges []Edge)

	// IsValidConnection decides whether a connection may be made. A nil
	// validator accepts everything the connection mode permits.
	IsValidConnection func(conn Connection) bool
}

// Connection describes the endpoints of a connection between two handles.
type Connection struct {
	// Source is the id of the source node.
	Source string

	// Target is the id of the target node.
	Target string

	// SourceHandleID and TargetHandleID name the handles within those
	// nodes. Nil addresses the node's default handle of the matching type.
	SourceHandleID *string
	TargetHandleID *string
}

// SecondaryTargetKind is the kind of thing a secondary click landed on.
type SecondaryTargetKind int

// The secondary target kinds.
const (
	// SecondaryTargetPane is the empty canvas.
	SecondaryTargetPane SecondaryTargetKind = iota
	// SecondaryTargetNode is a node.
	SecondaryTargetNode
	// SecondaryTargetEdge is an edge.
	SecondaryTargetEdge
)

// SecondaryTarget describes what a secondary click landed on.
type SecondaryTarget struct {
	// Kind is the kind of target.
	Kind SecondaryTargetKind

	// Node is set when the kind is [SecondaryTargetNode].
	Node Node

	// Edge is set when the kind is [SecondaryTargetEdge].
	Edge Edge
}
