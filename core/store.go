package core

import (
	"fmt"
	"reflect"
	"sync"
)

// Store owns a graph and everything about it: the nodes, the edges, the
// selection, the keyboard focus, the viewport and the gesture in progress.
//
// The store is safe for concurrent use. A host may mutate the graph from a
// background goroutine while the interface thread reads it.
//
// Mutations are applied through the store's methods and are published as a
// [ChangeSet] to any subscriber. The host never has to apply them.
type Store struct {
	mu sync.RWMutex

	opts Options

	nodes     map[string]*Node
	nodeOrder []string

	edges     map[string]*Edge
	edgeOrder []string

	selection Selection
	focusedID string

	viewport Viewport
	width    int
	height   int

	state       interactionState
	connection  ConnectionState
	hoverNodeID string
	hoverEdgeID string

	// keyboard is the keyboard-driven gesture in progress, if any.
	keyboard keyboardMode

	listeners      []changeListener
	errorListeners []errorListener
	initListener   func()

	revision uint64

	nextListenerID int

	// batchDepth counts nested Batch calls. While it is greater than zero,
	// changes accumulate instead of being published.
	batchDepth int
	pending    ChangeSet
}

// NewStore returns a store configured with the given options.
//
// The options are validated: a zoom range with MinZoom above MaxZoom is
// rejected, as is a negative or zero zoom step.
func NewStore(opts Options) (*Store, error) {
	if opts.Viewport.MinZoom > opts.Viewport.MaxZoom {
		return nil, fmt.Errorf("%w: MinZoom %v is above MaxZoom %v",
			ErrInvalid, opts.Viewport.MinZoom, opts.Viewport.MaxZoom)
	}
	if opts.Viewport.ZoomStep <= 1 {
		return nil, fmt.Errorf("%w: ZoomStep must be greater than 1, got %v",
			ErrInvalid, opts.Viewport.ZoomStep)
	}
	if opts.Viewport.WheelZoomStep <= 1 {
		return nil, fmt.Errorf("%w: WheelZoomStep must be greater than 1, got %v",
			ErrInvalid, opts.Viewport.WheelZoomStep)
	}

	viewport := opts.Viewport.InitialViewport
	if viewport.Zoom == 0 {
		viewport.Zoom = 1
	}
	viewport.Zoom = clampFloat(viewport.Zoom, opts.Viewport.MinZoom, opts.Viewport.MaxZoom)

	return &Store{
		opts:     opts,
		nodes:    map[string]*Node{},
		edges:    map[string]*Edge{},
		viewport: viewport,
	}, nil
}

// Options returns the store's configuration.
func (s *Store) Options() Options {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.opts
}

// Revision returns a counter that increases on every effective mutation.
func (s *Store) Revision() uint64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.revision
}

// ── Reading ────────────────────────────────────────────────────────────────

// Nodes returns a copy of the node collection, in insertion order.
func (s *Store) Nodes() []Node {
	s.mu.RLock()
	defer s.mu.RUnlock()

	nodes := make([]Node, 0, len(s.nodeOrder))
	for _, id := range s.nodeOrder {
		if n, ok := s.nodes[id]; ok {
			nodes = append(nodes, *n)
		}
	}
	return nodes
}

// Edges returns a copy of the edge collection, in insertion order.
func (s *Store) Edges() []Edge {
	s.mu.RLock()
	defer s.mu.RUnlock()

	edges := make([]Edge, 0, len(s.edgeOrder))
	for _, id := range s.edgeOrder {
		if e, ok := s.edges[id]; ok {
			edges = append(edges, *e)
		}
	}
	return edges
}

// Node returns the node with the given id.
func (s *Store) Node(id string) (Node, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	n, ok := s.nodes[id]
	if !ok {
		return Node{}, false
	}
	return *n, true
}

// Edge returns the edge with the given id.
func (s *Store) Edge(id string) (Edge, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	e, ok := s.edges[id]
	if !ok {
		return Edge{}, false
	}
	return *e, true
}

// Selection returns the current selection.
func (s *Store) Selection() Selection {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.selection.copy()
}

// FocusedID returns the id of the element that has keyboard focus.
func (s *Store) FocusedID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.focusedID
}

// Viewport returns the current viewport.
func (s *Store) Viewport() Viewport {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.viewport
}

// Size returns the size of the canvas the flow is drawn on, in cells.
func (s *Store) Size() (width, height int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.width, s.height
}

// Gesture returns the gesture currently in progress.
func (s *Store) Gesture() Gesture {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.gesture
}

