package engine

import (
	"math"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// hitKind is the kind of thing a pointer is over.
type hitKind int

const (
	// hitNone means nothing was hit.
	hitNone hitKind = iota
	// hitPane is empty canvas.
	hitPane
	// hitNode is a node.
	hitNode
	// hitEdge is an edge.
	hitEdge
	// hitHandle is a handle on a node.
	hitHandle
	// hitResize is a resize corner of a node.
	hitResize
	// hitReconnect is an edge's endpoint anchor.
	hitReconnect
)

// hit describes what a pointer is over.
type hit struct {
	kind       hitKind
	nodeID     string
	edgeID     string
	handleID   string
	handleType model.HandleType
	corner     model.ResizeCorner
	end        string // "source" or "target", for a reconnect anchor
}

// hitTestLocked resolves what is under a screen position.
//
// The order is fixed (REQ-INPUT-010): resize corners, then edge anchors, then
// handles, then nodes, then edges, then the pane. Chrome is resolved by the
// host before the event reaches the engine.
//
// The caller holds the lock.
func (s *Store) hitTestLocked(screen model.Point) hit {
	flow := s.viewport.Unproject(screen)

	if target, ok := s.hitResizeCornerLocked(flow); ok {
		return target
	}
	if target, ok := s.hitReconnectAnchorLocked(flow, true); ok {
		return target
	}

	// The hidden set is resolved once: walking every parent chain for
	// every node would make a hit test quadratic in the size of the graph.
	hidden := s.hiddenNodesLocked()

	if target, ok := s.hitHandleLocked(flow, hidden); ok {
		return target
	}
	if target, ok := s.hitNodeLocked(flow, hidden); ok {
		return target
	}
	if target, ok := s.hitEdgeLocked(flow); ok {
		return target
	}
	return hit{kind: hitPane}
}

// hiddenNodesLocked returns the ids of the hidden nodes.
//
// The caller holds the lock.
func (s *Store) hiddenNodesLocked() map[string]bool {
	return model.HiddenNodes(s.nodesLocked())
}

// hitResizeCornerLocked finds a resize corner under the point. Only the
// focused node has visible resize corners.
func (s *Store) hitResizeCornerLocked(flow model.Point) (hit, bool) {
	nodeID := s.state.gesture.NodeID
	if nodeID == "" {
		nodeID = s.focusedID
	}
	if nodeID == "" {
		return hit{kind: hitNone}, false
	}

	node, ok := s.nodes[nodeID]
	if !ok {
		return hit{kind: hitNone}, false
	}

	bounds := node.Bounds()
	size := node.EffectiveSize()
	radius := s.opts.Interaction.ConnectionRadius

	// The corners sit on the node's own corner cells, which is where the
	// renderer draws them. A resize handle that is drawn in one place and
	// hit-tested in another cannot be grabbed (REQ-INPUT-100).
	//
	// Each corner reaches outwards, away from the node, so that a corner
	// never swallows the node's own content.
	corners := []struct {
		corner model.ResizeCorner
		at     model.Point
		out    model.Point
	}{
		{model.ResizeTopLeft, model.Point{X: bounds.X, Y: bounds.Y}, model.Point{X: -1, Y: -1}},
		{model.ResizeTopRight, model.Point{X: bounds.X + size.Width - 1, Y: bounds.Y}, model.Point{X: 1, Y: -1}},
		{model.ResizeBottomLeft, model.Point{X: bounds.X, Y: bounds.Y + size.Height - 1}, model.Point{X: -1, Y: 1}},
		{model.ResizeBottomRight, model.Point{X: bounds.X + size.Width - 1, Y: bounds.Y + size.Height - 1}, model.Point{X: 1, Y: 1}},
	}

	for _, c := range corners {
		if !cornerReachable(flow, c.at, c.out, float64(radius)) {
			continue
		}

		// A handle that is nearer than the corner wins. On a small node
		// the corner and the handle are a cell apart, and a corner that
		// shadows the handle would make the handle unreachable
		// (REQ-INPUT-010, REQ-INPUT-014).
		if s.handleNearerThanLocked(node, flow, c.at) {
			continue
		}

		return hit{kind: hitResize, nodeID: nodeID, corner: c.corner}, true
	}
	return hit{kind: hitNone}, false
}

// cornerReachable reports whether a resize corner is under the point.
//
// The corner is the cell it is drawn on, plus the cells it reaches towards
// — outwards, away from the node — within the radius.
func cornerReachable(flow, at, out model.Point, radius float64) bool {
	dx := flow.X - at.X
	dy := flow.Y - at.Y

	if dx*out.X < 0 || dy*out.Y < 0 {
		// The point is on the node's side of the corner.
		return false
	}

	return math.Abs(dx) <= radius && math.Abs(dy) <= radius
}

// handleNearerThanLocked reports whether one of a node's handles is nearer to
// the point than the corner is.
//
// The caller holds the lock.
func (s *Store) handleNearerThanLocked(node *model.Node, flow model.Point, corner model.Point) bool {
	cornerDistance := chebyshevDistance(flow, corner)

	for _, handle := range node.EffectiveHandles() {
		at := node.HandlePosition(handle)
		if chebyshevDistance(flow, at) < cornerDistance {
			return true
		}
	}
	return false
}

// chebyshevDistance returns the distance between two points measured in
// cells: the largest of the two axis distances.
//
// It is the right measure for a grid: a point one cell to the left and one
// cell above is one cell away, not one and a half.
func chebyshevDistance(a, b model.Point) float64 {
	dx := math.Abs(a.X - b.X)
	dy := math.Abs(a.Y - b.Y)
	return math.Max(dx, dy)
}

// hitReconnectAnchorLocked finds an edge's endpoint anchor under the point.
//
// The anchors sit just outside the edge's source and target handles, which is
// where a user naturally reaches for them.
//
// An anchor is *live* only when its edge is hovered or selected. The anchors
// are two cells out from the handles, so they never shadow the handle itself:
// pressing the handle starts a connection, and pressing the anchor starts a
// reconnect (REQ-INPUT-080).
//
// The caller holds the lock.
func (s *Store) hitReconnectAnchorLocked(flow model.Point, liveOnly bool) (hit, bool) {
	// The anchor is a precise target: the cell itself. The handle's own
	// radius reaches one cell out, and the two must not share it.
	radius := 0.5

	for _, id := range s.edgeOrder {
		edge, ok := s.edges[id]
		if !ok || edge.Hidden {
			continue
		}

		if liveOnly && s.hoverEdgeID != id && !s.selection.HasEdge(id) {
			continue
		}

		source, ok := s.nodes[edge.Source]
		if !ok {
			continue
		}
		target, ok := s.nodes[edge.Target]
		if !ok {
			continue
		}

		if flow.Distance(reconnectAnchor(*source, edge.SourceHandleID, model.HandleSource)) <= radius {
			return hit{kind: hitReconnect, edgeID: id, end: "source"}, true
		}
		if flow.Distance(reconnectAnchor(*target, edge.TargetHandleID, model.HandleTarget)) <= radius {
			return hit{kind: hitReconnect, edgeID: id, end: "target"}, true
		}
	}
	return hit{kind: hitNone}, false
}

// hitHandleLocked finds a handle under the point.
func (s *Store) hitHandleLocked(flow model.Point, hidden map[string]bool) (hit, bool) {
	radius := float64(s.opts.Interaction.ConnectionRadius)

	for _, node := range s.nodesInHitOrder() {
		if hidden[node.ID] {
			continue
		}
		if !node.IsConnectable(s.opts.Nodes.Connectable) {
			continue
		}
		for _, handle := range node.EffectiveHandles() {
			if handle.Connectable != nil && !*handle.Connectable {
				continue
			}
			// The radius is measured in screen cells, so that it does
			// not change with the zoom (REQ-INPUT-013).
			handlePoint := node.HandlePosition(handle)
			if s.viewport.Project(flow).Distance(s.viewport.Project(handlePoint)) <= radius {
				return hit{
					kind:       hitHandle,
					nodeID:     node.ID,
					handleID:   handle.ID,
					handleType: handle.Type,
				}, true
			}
		}
	}
	return hit{kind: hitNone}, false
}

// hitNodeLocked finds a node under the point.
//
// The nodes are tested from the topmost down, so a child is hit before the
// group that contains it (REQ-SUB-030).
func (s *Store) hitNodeLocked(flow model.Point, hidden map[string]bool) (hit, bool) {
	for _, node := range s.nodesInHitOrder() {
		if hidden[node.ID] {
			continue
		}
		if node.Bounds().Contains(flow) {
			return hit{kind: hitNode, nodeID: node.ID}, true
		}
	}
	return hit{kind: hitNone}, false
}

// hitEdgeLocked finds an edge under the point, by distance to its path.
func (s *Store) hitEdgeLocked(flow model.Point) (hit, bool) {
	best := math.Inf(1)
	bestID := ""

	for _, id := range s.edgeOrder {
		edge, ok := s.edges[id]
		if !ok || edge.Hidden {
			continue
		}

		path, ok := s.edgePathLocked(*edge)
		if !ok {
			continue
		}

		// The radius is measured in screen cells, so that it does not
		// change with the zoom (REQ-INPUT-013).
		screen := s.viewport.Project(flow)
		screenPath := make([]model.Point, 0, len(path.Points))
		for _, p := range path.Points {
			screenPath = append(screenPath, s.viewport.Project(p))
		}
		distance := distanceToPath(screen, model.Path{Points: screenPath})

		radius := edge.InteractionWidth
		if radius <= 0 {
			radius = s.opts.Edges.InteractionWidth
		}
		if radius <= 0 {
			radius = 1
		}

		if distance <= radius && distance < best {
			best = distance
			bestID = id
		}
	}

	if bestID == "" {
		return hit{kind: hitNone}, false
	}
	return hit{kind: hitEdge, edgeID: bestID}, true
}

// nodesInDrawOrder returns the nodes in the order they are drawn: by z-index,
// then by insertion order, with the topmost last.
//
// The order is a depth-first walk of the parent tree, so a parent always
// comes before its children (REQ-SUB-012).
func (s *Store) nodesInDrawOrder() []model.Node {
	return model.DrawOrder(s.nodesLocked())
}

// nodesInHitOrder returns the nodes in the order they are hit-tested: the
// topmost first.
//
// It is the reverse of the draw order, so the last thing drawn is the first
// thing hit. A child is therefore always hit before its parent (REQ-SUB-030).
func (s *Store) nodesInHitOrder() []model.Node {
	order := s.nodesInDrawOrder()
	for i, j := 0, len(order)-1; i < j; i, j = i+1, j-1 {
		order[i], order[j] = order[j], order[i]
	}
	return order
}

// edgePathLocked computes an edge's path in flow space.
//
// The paths are cached: a hit test asks for every edge's path, and computing
// them afresh each time would make a pointer event expensive on a large
// graph. The cache is thrown away whenever the graph changes, so a stale
// path is never served (REQ-QUAL-014).
//
// The caller holds the lock.
func (s *Store) edgePathLocked(edge model.Edge) (model.Path, bool) {
	if s.edgePathRev != s.revision {
		s.edgePaths = map[string]model.Path{}
		s.edgePathRev = s.revision
	}

	if path, ok := s.edgePaths[edge.ID]; ok {
		return path, true
	}

	source, ok := s.nodes[edge.Source]
	if !ok {
		return model.Path{}, false
	}
	target, ok := s.nodes[edge.Target]
	if !ok {
		return model.Path{}, false
	}

	sourcePoint := s.handlePointLocked(*source, edge.SourceHandleID, model.HandleSource)
	targetPoint := s.handlePointLocked(*target, edge.TargetHandleID, model.HandleTarget)

	params := model.PathParams{
		SourceX:        sourcePoint.X,
		SourceY:        sourcePoint.Y,
		TargetX:        targetPoint.X,
		TargetY:        targetPoint.Y,
		SourcePosition: sourcePoint2Position(*source, edge.SourceHandleID, model.HandleSource),
		TargetPosition: sourcePoint2Position(*target, edge.TargetHandleID, model.HandleTarget),
	}

	path := model.EdgePath(edge.Type, params)
	if s.edgePaths == nil {
		s.edgePaths = map[string]model.Path{}
	}
	s.edgePaths[edge.ID] = path

	return path, true
}

// handlePointLocked returns the flow-space position of a node's handle.
//
// The caller holds the lock.
func (s *Store) handlePointLocked(node model.Node, handleID *string, handleType model.HandleType) model.Point {
	handle, ok := node.FindHandle(derefString(handleID), handleType)
	if !ok {
		// The node does not have that kind of handle; fall back to the
		// side the node would use.
		side := node.SourcePosition
		if handleType == model.HandleTarget {
			side = node.TargetPosition
		}
		handle = model.Handle{Type: handleType, Side: side, Offset: 0.5}
	}
	return node.HandlePosition(handle)
}

// sourcePoint2Position returns the side a handle sits on.
func sourcePoint2Position(node model.Node, handleID *string, handleType model.HandleType) model.Position {
	handle, ok := node.FindHandle(derefString(handleID), handleType)
	if !ok {
		side := node.SourcePosition
		if handleType == model.HandleTarget {
			side = node.TargetPosition
		}
		return side
	}
	return handle.Side
}

// reconnectAnchor returns the point an edge's reconnect anchor sits at.
//
// The anchor is two cells outside the handle, so that the handle's own hit
// radius does not reach it: pressing the handle starts a new connection, and
// pressing the anchor starts a reconnect (REQ-INPUT-080).
func reconnectAnchor(node model.Node, handleID *string, handleType model.HandleType) model.Point {
	handle, ok := node.FindHandle(derefString(handleID), handleType)
	if !ok {
		side := node.SourcePosition
		if handleType == model.HandleTarget {
			side = node.TargetPosition
		}
		handle = model.Handle{Type: handleType, Side: side, Offset: 0.5}
	}

	point := node.HandlePosition(handle)

	switch handle.Side {
	case model.PositionRight:
		point.X += 2
	case model.PositionLeft:
		point.X -= 2
	case model.PositionTop:
		point.Y -= 2
	case model.PositionBottom:
		point.Y += 2
	}

	return point
}

// distanceToPath returns the distance from a point to the nearest segment of
// a path.
func distanceToPath(p model.Point, path model.Path) float64 {
	best := math.Inf(1)
	for i := 1; i < len(path.Points); i++ {
		distance := distanceToSegment(p, path.Points[i-1], path.Points[i])
		if distance < best {
			best = distance
		}
	}
	if len(path.Points) == 1 {
		return p.Distance(path.Points[0])
	}
	return best
}

// distanceToSegment returns the distance from a point to a line segment.
func distanceToSegment(p, a, b model.Point) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	lengthSquared := dx*dx + dy*dy

	if lengthSquared == 0 {
		return p.Distance(a)
	}

	t := ((p.X-a.X)*dx + (p.Y-a.Y)*dy) / lengthSquared
	t = math.Max(0, math.Min(1, t))

	closest := model.Point{X: a.X + t*dx, Y: a.Y + t*dy}
	return p.Distance(closest)
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
