package model

import (
	"image/color"
	"reflect"

	"charm.land/lipgloss/v2"
)

// Node is an element in the graph.
//
// A node's size is *declared*, not measured: a terminal cannot measure its own
// content, so the size is either given explicitly or derived from the node's
// content and type.
type Node struct {
	// ID uniquely identifies the node within its store.
	//
	// The id is the node's identity: it is unique within its store, and it
	// selects the renderer through Type (REQ-MODEL-010).
	ID string

	// Type selects the renderer used to draw the node. The empty string and
	// "default" both mean the built-in default renderer.
	//
	// The type is part of the node's identity as well: it names the
	// registered renderer that draws it (REQ-MODEL-010).
	Type string

	// Position is the node's anchor point, in flow space. Its meaning
	// relative to the node's box is given by Origin.
	Position Point

	// Data is an arbitrary payload. The library never inspects it.
	Data any

	// Width and Height are the node's declared size, in cells. A zero value
	// means "derive it" — see [NodeOptions.DefaultWidth] and the default size
	// derivation.
	Width, Height float64

	// InitialWidth and InitialHeight are the size a node had before it was
	// measured. Layout algorithms use them to size nodes that have not been
	// rendered yet.
	InitialWidth, InitialHeight float64

	// MinWidth and MinHeight are the smallest sizes a resize may leave the
	// node at, in cells. Zero means the default of two cells, which is the
	// smallest a bordered box can be.
	MinWidth, MinHeight float64

	// Measured is the size the library resolved for the node. It is set by
	// the store and is read-only to hosts.
	Measured *Dimensions

	// SourcePosition and TargetPosition are the sides on which the derived
	// handles sit.
	SourcePosition Position
	TargetPosition Position

	// HandleMode says which handles the node has when it declares none.
	//
	// The mode is the node's *derived* handle set: a node that declares no
	// handles gets the ones its mode asks for (REQ-MODEL-019).
	HandleMode HandleMode

	// Handles are the node's explicitly declared handles.
	Handles []Handle

	// ParentID names the node this node is contained in. Empty for a root
	// node.
	ParentID string

	// ExpandParent grows the parent when this node is dragged beyond its
	// bounds.
	ExpandParent bool

	// Extent constrains where this node may be moved. Nil means unbounded.
	Extent *Extent

	// Hidden removes the node from rendering without removing it from the
	// graph.
	Hidden bool

	// Selected reports whether the node is part of the current selection.
	// The store is the source of truth; this field mirrors it.
	Selected bool

	// Dragging reports whether the node is being dragged right now.
	Dragging bool

	// ZIndex orders the node against its peers. Higher is nearer the front.
	ZIndex int

	// Draggable, Selectable, Connectable, Deletable and Focusable are
	// tri-state: nil inherits the flow-level default.
	Draggable, Selectable, Connectable, Deletable, Focusable *bool

	// DragHandle names a content token that starts a drag. When empty, the
	// whole node is draggable.
	DragHandle string

	// Origin is the anchor point of the node within its box.
	Origin Origin

	// Resizing reports whether the node is being resized right now.
	Resizing bool

	// Style is applied to the node's rendered content.
	Style lipgloss.Style

	// Label is the node's title line.
	Label string

	// Lines are the node's body lines, below the title.
	Lines []string

	// absolute is the node's position in flow space, composed through its
	// ancestor chain. The store resolves it; a node that has not been
	// resolved is its own root.
	absolute Point

	// absoluteSet says whether absolute has been resolved. It is false for a
	// node built by hand and true for one the store has seen.
	absoluteSet bool
}

// The built-in node types.
//
// A node type outside this set needs a registered renderer; one inside it is
// drawn by the engine.
const (
	// NodeTypeDefault is the built-in default renderer.
	NodeTypeDefault = "default"

	// NodeTypeInput is a node with a target handle on its left.
	NodeTypeInput = "input"

	// NodeTypeOutput is a node with a source handle on its right.
	NodeTypeOutput = "output"
)