// ConnectionState returns the connection in progress, if any.
func (s *Store) ConnectionState() ConnectionState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.connection
}

// NodesInitialized reports whether every node has a resolved size.
func (s *Store) NodesInitialized() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, n := range s.nodes {
		if n.Measured == nil && n.Width <= 0 && n.Height <= 0 {
			return false
		}
	}
	return true
}

// ── Observing ───────────────────────────────────────────────────────────────

// OnChange registers a listener for change sets. It returns a function that
// removes the listener.
//
// Listeners are called outside the store's lock, so a listener may call back
// into the store.
func (s *Store) OnChange(fn func(ChangeSet)) func() {
	s.mu.Lock()
	defer s.mu.Unlock()

	listener := changeListener{id: s.nextListenerID, fn: fn}
	s.nextListenerID++
	s.listeners = append(s.listeners, listener)

	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		for i, candidate := range s.listeners {
			if candidate.id == listener.id {
				s.listeners = append(s.listeners[:i], s.listeners[i+1:]...)
				return
			}
		}
	}
}

// OnError registers a listener for engine errors. It returns a function that
// removes the listener.
func (s *Store) OnError(fn func(id, message string)) func() {
	s.mu.Lock()
	defer s.mu.Unlock()

	listener := errorListener{id: s.nextListenerID, fn: fn}
	s.nextListenerID++
	s.errorListeners = append(s.errorListeners, listener)

	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		for i, candidate := range s.errorListeners {
			if candidate.id == listener.id {
				s.errorListeners = append(s.errorListeners[:i], s.errorListeners[i+1:]...)
				return
			}
		}
	}
}

// OnInit registers the callback that fires once the flow has been rendered for
// the first time.
func (s *Store) OnInit(fn func()) func() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.initListener = fn
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.initListener = nil
	}
}

// NotifyInit fires the initialisation callback, if one is registered. The
// adapter calls it after the first render.
func (s *Store) NotifyInit() {
	s.mu.Lock()
	fn := s.initListener
	s.initListener = nil
	s.mu.Unlock()

	if fn != nil {
		fn()
	}
}

// ── Mutating ────────────────────────────────────────────────────────────────

// Batch groups the mutations made inside fn into a single change set.
//
// Batches may be nested; the outermost one wins.
func (s *Store) Batch(fn func()) {
	s.mu.Lock()
	s.batchDepth++
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.batchDepth--
		depth := s.batchDepth
		s.mu.Unlock()

		if depth == 0 {
			s.publish()
		}
	}()

	fn()
}

// SetNodes replaces the node collection.
//
// The relative order of nodes that already existed is preserved. Nodes that
// disappeared are reported as removals and new ones as additions.
func (s *Store) SetNodes(nodes []Node) error {
	s.mu.Lock()

	seen := make(map[string]bool, len(nodes))
	for _, n := range nodes {
		if n.ID == "" {
			s.mu.Unlock()
			return fmt.Errorf("%w: a node must have an id", ErrInvalid)
		}
		if seen[n.ID] {
			s.mu.Unlock()
			return fmt.Errorf("%w: %s", ErrDuplicateID, n.ID)
		}
		seen[n.ID] = true
	}

	next := make(map[string]*Node, len(nodes))
	order := make([]string, 0, len(nodes))

	for _, id := range s.nodeOrder {
		if !seen[id] {
			continue
		}
		if _, ok := s.nodes[id]; ok {
			order = append(order, id)
		}
	}
	for _, n := range nodes {
		if contains(order, n.ID) {
			continue
		}
		order = append(order, n.ID)
	}

	// Removals.
	for _, id := range s.nodeOrder {
		if seen[id] {
			continue
		}
		s.pending.NodeChanges = append(s.pending.NodeChanges, Change{Kind: ChangeRemove, ID: id})
		s.deleteNodeLocked(id)
	}

	// Additions and updates.
	for _, n := range nodes {
		candidate := n
		candidate.Selected = s.selection.HasNode(n.ID)
		if existing, ok := s.nodes[n.ID]; ok {
			candidate.Measured = existing.Measured
			if reflect.DeepEqual(*existing, candidate) {
				continue
			}
			s.pending.NodeChanges = append(s.pending.NodeChanges, Change{Kind: ChangeReplace, ID: n.ID, Node: &candidate})
		} else {
			s.pending.NodeChanges = append(s.pending.NodeChanges, Change{Kind: ChangeAdd, ID: n.ID, Node: &candidate})
		}
		next[n.ID] = &candidate
	}

	s.nodes = next
	s.nodeOrder = order
	s.revision++
	s.mu.Unlock()

	s.publish()
	return nil
}

