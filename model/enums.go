package model

// Position is the side of a node on which a handle sits. It determines the
// direction an edge leaves from.
type Position int

// The four sides of a node.
const (
	PositionTop Position = iota
	PositionRight
	PositionBottom
	PositionLeft
)

// String returns the lower-case name of the side.
func (p Position) String() string {
	switch p {
	case PositionTop:
		return "top"
	case PositionRight:
		return "right"
	case PositionBottom:
		return "bottom"
	case PositionLeft:
		return "left"
	}
	return "unknown"
}

// Valid reports whether the position is one of the four sides.
//
// A position outside them is invalid, and is rejected at construction time
// rather than defaulted silently (REQ-MODEL-003).
func (p Position) Valid() bool {
	switch p {
	case PositionTop, PositionRight, PositionBottom, PositionLeft:
		return true
	}
	return false
}

// Opposite returns the side across the node.
func (p Position) Opposite() Position {
	switch p {
	case PositionTop:
		return PositionBottom
	case PositionBottom:
		return PositionTop
	case PositionLeft:
		return PositionRight
	case PositionRight:
		return PositionLeft
	}
	return p
}

// IsHorizontal reports whether the side faces left or right.
func (p Position) IsHorizontal() bool {
	return p == PositionLeft || p == PositionRight
}

// HandleType distinguishes the two kinds of handle.
type HandleType int

// The two kinds of handle.
const (
	HandleSource HandleType = iota
	HandleTarget
)

// String returns the lower-case name of the handle type.
func (h HandleType) String() string {
	if h == HandleSource {
		return "source"
	}
	return "target"
}

// HandleMode says which handles a node has when it does not declare them
// explicitly.
//
// The mode is the node's derived handle set (REQ-MODEL-019).
type HandleMode int

// The handle modes.
const (
	// HandleModeAuto derives a source handle at SourcePosition and a target
	// handle at TargetPosition.
	HandleModeAuto HandleMode = iota
	// HandleModeSource derives only a source handle.
	HandleModeSource
	// HandleModeTarget derives only a target handle.
	HandleModeTarget
	// HandleModeNone derives no handles at all.
	HandleModeNone
)

// String returns the lower-case name of the handle mode.
func (h HandleMode) String() string {
	switch h {
	case HandleModeAuto:
		return "auto"
	case HandleModeSource:
		return "source"
	case HandleModeTarget:
		return "target"
	case HandleModeNone:
		return "none"
	}
	return "unknown"
}

// MarkerType is the shape drawn at the end of an edge.
//
// The marker types are the shapes an edge's markers may take
// (REQ-MODEL-034).
type MarkerType int

// The marker shapes.
const (
	MarkerNone MarkerType = iota
	MarkerArrow
	MarkerArrowClosed
	MarkerCircle
	MarkerSquare
	MarkerDiamond
)

// String returns the lower-case name of the marker.
func (m MarkerType) String() string {
	switch m {
	case MarkerNone:
		return "none"
	case MarkerArrow:
		return "arrow"
	case MarkerArrowClosed:
		return "arrowclosed"
	case MarkerCircle:
		return "circle"
	case MarkerSquare:
		return "square"
	case MarkerDiamond:
		return "diamond"
	}
	return "unknown"
}

// SelectionMode says how much of a node must be inside a rubber-band
// selection for the node to be selected.
//
// The mode decides whether the node's whole box or any part of it has to be
// inside the rectangle (REQ-INPUT-044).
type SelectionMode int

// The selection modes.
const (
	// SelectionFull selects a node only when its whole box is inside the
	// selection rectangle.
	SelectionFull SelectionMode = iota
	// SelectionPartial selects a node when any part of it is inside the
	// selection rectangle.
	SelectionPartial
)

// String returns the lower-case name of the selection mode.
func (s SelectionMode) String() string {
	if s == SelectionPartial {
		return "partial"
	}
	return "full"
}

// ConnectionMode says which handles may be connected to which.
//
// The mode decides whether a source handle may only connect to a target
// handle, or to any handle at all (REQ-INPUT-062).
type ConnectionMode int

// The connection modes.
const (
	// ConnectionStrict connects source handles only to target handles.
	ConnectionStrict ConnectionMode = iota
	// ConnectionLoose connects any handle to any handle.
	ConnectionLoose
)

// String returns the lower-case name of the connection mode.
func (c ConnectionMode) String() string {
	if c == ConnectionLoose {
		return "loose"
	}
	return "strict"
}

// PanScrollMode restricts the direction in which the wheel pans.
type PanScrollMode int

// The pan-on-scroll modes.
const (
	// PanScrollFree pans in any direction.
	PanScrollFree PanScrollMode = iota
	// PanScrollVertical pans only vertically.
	PanScrollVertical
	// PanScrollHorizontal pans only horizontally.
	PanScrollHorizontal
)

// String returns the lower-case name of the pan mode.
func (p PanScrollMode) String() string {
	switch p {
	case PanScrollVertical:
		return "vertical"
	case PanScrollHorizontal:
		return "horizontal"
	}
	return "free"
}

// PanelPosition is where a panel or the controls sit on the canvas.
//
// The nine positions are the corners, the edges and the centre of the canvas
// (REQ-CHROME-020).
type PanelPosition int

// The nine panel positions.
const (
	PanelTopLeft PanelPosition = iota
	PanelTopCenter
	PanelTopRight
	PanelBottomLeft
	PanelBottomCenter
	PanelBottomRight
	PanelCenterLeft
	PanelCenter
	PanelCenterRight
)

// String returns the lower-case name of the position.
func (p PanelPosition) String() string {
	switch p {
	case PanelTopLeft:
		return "top-left"
	case PanelTopCenter:
		return "top-center"
	case PanelTopRight:
		return "top-right"
	case PanelBottomLeft:
		return "bottom-left"
	case PanelBottomCenter:
		return "bottom-center"
	case PanelBottomRight:
		return "bottom-right"
	case PanelCenterLeft:
		return "center-left"
	case PanelCenter:
		return "center"
	case PanelCenterRight:
		return "center-right"
	}

	return "unknown"
}