// Clone returns a deep copy of the node.
//
// The copy owns its own slices and pointers, so that a host cannot reach
// into the store through the value it was given (REQ-EVENT-002,
// REQ-STORE-002).
//
// The `Data` payload is not copied: it is opaque to the library, and the
// library never inspects it (REQ-MODEL-014).
func (n Node) Clone() Node {
	out := n

	if n.Lines != nil {
		out.Lines = append([]string(nil), n.Lines...)
	}
	if n.Handles != nil {
		out.Handles = append([]Handle(nil), n.Handles...)
	}
	if n.Measured != nil {
		measured := *n.Measured
		out.Measured = &measured
	}
	if n.Extent != nil {
		extent := *n.Extent
		out.Extent = &extent
	}
	if n.Draggable != nil {
		out.Draggable = Bool(*n.Draggable)
	}
	if n.Selectable != nil {
		out.Selectable = Bool(*n.Selectable)
	}
	if n.Connectable != nil {
		out.Connectable = Bool(*n.Connectable)
	}
	if n.Deletable != nil {
		out.Deletable = Bool(*n.Deletable)
	}
	if n.Focusable != nil {
		out.Focusable = Bool(*n.Focusable)
	}

	return out
}

// Clone returns a deep copy of the edge.
//
// The copy owns its own pointers, so that a host cannot reach into the store
// through the value it was given (REQ-EVENT-002, REQ-STORE-002).
func (e Edge) Clone() Edge {
	out := e

	if e.SourceHandleID != nil {
		id := *e.SourceHandleID
		out.SourceHandleID = &id
	}
	if e.TargetHandleID != nil {
		id := *e.TargetHandleID
		out.TargetHandleID = &id
	}
	if e.Deletable != nil {
		out.Deletable = Bool(*e.Deletable)
	}
	if e.Selectable != nil {
		out.Selectable = Bool(*e.Selectable)
	}
	if e.MarkerStart != nil {
		marker := *e.MarkerStart
		out.MarkerStart = &marker
	}
	if e.MarkerEnd != nil {
		marker := *e.MarkerEnd
		out.MarkerEnd = &marker
	}

	return out
}

// IsBuiltInNodeType reports whether a node type is one of the built-in ones.
//
// The built-in types are drawn by the engine itself; only a type outside this
// set needs a registered renderer.
func IsBuiltInNodeType(nodeType string) bool {
	switch nodeType {
	case "", NodeTypeDefault, NodeTypeInput, NodeTypeOutput, GroupType:
		return true
	}
	return false
}

// Handle is a connection point on a node's border.
type Handle struct {
	// ID identifies the handle within its node. The empty string addresses
	// the node's default handle of the given type.
	ID string

	// Type is the kind of handle.
	Type HandleType

	// Side is the side of the node the handle sits on.
	Side Position

	// Offset places the handle along its side, from 0 (the start of the side)
	// to 1 (the end).
	Offset float64

	// Width and Height are the handle's size, in cells.
	Width, Height float64

	// Connectable is tri-state: nil inherits the node's Connectable flag.
	Connectable *bool
}

// Marker is the shape drawn at the end of an edge.
type Marker struct {
	// Type is the shape.
	Type MarkerType

	// Color is the marker's colour. Nil uses the theme's edge colour.
	Color color.Color

	// Width and Height are the marker's size, in cells.
	Width, Height float64
}