// SetEdges replaces the edge collection.
func (s *Store) SetEdges(edges []Edge) error {
	s.mu.Lock()

	seen := make(map[string]bool, len(edges))
	for _, e := range edges {
		if e.ID == "" {
			s.mu.Unlock()
			return fmt.Errorf("%w: an edge must have an id", ErrInvalid)
		}
		if seen[e.ID] {
			s.mu.Unlock()
			return fmt.Errorf("%w: %s", ErrDuplicateID, e.ID)
		}
		seen[e.ID] = true
	}

	next := make(map[string]*Edge, len(edges))
	order := make([]string, 0, len(edges))

	for _, id := range s.edgeOrder {
		if seen[id] {
			order = append(order, id)
		}
	}
	for _, e := range edges {
		if contains(order, e.ID) {
			continue
		}
		order = append(order, e.ID)
	}

	for _, id := range s.edgeOrder {
		if seen[id] {
			continue
		}
		s.pending.EdgeChanges = append(s.pending.EdgeChanges, Change{Kind: ChangeRemove, ID: id})
		delete(s.edges, id)
	}

	for _, e := range edges {
		candidate := e
		candidate.Selected = s.selection.HasEdge(e.ID)
		if existing, ok := s.edges[e.ID]; ok {
			if reflect.DeepEqual(*existing, candidate) {
				next[e.ID] = existing
				continue
			}
			s.pending.EdgeChanges = append(s.pending.EdgeChanges, Change{Kind: ChangeReplace, ID: e.ID, Edge: &candidate})
		} else {
			s.pending.EdgeChanges = append(s.pending.EdgeChanges, Change{Kind: ChangeAdd, ID: e.ID, Edge: &candidate})
		}
		next[e.ID] = &candidate
	}

	s.edges = next
	s.edgeOrder = order
	s.revision++
	s.mu.Unlock()

	s.publish()
	return nil
}

// AddNode adds a node to the graph.
func (s *Store) AddNode(n Node) error {
	s.mu.Lock()

	if n.ID == "" {
		s.mu.Unlock()
		return fmt.Errorf("%w: a node must have an id", ErrInvalid)
	}
	if _, exists := s.nodes[n.ID]; exists {
		s.mu.Unlock()
		return fmt.Errorf("%w: %s", ErrDuplicateID, n.ID)
	}

	candidate := n
	candidate.Selected = s.selection.HasNode(n.ID)
	s.nodes[n.ID] = &candidate
	s.nodeOrder = append(s.nodeOrder, n.ID)
	s.pending.NodeChanges = append(s.pending.NodeChanges, Change{Kind: ChangeAdd, ID: n.ID, Node: &candidate})
	s.revision++
	s.mu.Unlock()

	s.publish()
	return nil
}

// UpdateNode applies fn to the node with the given id.
//
// fn runs while the store's lock is held, so it may read the current state. It
// must not retain the pointer it is given.
func (s *Store) UpdateNode(id string, fn func(*Node)) error {
	s.mu.Lock()

	n, ok := s.nodes[id]
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("%w: node %s", ErrNotFound, id)
	}

	before := *n
	fn(n)
	after := *n
	after.Selected = s.selection.HasNode(id)

	if reflect.DeepEqual(before, after) {
		s.mu.Unlock()
		return nil
	}

	s.nodes[id] = &after
	s.pending.NodeChanges = append(s.pending.NodeChanges, Change{Kind: ChangeUpdate, ID: id, Node: &after})
	s.revision++
	s.mu.Unlock()

	s.publish()
	return nil
}

// RemoveNode removes a node and every edge that touches it.
func (s *Store) RemoveNode(id string) error {
	s.mu.Lock()

	if _, ok := s.nodes[id]; !ok {
		s.mu.Unlock()
		return fmt.Errorf("%w: node %s", ErrNotFound, id)
	}

	s.removeNodeLocked(id)
	s.revision++
	s.mu.Unlock()

	s.publish()
	return nil
}

// RemoveNodes removes several nodes and their edges.
func (s *Store) RemoveNodes(ids []string) error {
	s.mu.Lock()

	for _, id := range ids {
		if _, ok := s.nodes[id]; !ok {
			s.mu.Unlock()
			return fmt.Errorf("%w: node %s", ErrNotFound, id)
		}
	}
	for _, id := range ids {
		s.removeNodeLocked(id)
	}
	s.revision++
	s.mu.Unlock()

	s.publish()
	return nil
}

