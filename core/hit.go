package core

import "math"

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
	handleType HandleType
	corner     Position
	end        string // "source" or "target", for a reconnect anchor
}

// hitTestLocked resolves what is under a screen position.
//
// The order is fixed (REQ-INPUT-010): resize corners, then edge anchors, then
// handles, then nodes, then edges, then the pane. Chrome is resolved by the
// host before the event reaches the engine.
//
// The caller holds the lock.
func (s *Store) hitTestLocked(screen Point) hit {
	flow := s.viewport.Unproject(screen)

	if target, ok := s.hitResizeCornerLocked(flow); ok {
		return target
	}
	if target, ok := s.hitReconnectAnchorLocked(flow); ok {
		return target
	}
	if target, ok := s.hitHandleLocked(flow); ok {
		return target
	}
	if target, ok := s.hitNodeLocked(flow); ok {
		return target
	}
	if target, ok := s.hitEdgeLocked(flow); ok {
		return target
	}
	return hit{kind: hitPane}
}

// hitResizeCornerLocked finds a resize corner under the point. Only the
// focused node has visible resize corners.
func (s *Store) hitResizeCornerLocked(flow Point) (hit, bool) {
	nodeID := s.state.gesture.NodeID
	if nodeID == "" {
		nodeID = s.focusedID
	}
	if nodeID == "" {
		return hit{}, false
	}

	node, ok := s.nodes[nodeID]
	if !ok {
		return hit{}, false
	}

	bounds := node.Bounds()
	size := node.EffectiveSize()
	radius := s.opts.Interaction.ConnectionRadius

	corners := []struct {
		corner Position
		at     Point
	}{
		{PositionTop, Point{X: bounds.X, Y: bounds.Y}},
		{PositionTop, Point{X: bounds.X + size.Width, Y: bounds.Y}},
		{PositionBottom, Point{X: bounds.X, Y: bounds.Y + size.Height}},
		{PositionBottom, Point{X: bounds.X + size.Width, Y: bounds.Y + size.Height}},
	}

	for _, c := range corners {
		if flow.Distance(c.at) <= float64(radius) {
			return hit{kind: hitResize, nodeID: nodeID, corner: c.corner}, true
		}
	}
	return hit{}, false
}

// hitReconnectAnchorLocked finds an edge's endpoint anchor under the point.
//
// The anchors sit on the edge's source and target handles, which is where a
// user naturally reaches for them.
func (s *Store) hitReconnectAnchorLocked(flow Point) (hit, bool) {
	radius := float64(s.opts.Interaction.ConnectionRadius)

	for _, id := range s.edgeOrder {
		edge, ok := s.edges[id]
		if !ok || edge.Hidden {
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

		sourcePoint := s.handlePointLocked(*source, edge.SourceHandleID, HandleSource)
		targetPoint := s.handlePointLocked(*target, edge.TargetHandleID, HandleTarget)

		if flow.Distance(sourcePoint) <= radius {
			return hit{kind: hitReconnect, edgeID: id, end: "source"}, true
		}
		if flow.Distance(targetPoint) <= radius {
			return hit{kind: hitReconnect, edgeID: id, end: "target"}, true
		}
	}
	return hit{}, false
}

// hitHandleLocked finds a handle under the point.
func (s *Store) hitHandleLocked(flow Point) (hit, bool) {
	radius := float64(s.opts.Interaction.ConnectionRadius)

	for _, node := range s.nodesInDrawOrder() {
		if node.Hidden {
			continue
		}
		if !node.IsConnectable(s.opts.Nodes.Connectable) {
			continue
		}
		for _, handle := range node.EffectiveHandles() {
			if handle.Connectable != nil && !*handle.Connectable {
				continue
			}
			if flow.Distance(node.HandlePosition(handle)) <= radius {
				return hit{
					kind:       hitHandle,
					nodeID:     node.ID,
					handleID:   handle.ID,
					handleType: handle.Type,
				}, true
			}
		}
	}
	return hit{}, false
}

// hitNodeLocked finds a node under the point.
func (s *Store) hitNodeLocked(flow Point) (hit, bool) {
	for _, node := range s.nodesInDrawOrder() {
		if node.Hidden {
			continue
		}
		if node.Bounds().Contains(flow) {
			return hit{kind: hitNode, nodeID: node.ID}, true
		}
	}
	return hit{}, false
}

// hitEdgeLocked finds an edge under the point, by distance to its path.
func (s *Store) hitEdgeLocked(flow Point) (hit, bool) {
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

		distance := distanceToPath(flow, path)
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
		return hit{}, false
	}
	return hit{kind: hitEdge, edgeID: bestID}, true
}