// Edge connects two handles.
type Edge struct {
	// ID uniquely identifies the edge within its store.
	ID string

	// Type selects the renderer used to draw the edge. The empty string and
	// "default" both mean the built-in default renderer, which draws an
	// orthogonal edge with sharp ninety-degree corners. The other built-in
	// types are named by the [EdgeType…] constants.
	Type string

	// Source and Target name the nodes the edge connects.
	Source string
	Target string

	// SourceHandleID and TargetHandleID name the handles within those
	// nodes. Nil addresses the node's default handle of the matching type.
	SourceHandleID *string
	TargetHandleID *string

	// Label is the edge's text label.
	Label string

	// LabelStyle is applied to the label.
	LabelStyle lipgloss.Style

	// Style is applied to the edge's stroke.
	Style lipgloss.Style

	// Animated draws the edge with a dashed pattern.
	Animated bool

	// Hidden removes the edge from rendering without removing it from the
	// graph.
	Hidden bool

	// Selected reports whether the edge is part of the current selection.
	// The store is the source of truth; this field mirrors it.
	Selected bool

	// ZIndex orders the edge against its peers. Higher is nearer the front.
	ZIndex int

	// Deletable and Selectable are tri-state: nil inherits the flow-level
	// default.
	Deletable, Selectable *bool

	// MarkerStart and MarkerEnd are the shapes drawn at the ends.
	//
	// A marker names its shape, its colour and its size; nil means the
	// edge has no marker at that end (REQ-MODEL-034).
	MarkerStart, MarkerEnd *Marker

	// InteractionWidth is the hit radius around the edge's path, in cells.
	// Zero means the default.
	//
	// The radius is what makes a thin edge clickable: an edge is hit when
	// the pointer is within this many cells of its path (REQ-MODEL-035,
	// REQ-INPUT-013).
	InteractionWidth float64

	// Data is an arbitrary payload. The library never inspects it.
	Data any
}

// NewNode returns a node with the given id, position and label.
func NewNode(id string, pos Point, label string) Node {
	return Node{
		ID:             id,
		Position:       pos,
		Label:          label,
		SourcePosition: PositionRight,
		TargetPosition: PositionLeft,
		HandleMode:     HandleModeAuto,
	}
}

// NewEdge returns an edge between two nodes.
func NewEdge(id, source, target string) Edge {
	return Edge{ID: id, Source: source, Target: target}
}

// NewHandle returns a handle on the given side of a node.
func NewHandle(id string, t HandleType, side Position) Handle {
	return Handle{ID: id, Type: t, Side: side, Offset: 0.5, Width: 1, Height: 1}
}

// WithType sets the node's renderer key.
func (n *Node) WithType(t string) *Node {
	n.Type = t
	return n
}

// WithSize sets the node's declared size.
func (n *Node) WithSize(w, h float64) *Node {
	n.Width, n.Height = w, h
	return n
}

// WithData sets the node's payload.
func (n *Node) WithData(d any) *Node {
	n.Data = d
	return n
}

// WithLabel sets the node's title.
func (n *Node) WithLabel(label string) *Node {
	n.Label = label
	return n
}

// WithLines sets the node's body lines.
func (n *Node) WithLines(lines ...string) *Node {
	n.Lines = lines
	return n
}

// WithHandle appends an explicit handle.
func (n *Node) WithHandle(h Handle) *Node {
	n.Handles = append(n.Handles, h)
	return n
}

// WithParent puts the node inside the given group.
func (n *Node) WithParent(id string) *Node {
	n.ParentID = id
	return n
}

// WithExtent constrains where the node may be moved.
func (n *Node) WithExtent(e Extent) *Node {
	n.Extent = &e
	return n
}

// WithType sets the edge's renderer key.
func (e *Edge) WithType(t string) *Edge {
	e.Type = t
	return e
}

// WithLabel sets the edge's label.
func (e *Edge) WithLabel(label string) *Edge {
	e.Label = label
	return e
}

// WithHandles names the handles the edge attaches to.
func (e *Edge) WithHandles(source, target string) *Edge {
	e.SourceHandleID, e.TargetHandleID = &source, &target
	return e
}

// WithMarkerEnd sets the marker drawn at the edge's target end.
func (e *Edge) WithMarkerEnd(m Marker) *Edge {
	e.MarkerEnd = &m
	return e
}