// AddEdge adds an edge to the graph.
//
// The edge's endpoints must exist; if they do not, the edge is still added
// but is reported as dangling.
func (s *Store) AddEdge(e Edge) error {
	s.mu.Lock()

	if e.ID == "" {
		e.ID = EdgeID(e)
	}
	if _, exists := s.edges[e.ID]; exists {
		s.mu.Unlock()
		return fmt.Errorf("%w: %s", ErrDuplicateID, e.ID)
	}

	candidate := e
	candidate.Selected = s.selection.HasEdge(e.ID)
	s.edges[e.ID] = &candidate
	s.edgeOrder = append(s.edgeOrder, e.ID)
	s.pending.EdgeChanges = append(s.pending.EdgeChanges, Change{Kind: ChangeAdd, ID: e.ID, Edge: &candidate})
	s.revision++
	s.mu.Unlock()

	s.publish()
	s.reportDangling(e.ID)
	return nil
}

// UpdateEdge applies fn to the edge with the given id.
func (s *Store) UpdateEdge(id string, fn func(*Edge)) error {
	s.mu.Lock()

	e, ok := s.edges[id]
	if !ok {
		s.mu.Unlock()
		return fmt.Errorf("%w: edge %s", ErrNotFound, id)
	}

	before := *e
	fn(e)
	after := *e
	after.Selected = s.selection.HasEdge(id)

	if reflect.DeepEqual(before, after) {
		s.mu.Unlock()
		return nil
	}

	s.edges[id] = &after
	s.pending.EdgeChanges = append(s.pending.EdgeChanges, Change{Kind: ChangeUpdate, ID: id, Edge: &after})
	s.revision++
	s.mu.Unlock()

	s.publish()
	return nil
}

// RemoveEdge removes an edge from the graph.
func (s *Store) RemoveEdge(id string) error {
	s.mu.Lock()

	if _, ok := s.edges[id]; !ok {
		s.mu.Unlock()
		return fmt.Errorf("%w: edge %s", ErrNotFound, id)
	}

	delete(s.edges, id)
	s.edgeOrder = remove(s.edgeOrder, id)
	s.pending.EdgeChanges = append(s.pending.EdgeChanges, Change{Kind: ChangeRemove, ID: id})
	s.revision++
	s.mu.Unlock()

	s.publish()
	return nil
}

// removeNodeLocked removes a node, its edges and its selection state. The
// caller must hold the lock.
func (s *Store) removeNodeLocked(id string) {
	delete(s.nodes, id)
	s.nodeOrder = remove(s.nodeOrder, id)
	s.pending.NodeChanges = append(s.pending.NodeChanges, Change{Kind: ChangeRemove, ID: id})

	for _, edgeID := range s.edgeOrder {
		e, ok := s.edges[edgeID]
		if !ok {
			continue
		}
		if e.Source != id && e.Target != id {
			continue
		}
		delete(s.edges, edgeID)
		s.edgeOrder = remove(s.edgeOrder, edgeID)
		s.pending.EdgeChanges = append(s.pending.EdgeChanges, Change{Kind: ChangeRemove, ID: edgeID})
	}

	if s.selection.HasNode(id) {
		s.selection.Nodes = remove(s.selection.Nodes, id)
	}
	if s.focusedID == id {
		s.focusedID = ""
	}
}

// deleteNodeLocked is removeNodeLocked without the edge cascade, used when a
// whole collection is being replaced.
func (s *Store) deleteNodeLocked(id string) {
	delete(s.nodes, id)
	s.nodeOrder = remove(s.nodeOrder, id)
	if s.selection.HasNode(id) {
		s.selection.Nodes = remove(s.selection.Nodes, id)
	}
	if s.focusedID == id {
		s.focusedID = ""
	}
}

// ── Selection and focus ─────────────────────────────────────────────────────

// SetSelection replaces the selection.
func (s *Store) SetSelection(nodeIDs, edgeIDs []string) {
	s.mu.Lock()

	nodes := make([]string, 0, len(nodeIDs))
	for _, id := range nodeIDs {
		if _, ok := s.nodes[id]; ok {
			nodes = append(nodes, id)
		}
	}
	edges := make([]string, 0, len(edgeIDs))
	for _, id := range edgeIDs {
		if _, ok := s.edges[id]; ok {
			edges = append(edges, id)
		}
	}

	if equalStrings(s.selection.Nodes, nodes) && equalStrings(s.selection.Edges, edges) {
		s.mu.Unlock()
		return
	}

	s.selection = Selection{Nodes: nodes, Edges: edges}
	s.syncSelectionLocked()
	s.revision++
	s.mu.Unlock()

	s.publish()
	s.notifySelectionChange()
}