// nodesInDrawOrder returns the nodes in the order they are drawn: by z-index,
// then by insertion order, with the topmost last.
func (s *Store) nodesInDrawOrder() []Node {
	nodes := make([]Node, 0, len(s.nodeOrder))
	for _, id := range s.nodeOrder {
		if node, ok := s.nodes[id]; ok {
			nodes = append(nodes, *node)
		}
	}

	// A stable insertion sort by z-index.
	for i := 1; i < len(nodes); i++ {
		for j := i; j > 0 && nodes[j].ZIndex < nodes[j-1].ZIndex; j-- {
			nodes[j], nodes[j-1] = nodes[j-1], nodes[j]
		}
	}
	return nodes
}

// edgePathLocked computes an edge's path in flow space.
//
// The caller holds the lock.
func (s *Store) edgePathLocked(edge Edge) (Path, bool) {
	source, ok := s.nodes[edge.Source]
	if !ok {
		return Path{}, false
	}
	target, ok := s.nodes[edge.Target]
	if !ok {
		return Path{}, false
	}

	sourcePoint := s.handlePointLocked(*source, edge.SourceHandleID, HandleSource)
	targetPoint := s.handlePointLocked(*target, edge.TargetHandleID, HandleTarget)

	params := PathParams{
		SourceX:        sourcePoint.X,
		SourceY:        sourcePoint.Y,
		TargetX:        targetPoint.X,
		TargetY:        targetPoint.Y,
		SourcePosition: sourcePoint2Position(*source, edge.SourceHandleID, HandleSource),
		TargetPosition: sourcePoint2Position(*target, edge.TargetHandleID, HandleTarget),
	}

	switch edge.Type {
	case "straight":
		return StraightPath(params), true
	case "step":
		return StepPath(params), true
	case "smoothstep":
		return SmoothStepPath(params), true
	default:
		return BezierPath(params), true
	}
}

// handlePointLocked returns the flow-space position of a node's handle.
//
// The caller holds the lock.
func (s *Store) handlePointLocked(node Node, handleID *string, handleType HandleType) Point {
	handle, ok := node.FindHandle(derefString(handleID), handleType)
	if !ok {
		// The node does not have that kind of handle; fall back to the
		// side the node would use.
		side := node.SourcePosition
		if handleType == HandleTarget {
			side = node.TargetPosition
		}
		handle = Handle{Type: handleType, Side: side, Offset: 0.5}
	}
	return node.HandlePosition(handle)
}

// sourcePoint2Position returns the side a handle sits on.
func sourcePoint2Position(node Node, handleID *string, handleType HandleType) Position {
	handle, ok := node.FindHandle(derefString(handleID), handleType)
	if !ok {
		side := node.SourcePosition
		if handleType == HandleTarget {
			side = node.TargetPosition
		}
		return side
	}
	return handle.Side
}

// distanceToPath returns the distance from a point to the nearest segment of
// a path.
func distanceToPath(p Point, path Path) float64 {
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
func distanceToSegment(p, a, b Point) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	lengthSquared := dx*dx + dy*dy

	if lengthSquared == 0 {
		return p.Distance(a)
	}

	t := ((p.X-a.X)*dx + (p.Y-a.Y)*dy) / lengthSquared
	t = math.Max(0, math.Min(1, t))

	closest := Point{X: a.X + t*dx, Y: a.Y + t*dy}
	return p.Distance(closest)
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