// WithMarkerStart sets the marker drawn at the edge's source end.
func (e *Edge) WithMarkerStart(m Marker) *Edge {
	e.MarkerStart = &m
	return e
}

// WithAnimated sets whether the edge is drawn with a dash pattern.
func (e *Edge) WithAnimated(animated bool) *Edge {
	e.Animated = animated
	return e
}

// Bool returns a pointer to b. It is a convenience for the tri-state
// capability flags on [Node] and [Edge].
func Bool(b bool) *bool { return &b }

// Deref returns the value of b, or def if b is nil.
func Deref(b *bool, def bool) bool {
	if b == nil {
		return def
	}
	return *b
}

// IsDraggable reports whether the node may be dragged, given the flow default.
func (n Node) IsDraggable(def bool) bool { return Deref(n.Draggable, def) }

// IsSelectable reports whether the node may be selected, given the flow default.
func (n Node) IsSelectable(def bool) bool { return Deref(n.Selectable, def) }

// IsConnectable reports whether the node's handles may be connected, given the
// flow default.
func (n Node) IsConnectable(def bool) bool { return Deref(n.Connectable, def) }

// IsDeletable reports whether the node may be deleted, given the flow default.
func (n Node) IsDeletable(def bool) bool { return Deref(n.Deletable, def) }

// IsFocusable reports whether the node may take keyboard focus, given the flow
// default.
func (n Node) IsFocusable(def bool) bool { return Deref(n.Focusable, def) }

// IsEdgeDeletable reports whether the edge may be deleted, given the flow
// default.
func (e Edge) IsEdgeDeletable(def bool) bool { return Deref(e.Deletable, def) }

// IsEdgeSelectable reports whether the edge may be selected, given the flow
// default.
func (e Edge) IsEdgeSelectable(def bool) bool { return Deref(e.Selectable, def) }

// Bounds returns the node's box in flow space, honouring its origin.
//
// For a child node the box is measured from the node's absolute position,
// which the store has composed through the parent chain (REQ-SUB-002).
func (n Node) Bounds() Rect {
	size := n.EffectiveSize()
	ox := Clamp(n.Origin.X, 0, 1)
	oy := Clamp(n.Origin.Y, 0, 1)
	anchor := n.absolutePosition()
	return Rect{
		X:      anchor.X - ox*size.Width,
		Y:      anchor.Y - oy*size.Height,
		Width:  size.Width,
		Height: size.Height,
	}
}

// Anchor returns the node's anchor point in flow space.
//
// The anchor is the node's `Position`, composed through its parent chain. It
// is the point the node's `Origin` refers to.
func (n Node) Anchor() Point {
	return n.absolutePosition()
}

// EffectiveSize returns the node's resolved size: the declared size if it has
// one, then the measured size, then the size derived from its content.
//
// A size smaller than two cells is clamped to two: a box that narrow cannot
// show a border (REQ-MODEL-012).
func (n Node) EffectiveSize() Dimensions {
	w, h := n.Width, n.Height
	if w <= 0 && n.Measured != nil {
		w = n.Measured.Width
	}
	if h <= 0 && n.Measured != nil {
		h = n.Measured.Height
	}
	if w <= 0 || h <= 0 {
		dw, dh := DefaultNodeSize(n)
		if w <= 0 {
			w = dw
		}
		if h <= 0 {
			h = dh
		}
	}
	if w < 2 {
		w = 2
	}
	if h < 2 {
		h = 2
	}
	return Dimensions{Width: w, Height: h}
}

// EffectiveHandles returns the node's handles: its explicit ones if it has
// any, otherwise the ones derived from its handle mode.
func (n Node) EffectiveHandles() []Handle {
	if len(n.Handles) > 0 {
		return n.Handles
	}
	return n.derivedHandles()
}