// SelectAll selects every node and every edge.
func (s *Store) SelectAll() {
	s.mu.RLock()
	nodeIDs := make([]string, 0, len(s.nodeOrder))
	nodeIDs = append(nodeIDs, s.nodeOrder...)
	edgeIDs := make([]string, 0, len(s.edgeOrder))
	edgeIDs = append(edgeIDs, s.edgeOrder...)
	s.mu.RUnlock()

	s.SetSelection(nodeIDs, edgeIDs)
}

// ClearSelection empties the selection.
func (s *Store) ClearSelection() {
	s.SetSelection(nil, nil)
}

// SetFocused sets the element that has keyboard focus.
func (s *Store) SetFocused(id string) {
	s.mu.Lock()

	if id != "" {
		if _, ok := s.nodes[id]; !ok {
			if _, ok := s.edges[id]; !ok {
				s.mu.Unlock()
				return
			}
		}
	}
	if s.focusedID == id {
		s.mu.Unlock()
		return
	}

	s.focusedID = id
	s.revision++
	s.mu.Unlock()

	s.publish()
}

// syncSelectionLocked mirrors the selection onto the elements. The caller must
// hold the lock.
func (s *Store) syncSelectionLocked() {
	for id, n := range s.nodes {
		selected := s.selection.HasNode(id)
		if n.Selected != selected {
			n.Selected = selected
			s.pending.NodeChanges = append(s.pending.NodeChanges, Change{
				Kind:     ChangeSelect,
				ID:       id,
				Selected: &selected,
			})
		}
	}
	for id, e := range s.edges {
		selected := s.selection.HasEdge(id)
		if e.Selected != selected {
			e.Selected = selected
			s.pending.EdgeChanges = append(s.pending.EdgeChanges, Change{
				Kind:     ChangeSelect,
				ID:       id,
				Selected: &selected,
			})
		}
	}
}

// ── Viewport ───────────────────────────────────────────────────────────────

// SetViewport replaces the viewport, clamping the zoom.
func (s *Store) SetViewport(v Viewport) {
	s.mu.Lock()

	v.Zoom = clampFloat(v.Zoom, s.opts.Viewport.MinZoom, s.opts.Viewport.MaxZoom)
	if v == s.viewport {
		s.mu.Unlock()
		return
	}

	s.viewport = v
	s.revision++
	s.mu.Unlock()

	s.publish()
}

// SetSize tells the store how large the canvas is, in cells.
func (s *Store) SetSize(width, height int) {
	s.mu.Lock()
	s.width, s.height = width, height
	s.mu.Unlock()
}

// GetZoom returns the current zoom.
func (s *Store) GetZoom() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.viewport.Zoom
}

// PanBy translates the viewport.
func (s *Store) PanBy(dx, dy float64) {
	s.mu.Lock()

	v := s.viewport
	v.X += dx
	v.Y += dy
	s.applyTranslateExtentLocked(&v)
	if v == s.viewport {
		s.mu.Unlock()
		return
	}

	s.viewport = v
	s.revision++
	s.mu.Unlock()

	s.publish()
}

// ZoomIn multiplies the zoom by the zoom step, anchored at the viewport
// centre.
func (s *Store) ZoomIn(opts ZoomOptions) {
	s.mu.Lock()
	s.zoomAtLocked(s.opts.Viewport.ZoomStep, s.anchorPointLocked())
	s.mu.Unlock()

	s.publish()
}

// ZoomOut divides the zoom by the zoom step, anchored at the viewport centre.
func (s *Store) ZoomOut(opts ZoomOptions) {
	s.mu.Lock()
	s.zoomAtLocked(1/s.opts.Viewport.ZoomStep, s.anchorPointLocked())
	s.mu.Unlock()

	s.publish()
}

// ZoomTo sets the zoom, anchored at the viewport centre.
func (s *Store) ZoomTo(zoom float64, opts ZoomOptions) {
	s.mu.Lock()
	s.zoomToLocked(zoom, s.anchorPointLocked())
	s.mu.Unlock()

	s.publish()
}

// zoomToLocked sets the zoom without publishing. The caller holds the lock.
func (s *Store) zoomToLocked(zoom float64, anchor Point) {
	current := s.viewport.Zoom
	if current == 0 {
		return
	}
	s.zoomAtLocked(zoom/current, anchor)
}

// anchorPointLocked returns the screen point a zoom is anchored at: the
// viewport centre, or the pointer when a gesture is in progress.
func (s *Store) anchorPointLocked() Point {
	if s.connection.InProgress {
		return s.connection.Pointer
	}
	return Point{X: float64(s.width) / 2, Y: float64(s.height) / 2}
}

// applyTranslateExtentLocked clamps the viewport to the translate extent. The
// caller must hold the lock.
func (s *Store) applyTranslateExtentLocked(v *Viewport) {
	extent := s.opts.Viewport.TranslateExtent
	if extent == nil {
		return
	}

	// The viewport's visible rect in flow space.
	left := -v.X / v.Zoom
	top := -v.Y / v.Zoom
	right := left + float64(s.width)/v.Zoom
	bottom := top + float64(s.height)/v.Zoom

	// Keep the visible rect intersecting the extent.
	if right < extent.MinX {
		left = extent.MinX
		right = left + float64(s.width)/v.Zoom
	}
	if left > extent.MaxX {
		right = extent.MaxX
		left = right - float64(s.width)/v.Zoom
	}
	if bottom < extent.MinY {
		top = extent.MinY
		bottom = top + float64(s.height)/v.Zoom
	}
	if top > extent.MaxY {
		bottom = extent.MaxY
		top = bottom - float64(s.height)/v.Zoom
	}

	v.X = -left * v.Zoom
	v.Y = -top * v.Zoom
}

// FitView frames the graph in the canvas.
//
// A nil Nodes list frames everything; an empty but non-nil list frames nothing.
func (s *Store) FitView(opts FitViewOptions) error {
	s.mu.Lock()
	err := s.fitViewLocked(opts)
	s.mu.Unlock()

	s.publish()
	return err
}

// fitViewLocked frames the graph without publishing. The caller holds the
// lock.
func (s *Store) fitViewLocked(opts FitViewOptions) error {
	if s.width <= 0 || s.height <= 0 {
		return fmt.Errorf("%w: the canvas has no size", ErrInvalid)
	}

	// An empty but non-nil list fits nothing.
	if opts.Nodes != nil && len(opts.Nodes) == 0 {
		return nil
	}

	nodes := s.nodesForFit(opts.Nodes, opts.IncludeHiddenNodes)
	bounds := s.boundsOf(nodes, opts.IncludeHiddenNodes)
	if bounds.IsEmpty() {
		return nil
	}

	minZoom, maxZoom := s.opts.Viewport.MinZoom, s.opts.Viewport.MaxZoom
	if opts.MinZoom > 0 {
		minZoom = opts.MinZoom
	}
	if opts.MaxZoom > 0 {
		maxZoom = opts.MaxZoom
	}

	v := GetViewportForBounds(bounds, float64(s.width), float64(s.height), minZoom, maxZoom, opts.Padding)
	s.setViewportLocked(v)
	return nil
}

// FitBounds frames a rectangle of flow space in the canvas.
func (s *Store) FitBounds(bounds Rect, opts FitBoundsOptions) error {
	s.mu.Lock()
	err := s.fitBoundsLocked(bounds, opts)
	s.mu.Unlock()

	s.publish()
	return err
}

// fitBoundsLocked frames a rectangle without publishing. The caller holds the
// lock.
func (s *Store) fitBoundsLocked(bounds Rect, opts FitBoundsOptions) error {
	if s.width <= 0 || s.height <= 0 {
		return fmt.Errorf("%w: the canvas has no size", ErrInvalid)
	}

	v := GetViewportForBounds(bounds, float64(s.width), float64(s.height),
		s.opts.Viewport.MinZoom, s.opts.Viewport.MaxZoom, opts.Padding)
	s.setViewportLocked(v)
	return nil
}

// SetCenter centres the viewport on a flow-space point.
func (s *Store) SetCenter(x, y float64, opts SetCenterOptions) error {
	s.mu.Lock()
	err := s.setCenterLocked(x, y, opts)
	s.mu.Unlock()

	s.publish()
	return err
}