func (n Node) derivedHandles() []Handle {
	var handles []Handle
	if n.HandleMode == HandleModeAuto || n.HandleMode == HandleModeSource {
		handles = append(handles, Handle{
			ID:     "",
			Type:   HandleSource,
			Side:   n.SourcePosition,
			Offset: 0.5,
			Width:  1,
			Height: 1,
		})
	}
	if n.HandleMode == HandleModeAuto || n.HandleMode == HandleModeTarget {
		handles = append(handles, Handle{
			ID:     "",
			Type:   HandleTarget,
			Side:   n.TargetPosition,
			Offset: 0.5,
			Width:  1,
			Height: 1,
		})
	}
	return handles
}

// HandlePosition returns the position of the node's handle in flow space.
//
// The offset is measured across the *rows* of the side, so a handle at the
// centre of a three-row node lands on the middle row rather than on the
// boundary between two rows.
func (n Node) HandlePosition(h Handle) Point {
	size := n.EffectiveSize()
	bounds := n.Bounds()
	offset := Clamp(h.Offset, 0, 1)

	switch h.Side {
	case PositionTop:
		return Point{X: bounds.X + (size.Width-1)*offset, Y: bounds.Y}
	case PositionBottom:
		return Point{X: bounds.X + (size.Width-1)*offset, Y: bounds.Y + size.Height - 1}
	case PositionLeft:
		return Point{X: bounds.X, Y: bounds.Y + (size.Height-1)*offset}
	case PositionRight:
		return Point{X: bounds.X + size.Width - 1, Y: bounds.Y + (size.Height-1)*offset}
	}
	return bounds.Center()
}

// FindHandle returns the node's handle with the given id and type. An empty id
// matches the default handle of that type.
func (n Node) FindHandle(id string, t HandleType) (Handle, bool) {
	for _, h := range n.EffectiveHandles() {
		if h.Type != t {
			continue
		}
		if id == "" || h.ID == id {
			return h, true
		}
	}
	return Handle{}, false
}

// DefaultNodeSize derives a node's size from its content: the longest content
// line plus two borders and two cells of padding, and the number of content
// lines plus two borders, with a floor of 20 by 3.
func DefaultNodeSize(n Node) (width, height float64) {
	lines := n.contentLines()
	longest := 0
	for _, line := range lines {
		if w := len([]rune(line)); w > longest {
			longest = w
		}
	}
	width = float64(longest + 4)
	height = float64(len(lines) + 2)
	if width < 20 {
		width = 20
	}
	if height < 3 {
		height = 3
	}
	return width, height
}

// ContentLines returns the node's content: its label followed by its body
// lines.
//
// It is the text the built-in renderer draws inside the node's frame.
func (n Node) ContentLines() []string {
	return n.contentLines()
}

// contentLines returns the node's title and body lines.
func (n Node) contentLines() []string {
	lines := make([]string, 0, len(n.Lines)+1)
	if n.Label != "" {
		lines = append(lines, n.Label)
	}
	lines = append(lines, n.Lines...)
	if len(lines) == 0 {
		lines = append(lines, "")
	}
	return lines
}

// Clamp returns the value v, limited to the range [lo, hi].
//
// A value inside the range is returned unchanged, a value below it becomes
// lo, and a value above it becomes hi. It is the one place the library moves
// a number into a range, so that the zoom limits and the extents behave the
// same way.
func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Unresolve forgets the node's resolved position.
//
// The engine calls it on a node that comes from the host: the host's node may
// carry the resolution of a different graph, and the position is resolved
// again when the graph changes.
func (n *Node) Unresolve() {
	n.absolute = n.Position
	n.absoluteSet = false
}

// SameContent reports whether two nodes have the same content.
//
// The resolved position is not part of the content: it is derived from the
// graph, and two nodes that differ only in it are the same node.
func SameContent(a, b Node) bool {
	a.Unresolve()
	b.Unresolve()
	return reflect.DeepEqual(a, b)
}