// setCenterLocked centres the viewport without publishing. The caller holds
// the lock.
func (s *Store) setCenterLocked(x, y float64, opts SetCenterOptions) error {
	if s.width <= 0 || s.height <= 0 {
		return fmt.Errorf("%w: the canvas has no size", ErrInvalid)
	}

	v := s.viewport
	if opts.Zoom > 0 {
		v.Zoom = clampFloat(opts.Zoom, s.opts.Viewport.MinZoom, s.opts.Viewport.MaxZoom)
	}
	v.X = float64(s.width)/2 - x*v.Zoom
	v.Y = float64(s.height)/2 - y*v.Zoom
	s.setViewportLocked(v)
	return nil
}

// nodesLocked returns the nodes without taking the lock. The caller holds it.
func (s *Store) nodesLocked() []Node {
	nodes := make([]Node, 0, len(s.nodeOrder))
	for _, id := range s.nodeOrder {
		if n, ok := s.nodes[id]; ok {
			nodes = append(nodes, *n)
		}
	}
	return nodes
}

// nodesForFit returns the nodes a fit should consider.
func (s *Store) nodesForFit(ids []string, includeHidden bool) []Node {
	if ids == nil {
		return s.nodesLocked()
	}

	nodes := make([]Node, 0, len(ids))
	for _, id := range ids {
		n, ok := s.Node(id)
		if !ok {
			continue
		}
		if n.Hidden && !includeHidden {
			continue
		}
		nodes = append(nodes, n)
	}
	return nodes
}

// boundsOf returns the bounds of the given nodes.
func (s *Store) boundsOf(nodes []Node, includeHidden bool) Rect {
	visible := make([]Node, 0, len(nodes))
	for _, n := range nodes {
		if n.Hidden && !includeHidden {
			continue
		}
		visible = append(visible, n)
	}
	return GetNodesBounds(visible)
}

// NodeBounds returns the bounds of every node.
func (s *Store) NodeBounds() Rect {
	return GetNodesBounds(s.Nodes())
}

// ── Graph queries ───────────────────────────────────────────────────────────

// Incomers returns the nodes with edges into the given node.
func (s *Store) Incomers(nodeID string) []Node {
	return s.nodesByID(GetIncomers(nodeID, s.Edges()))
}

// Outgoers returns the nodes with edges out of the given node.
func (s *Store) Outgoers(nodeID string) []Node {
	return s.nodesByID(GetOutgoers(nodeID, s.Edges()))
}

// ConnectedEdges returns the edges that touch the given node.
func (s *Store) ConnectedEdges(nodeID string) []Edge {
	return GetConnectedEdges(nodeID, s.Edges())
}

func (s *Store) nodesByID(edges []Edge) []Node {
	nodes := make([]Node, 0, len(edges))
	for _, e := range edges {
		if n, ok := s.Node(e.Target); ok {
			nodes = append(nodes, n)
		}
	}
	return nodes
}

// ── Lifecycle ───────────────────────────────────────────────────────────────

// Reset returns the store to its initial state, keeping its configuration and
// its listeners.
func (s *Store) Reset() {
	s.mu.Lock()

	s.nodes = map[string]*Node{}
	s.nodeOrder = nil
	s.edges = map[string]*Edge{}
	s.edgeOrder = nil
	s.selection = Selection{}
	s.focusedID = ""
	s.state.gesture = Gesture{}
	s.connection = ConnectionState{}
	s.hoverNodeID = ""
	s.hoverEdgeID = ""

	viewport := s.opts.Viewport.InitialViewport
	if viewport.Zoom == 0 {
		viewport.Zoom = 1
	}
	viewport.Zoom = clampFloat(viewport.Zoom, s.opts.Viewport.MinZoom, s.opts.Viewport.MaxZoom)
	s.viewport = viewport

	s.revision++
	s.mu.Unlock()

	s.publish()
}

// Snapshot returns an immutable view of the store, for rendering.
func (s *Store) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	nodes := make([]Node, 0, len(s.nodeOrder))
	for _, id := range s.nodeOrder {
		if n, ok := s.nodes[id]; ok {
			nodes = append(nodes, *n)
		}
	}
	edges := make([]Edge, 0, len(s.edgeOrder))
	for _, id := range s.edgeOrder {
		if e, ok := s.edges[id]; ok {
			edges = append(edges, *e)
		}
	}

	return Snapshot{
		nodes:     nodes,
		edges:     edges,
		selection: s.selection.copy(),
		focusedID: s.focusedID,
		viewport:  s.viewport,
		width:     s.width,
		height:    s.height,
		opts:      s.opts,
	}
}

// ── Publishing ──────────────────────────────────────────────────────────────

// publish hands the pending changes to the listeners. It must be called with
// the lock released.
func (s *Store) publish() {
	s.mu.Lock()

	if s.batchDepth > 0 || s.pending.Empty() {
		s.mu.Unlock()
		return
	}

	changes := s.pending
	s.pending = ChangeSet{}
	s.selection = s.selection.copy()
	changes.Selection = s.selection.copy()
	changes.Viewport = s.viewport
	changes.Focus = s.focusedID

	listeners := make([]func(ChangeSet), 0, len(s.listeners))
	for _, listener := range s.listeners {
		listeners = append(listeners, listener.fn)
	}
	s.mu.Unlock()

	for _, listener := range listeners {
		if listener != nil {
			listener(changes)
		}
	}
}

// reportDangling reports an edge whose endpoints do not exist.
func (s *Store) reportDangling(edgeID string) {
	e, ok := s.Edge(edgeID)
	if !ok {
		return
	}
	if _, ok := s.Node(e.Source); ok {
		if _, ok := s.Node(e.Target); ok {
			return
		}
	}

	s.mu.RLock()
	listeners := make([]func(id, message string), 0, len(s.errorListeners))
	for _, listener := range s.errorListeners {
		listeners = append(listeners, listener.fn)
	}
	s.mu.RUnlock()

	message := fmt.Sprintf("edge %s refers to a node that does not exist", edgeID)
	for _, listener := range listeners {
		if listener != nil {
			listener(edgeID, message)
		}
	}
}

// notifySelectionChange tells the host that the selection changed.
func (s *Store) notifySelectionChange() {
	handler := s.opts.Events.OnSelectionChange
	if handler == nil {
		return
	}

	nodes := make([]Node, 0)
	edges := make([]Edge, 0)

	s.mu.RLock()
	for _, id := range s.selection.Nodes {
		if n, ok := s.nodes[id]; ok {
			nodes = append(nodes, *n)
		}
	}
	for _, id := range s.selection.Edges {
		if e, ok := s.edges[id]; ok {
			edges = append(edges, *e)
		}
	}
	s.mu.RUnlock()

	handler(nodes, edges)
}

// ── Helpers ─────────────────────────────────────────────────────────────────

func (s Selection) copy() Selection {
	return Selection{
		Nodes: append([]string(nil), s.Nodes...),
		Edges: append([]string(nil), s.Edges...),
	}
}

func remove(ids []string, id string) []string {
	for i, candidate := range ids {
		if candidate == id {
			return append(ids[:i], ids[i+1:]...)
		}
	}
	return ids
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// changeListener is a change-set subscriber.
type changeListener struct {
	id int
	fn func(ChangeSet)
}

// errorListener is an error subscriber.
type errorListener struct {
	id int
	fn func(id, message string)
}

// setSelectionLocked replaces the selection without publishing it. The caller
// must hold the lock and is responsible for publishing afterwards.
func (s *Store) setSelectionLocked(nodeIDs, edgeIDs []string) {
	nodes := make([]string, 0, len(nodeIDs))
	for _, id := range nodeIDs {
		if _, ok := s.nodes[id]; ok {
			nodes = append(nodes, id)
		}
	}
	edges := make([]string, 0, len(edgeIDs))
	for _, id := range edgeIDs {
		if _, ok := s.edges[id]; ok {
			edges = append(edges, id)
		}
	}

	s.selection = Selection{Nodes: nodes, Edges: edges}
	s.syncSelectionLocked()
	s.revision++
}

// setViewportLocked replaces the viewport without publishing it. The caller
// must hold the lock.
func (s *Store) setViewportLocked(v Viewport) {
	v.Zoom = clampFloat(v.Zoom, s.opts.Viewport.MinZoom, s.opts.Viewport.MaxZoom)
	s.viewport = v
	s.revision++
}

// addEdgeLocked adds an edge without publishing it. The caller must hold the
// lock.
func (s *Store) addEdgeLocked(e Edge) error {
	if e.ID == "" {
		e.ID = EdgeID(e)
	}
	if _, exists := s.edges[e.ID]; exists {
		return fmt.Errorf("%w: %s", ErrDuplicateID, e.ID)
	}

	candidate := e
	candidate.Selected = s.selection.HasEdge(e.ID)
	s.edges[e.ID] = &candidate
	s.edgeOrder = append(s.edgeOrder, e.ID)
	s.pending.EdgeChanges = append(s.pending.EdgeChanges, Change{Kind: ChangeAdd, ID: e.ID, Edge: &candidate})
	s.revision++
	return nil
}
