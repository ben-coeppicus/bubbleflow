package engine

import (
	"fmt"
	"reflect"
	"slices"
	"sync"
	"time"

	"github.com/ben-coeppicus/bubbleflow/model"
)

// Store owns a graph and everything about it: the nodes, the edges, the
// selection, the keyboard focus, the viewport and the gesture in progress.
//
// The store is safe for concurrent use. A host may mutate the graph from a
// background goroutine while the interface thread reads it (REQ-STORE-005).
//
// Mutations are applied through the store's methods and are published as a
// [ChangeSet] to any subscriber. The host never has to apply them.
type Store struct {
	mu sync.RWMutex

	opts Options

	nodes     map[string]*model.Node
	nodeOrder []string

	edges     map[string]*model.Edge
	edgeOrder []string

	selection model.Selection
	focusedID string

	// chromeFocus is the id of the focused chrome element, if any. It is
	// the chrome's own focus, separate from the element focus.
	chromeFocus string

	// interactive reports whether pointer gestures may change the graph.
	interactive bool

	viewport model.Viewport
	width    int
	height   int

	state       interactionState
	hoverNodeID string
	hoverEdgeID string

	// pointer is the pointer's last position, in screen cells, and
	// pointerMods the modifiers it was held with. The auto-pan needs them
	// to know which way to pan.
	pointer     model.Point
	pointerMods model.Modifiers

	// heldKeys are the keys the user is holding.
	heldKeys map[string]bool

	// quitRequested records that the user asked the program to end. The
	// engine does not end anything: it says that the request was made
	// (REQ-KEYS-014).
	quitRequested bool

	// edgePaths caches the flow-space path of every edge, and edgePathRev
	// is the revision it was computed at. A change to the graph throws the
	// cache away (REQ-QUAL-014).
	edgePaths   map[string]model.Path
	edgePathRev uint64

	// keyboard is the keyboard-driven gesture in progress, if any.
	keyboard keyboardMode

	listeners      []changeListener
	errorListeners []errorListener
	initListener   func()

	// events holds the callbacks that are queued while the lock is held and
	// run once it is released. A host handler may call back into the store,
	// so it must never run under the lock (REQ-EVENT-004).
	events []func()

	revision uint64

	nextListenerID int

	// batchDepth counts nested Batch calls. While it is greater than zero,
	// changes accumulate instead of being published.
	batchDepth int
	pending    model.ChangeSet

	// pendingViewport says that the viewport changed since the last publish.
	// A viewport-only change carries no node or edge changes, so the change
	// set would otherwise look empty (REQ-STORE-030).
	pendingViewport bool

	// animation is the viewport animation in progress, if any. The engine
	// holds its state but does not run a clock: the host advances it
	// (REQ-VIEW-060, REQ-VIEW-063).
	animation model.AnimationState

	// animationDriving says that the viewport is being changed by the
	// animation itself, so that the change does not cancel it.
	animationDriving bool
}

// NewStore returns a store configured with the given options.
//
// The zero Options means "the defaults", so `engine.NewStore(engine.Options{})`
// is a usable store (REQ-STORE-001).
//
// The options are then validated: a zoom range with MinZoom above MaxZoom is
// rejected, as is a zoom step that is not greater than 1.
func NewStore(opts Options) (*Store, error) {
	opts = opts.withDefaults()

	if opts.Viewport.MinZoom > opts.Viewport.MaxZoom {
		return nil, fmt.Errorf("%w: MinZoom %v is above MaxZoom %v",
			model.ErrInvalid, opts.Viewport.MinZoom, opts.Viewport.MaxZoom)
	}
	if opts.Viewport.ZoomStep <= 1 {
		return nil, fmt.Errorf("%w: ZoomStep must be greater than 1, got %v",
			model.ErrInvalid, opts.Viewport.ZoomStep)
	}
	if opts.Viewport.WheelZoomStep <= 1 {
		return nil, fmt.Errorf("%w: WheelZoomStep must be greater than 1, got %v",
			model.ErrInvalid, opts.Viewport.WheelZoomStep)
	}
	if err := model.CheckKeyMap(opts.Interaction.KeyMap); err != nil {
		return nil, err
	}

	viewport := opts.Viewport.InitialViewport
	if viewport.Zoom == 0 {
		viewport.Zoom = 1
	}
	viewport.Zoom = model.Clamp(viewport.Zoom, opts.Viewport.MinZoom, opts.Viewport.MaxZoom)

	store := &Store{
		opts:        opts,
		nodes:       map[string]*model.Node{},
		edges:       map[string]*model.Edge{},
		viewport:    viewport,
		interactive: true,
	}

	// Zooming wins over panning when both are on, so the host is told
	// once (REQ-VIEW-041).
	if opts.Interaction.ZoomOnScroll && opts.Interaction.PanOnScroll {
		store.warn("bubbleflow: both ZoomOnScroll and PanOnScroll are on; the wheel zooms")
	}

	return store, nil
}

// warn reports a configuration problem, once.
//
// The warning hook is opt-in: a store with no hook says nothing
// (REQ-VIEW-041).
func (s *Store) warn(message string) {
	if s.opts.Warn == nil {
		return
	}
	s.opts.Warn(message)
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
//
// The copy is deep: the host cannot reach into the store through the value
// it was given (REQ-STORE-002).
func (s *Store) Nodes() []model.Node {
	s.mu.RLock()
	defer s.mu.RUnlock()

	nodes := make([]model.Node, 0, len(s.nodeOrder))
	for _, id := range s.nodeOrder {
		if n, ok := s.nodes[id]; ok {
			nodes = append(nodes, n.Clone())
		}
	}
	return nodes
}

// Edges returns a copy of the edge collection, in insertion order.
//
// The copy is deep: the host cannot reach into the store through the value
// it was given (REQ-STORE-002).
func (s *Store) Edges() []model.Edge {
	s.mu.RLock()
	defer s.mu.RUnlock()

	edges := make([]model.Edge, 0, len(s.edgeOrder))
	for _, id := range s.edgeOrder {
		if e, ok := s.edges[id]; ok {
			edges = append(edges, e.Clone())
		}
	}
	return edges
}

// Node returns the node with the given id.
//
// The copy is deep: the host cannot reach into the store through the value
// it was given (REQ-STORE-002).
func (s *Store) Node(id string) (model.Node, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	n, ok := s.nodes[id]
	if !ok {
		return model.Node{}, false
	}
	return n.Clone(), true
}

// Edge returns the edge with the given id.
//
// The copy is deep: the host cannot reach into the store through the value
// it was given (REQ-STORE-002).
func (s *Store) Edge(id string) (model.Edge, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	e, ok := s.edges[id]
	if !ok {
		return model.Edge{}, false
	}
	return e.Clone(), true
}

// Selection returns the current selection.
func (s *Store) Selection() model.Selection {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.selection.Copy()
}

// FocusedID returns the id of the element that has keyboard focus.
func (s *Store) FocusedID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.focusedID
}

// Viewport returns the current viewport.
//
// The returned value is a copy; mutating it does not affect the store
// (REQ-VIEW-005).
func (s *Store) Viewport() model.Viewport {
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
func (s *Store) Gesture() model.Gesture {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.gesture
}

// ConnectionState returns the connection in progress, if any.
func (s *Store) ConnectionState() model.ConnectionState {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// A pending click connection is a connection in progress: the preview
	// follows the pointer until the second click completes it
	// (REQ-INPUT-067).
	if s.state.clickConnectSet && !s.state.connection.InProgress {
		state := s.state.clickConnect
		state.Pointer = s.pointer
		state.To = s.pointer
		return state.Clone()
	}

	return s.state.connection.Clone()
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
func (s *Store) OnChange(fn func(model.ChangeSet)) func() {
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
//
// It is fired exactly once, after the first successful render, so that a host
// can measure or fit the graph from it (REQ-STORE-061, REQ-EVENT-010).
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
//
// The callback is cleared first, so it fires exactly once (REQ-STORE-061).
func (s *Store) NotifyInit() {
	s.mu.Lock()
	fn := s.initListener
	s.initListener = nil
	handler := s.opts.Events.OnInit
	s.mu.Unlock()

	if fn != nil {
		fn()
	}
	if handler != nil {
		handler()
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
			s.finish()
		}
	}()

	fn()
}

// SetNodes replaces the node collection.
//
// The relative order of nodes that already existed is preserved. Nodes that
// disappeared are reported as removals and new ones as additions.
//
// A node whose `ParentID` would create a cycle is rejected: the whole set is
// left unchanged (REQ-SUB-003).
func (s *Store) SetNodes(nodes []model.Node) error {
	var reports []func()

	err := func() error {
		s.mu.Lock()

		// The lock is released by a defer, so that a panic cannot leave the
		// store locked forever (REQ-STORE-050).
		defer s.mu.Unlock()

		seen := make(map[string]bool, len(nodes))
		for _, n := range nodes {
			if n.ID == "" {
				return fmt.Errorf("%w: a node must have an id", model.ErrInvalid)
			}
			if seen[n.ID] {
				return fmt.Errorf("%w: %s", model.ErrDuplicateID, n.ID)
			}
			seen[n.ID] = true
		}

		next := make(map[string]*model.Node, len(nodes))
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
			if slices.Contains(order, n.ID) {
				continue
			}
			order = append(order, n.ID)
		}

		// The candidates, so that the parent chain can be validated against
		// the set that is about to exist rather than the one that does.
		candidates := make(map[string]*model.Node, len(nodes))
		for _, n := range nodes {
			if err := model.ValidateNode(n); err != nil {
				return err
			}
			candidate := n
			candidate.Unresolve()
			candidates[n.ID] = &candidate
		}
		if err := model.ValidateParents(candidates); err != nil {
			return err
		}

		// Removals.
		for _, id := range s.nodeOrder {
			if seen[id] {
				continue
			}
			s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{Kind: model.ChangeRemove, ID: id})
			s.deleteNodeLocked(id)
		}

		// Additions and updates.
		for _, n := range nodes {
			candidate := *candidates[n.ID]
			if existing, ok := s.nodes[n.ID]; ok {
				candidate.Measured = existing.Measured
				before := *existing
				if model.SameContent(before, candidate) {
					continue
				}
				s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{Kind: model.ChangeReplace, ID: n.ID, Node: &candidate})
			} else {
				s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{Kind: model.ChangeAdd, ID: n.ID, Node: &candidate})
			}
			next[n.ID] = &candidate
		}

		s.nodes = next
		s.nodeOrder = order

		// The revision only moves when something actually changed
		// (REQ-STORE-006).
		if len(s.pending.NodeChanges) > 0 {
			s.revision++
		}

		// A node that asks to be selected joins the selection (REQ-MODEL-016).
		s.adoptSelectedLocked(nodes)

		s.sizeGroupsLocked()
		s.resolveAbsoluteLocked()

		// The reports are fired once the lock is released.
		reports = s.reportUnknownParentsLocked()

		return nil
	}()
	if err != nil {
		return err
	}

	s.runReports(reports)
	s.finish()
	return nil
}

// runReports fires the error reports collected under the lock.
//
// They run outside it, so that a handler may call back into the store
// (REQ-STORE-004).
func (s *Store) runReports(reports []func()) {
	for _, report := range reports {
		if report != nil {
			report()
		}
	}
}

// adoptSelectedEdgesLocked adds the edges that ask to be selected to the
// selection.
//
// An edge that is not selected keeps the store's decision: the selection is
// the store's, and an edge's `Selected` field only ever adds to it
// (REQ-MODEL-032).
//
// The caller holds the lock.
func (s *Store) adoptSelectedEdgesLocked(edges []model.Edge) {
	changed := false
	for _, e := range edges {
		if !e.Selected {
			continue
		}
		if s.selection.HasEdge(e.ID) {
			continue
		}
		s.selection.Edges = append(s.selection.Edges, e.ID)
		changed = true
	}
	if changed {
		s.selection.Edges = sortedUnique(s.selection.Edges)
		s.syncSelectionLocked()
	}
}

// adoptSelectedLocked adds the nodes that ask to be selected to the selection.
//
// A node that is not selected keeps the store's decision: the selection is
// the store's, and a node's `Selected` field only ever adds to it.
func (s *Store) adoptSelectedLocked(nodes []model.Node) {
	changed := false
	for _, n := range nodes {
		if !n.Selected {
			continue
		}
		if s.selection.HasNode(n.ID) {
			continue
		}
		s.selection.Nodes = append(s.selection.Nodes, n.ID)
		changed = true
	}
	if changed {
		s.selection.Nodes = sortedUnique(s.selection.Nodes)
		s.syncSelectionLocked()
	}
}

// reportUnknownParentsLocked collects the nodes whose parent does not exist.
//
// A node whose parent is missing is treated as a root (REQ-MODEL-022); the
// error is reported so that the host can fix the graph.
//
// The reports are *collected* here and fired later, outside the lock: a
// handler may call back into the store, and calling it under the write lock
// would deadlock (REQ-STORE-004).
//
// The caller holds the lock.
func (s *Store) reportUnknownParentsLocked() []func() {
	var missing []string
	for _, id := range s.nodeOrder {
		node, ok := s.nodes[id]
		if !ok || node.ParentID == "" {
			continue
		}
		if _, ok := s.nodes[node.ParentID]; !ok {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return nil
	}

	listeners := make([]func(id, message string), 0, len(s.errorListeners))
	for _, listener := range s.errorListeners {
		listeners = append(listeners, listener.fn)
	}
	if handler := s.opts.Events.OnError; handler != nil {
		listeners = append(listeners, handler)
	}

	reports := make([]func(), 0, len(missing))
	for _, id := range missing {
		node := s.nodes[id]
		message := fmt.Sprintf("node %s names a parent that does not exist: %s", id, node.ParentID)
		reports = append(reports, func() {
			for _, listener := range listeners {
				if listener != nil {
					listener(id, message)
				}
			}
		})
	}

	return reports
}

// SetEdges replaces the edge collection.
//
// An edge whose endpoints do not exist is *dangling*: it is kept, but it is
// not rendered, and it is reported through the error channel
// (REQ-MODEL-030).
func (s *Store) SetEdges(edges []model.Edge) error {
	err := func() error {
		s.mu.Lock()
		defer s.mu.Unlock()

		seen := make(map[string]bool, len(edges))
		for _, e := range edges {
			if e.ID == "" {
				return fmt.Errorf("%w: an edge must have an id", model.ErrInvalid)
			}
			if seen[e.ID] {
				return fmt.Errorf("%w: %s", model.ErrDuplicateID, e.ID)
			}
			seen[e.ID] = true
		}

		next := make(map[string]*model.Edge, len(edges))
		order := make([]string, 0, len(edges))

		for _, id := range s.edgeOrder {
			if seen[id] {
				order = append(order, id)
			}
		}
		for _, e := range edges {
			if slices.Contains(order, e.ID) {
				continue
			}
			order = append(order, e.ID)
		}

		for _, id := range s.edgeOrder {
			if seen[id] {
				continue
			}
			s.pending.EdgeChanges = append(s.pending.EdgeChanges, model.Change{Kind: model.ChangeRemove, ID: id})
			delete(s.edges, id)
			s.forgetEdgeLocked(id)
		}

		for _, e := range edges {
			candidate := e
			if existing, ok := s.edges[e.ID]; ok {
				if reflect.DeepEqual(*existing, candidate) {
					next[e.ID] = existing
					continue
				}
				s.pending.EdgeChanges = append(s.pending.EdgeChanges, model.Change{Kind: model.ChangeReplace, ID: e.ID, Edge: &candidate})
			} else {
				s.pending.EdgeChanges = append(s.pending.EdgeChanges, model.Change{Kind: model.ChangeAdd, ID: e.ID, Edge: &candidate})
			}
			next[e.ID] = &candidate
		}

		s.edges = next
		s.edgeOrder = order

		// The revision only moves when something actually changed
		// (REQ-STORE-006).
		if len(s.pending.EdgeChanges) > 0 {
			s.revision++
		}

		// An edge that asks to be selected joins the selection
		// (REQ-MODEL-032).
		s.adoptSelectedEdgesLocked(edges)

		return nil
	}()
	if err != nil {
		return err
	}

	s.finish()

	// An edge whose endpoints do not exist is dangling, and is reported.
	for _, e := range edges {
		s.reportDangling(e.ID)
	}
	return nil
}

// AddNode adds a node to the graph.
//
// A node whose `ParentID` would create a cycle in the parent chain is
// rejected (REQ-SUB-003).
//
// It is one of the store's incremental mutations: the graph changes by one
// node at a time, and each change is published on its own (REQ-STORE-012).
func (s *Store) AddNode(n model.Node) error {
	var reports []func()

	err := func() error {
		s.mu.Lock()
		defer s.mu.Unlock()

		if n.ID == "" {
			return fmt.Errorf("%w: a node must have an id", model.ErrInvalid)
		}
		if _, exists := s.nodes[n.ID]; exists {
			return fmt.Errorf("%w: %s", model.ErrDuplicateID, n.ID)
		}

		if err := model.ValidateNode(n); err != nil {
			return err
		}

		candidate := n

		candidates := map[string]*model.Node{n.ID: &candidate}
		for id, node := range s.nodes {
			candidates[id] = node
		}
		if err := model.ValidateParents(candidates); err != nil {
			return err
		}

		s.nodes[n.ID] = &candidate
		s.nodeOrder = append(s.nodeOrder, n.ID)
		s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{Kind: model.ChangeAdd, ID: n.ID, Node: &candidate})
		s.revision++

		// A node that asks to be selected joins the selection
		// (REQ-MODEL-016).
		if candidate.Selected {
			s.selection.Nodes = append(s.selection.Nodes, n.ID)
			s.selection.Nodes = sortedUnique(s.selection.Nodes)
			s.syncSelectionLocked()
		}
		candidate.Selected = s.selection.HasNode(n.ID)

		s.sizeGroupsLocked()
		s.resolveAbsoluteLocked()
		reports = s.reportUnknownParentsLocked()

		return nil
	}()
	if err != nil {
		return err
	}

	s.runReports(reports)
	s.finish()
	return nil
}

// UpdateNode applies fn to the node with the given id.
//
// fn runs while the store's lock is held, so it may read the current state. It
// must not retain the pointer it is given.
//
// It is one of the store's incremental mutations (REQ-STORE-012).
//
// A change of `ParentID` that would create a cycle is rejected, and the node
// is left as it was (REQ-SUB-003).
func (s *Store) UpdateNode(id string, fn func(*model.Node)) error {
	var reports []func()

	err := func() error {
		s.mu.Lock()
		defer s.mu.Unlock()

		n, ok := s.nodes[id]
		if !ok {
			return fmt.Errorf("%w: node %s", model.ErrNotFound, id)
		}

		before := *n
		fn(n)
		after := *n

		if err := model.ValidateNode(after); err != nil {
			*n = before
			return err
		}

		if before.ParentID != after.ParentID {
			candidates := map[string]*model.Node{id: &after}
			for otherID, node := range s.nodes {
				if otherID == id {
					continue
				}
				candidates[otherID] = node
			}
			if err := model.ValidateParents(candidates); err != nil {
				// The node is put back: a rejected mutation changes
				// nothing (REQ-MODEL-040).
				*n = before
				return err
			}
		}

		// A node that asks to be selected joins the selection
		// (REQ-STORE-021).
		if after.Selected && !s.selection.HasNode(id) {
			s.selection.Nodes = append(s.selection.Nodes, id)
			s.selection.Nodes = sortedUnique(s.selection.Nodes)
		}

		// The selection is the store's: it wins over the node's own flag.
		after.Selected = s.selection.HasNode(id)

		if reflect.DeepEqual(before, after) {
			s.syncSelectionLocked()
			return nil
		}

		s.nodes[id] = &after
		s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{Kind: model.ChangeUpdate, ID: id, Node: &after})
		s.revision++

		s.sizeGroupsLocked()
		s.resolveAbsoluteLocked()
		reports = s.reportUnknownParentsLocked()

		return nil
	}()
	if err != nil {
		return err
	}

	s.runReports(reports)
	s.finish()
	return nil
}

// RemoveNode removes a node, its descendants and every edge that touches them.
//
// Removing a group removes its whole subtree (REQ-SUB-033).
//
// It is one of the store's incremental mutations (REQ-STORE-012).
func (s *Store) RemoveNode(id string) error {
	s.mu.Lock()

	if _, ok := s.nodes[id]; !ok {
		s.mu.Unlock()
		return fmt.Errorf("%w: node %s", model.ErrNotFound, id)
	}

	s.removeNodeLocked(id)
	s.revision++
	s.sizeGroupsLocked()
	s.resolveAbsoluteLocked()
	s.mu.Unlock()

	s.finish()
	return nil
}

// RemoveNodes removes several nodes, their descendants and their edges.
//
// It is one of the store's incremental mutations (REQ-STORE-012).
func (s *Store) RemoveNodes(ids []string) error {
	s.mu.Lock()

	for _, id := range ids {
		if _, ok := s.nodes[id]; !ok {
			s.mu.Unlock()
			return fmt.Errorf("%w: node %s", model.ErrNotFound, id)
		}
	}
	for _, id := range ids {
		s.removeNodeLocked(id)
	}
	s.revision++
	s.sizeGroupsLocked()
	s.resolveAbsoluteLocked()
	s.mu.Unlock()

	s.finish()
	return nil
}

// AddEdge adds an edge to the graph.
//
// The edge's endpoints must exist; if they do not, the edge is still added
// but is reported as dangling.
//
// It is one of the store's incremental mutations (REQ-STORE-012).
//
// An edge with no id is given one, derived from its endpoints. A collision
// gets a counter appended, so that the same edge can be added twice
// (REQ-STORE-015).
func (s *Store) AddEdge(e model.Edge) error {
	err := func() error {
		s.mu.Lock()
		defer s.mu.Unlock()

		if e.ID == "" {
			e.ID = s.uniqueEdgeIDLocked(e)
		}
		if _, exists := s.edges[e.ID]; exists {
			return fmt.Errorf("%w: %s", model.ErrDuplicateID, e.ID)
		}

		candidate := e
		s.edges[e.ID] = &candidate
		s.edgeOrder = append(s.edgeOrder, e.ID)
		s.pending.EdgeChanges = append(s.pending.EdgeChanges, model.Change{Kind: model.ChangeAdd, ID: e.ID, Edge: &candidate})
		s.revision++

		// An edge that asks to be selected joins the selection
		// (REQ-MODEL-032).
		if candidate.Selected && !s.selection.HasEdge(e.ID) {
			s.selection.Edges = append(s.selection.Edges, e.ID)
			s.selection.Edges = sortedUnique(s.selection.Edges)
		}
		candidate.Selected = s.selection.HasEdge(e.ID)

		return nil
	}()
	if err != nil {
		return err
	}

	s.finish()
	s.reportDangling(e.ID)
	return nil
}

// uniqueEdgeIDLocked returns an id for an edge that has none.
//
// The id is derived from the endpoints, so it is stable for a given pair. A
// collision gets a counter appended, so that adding the same edge twice
// produces two distinct edges (REQ-STORE-015).
//
// The caller must hold the lock.
func (s *Store) uniqueEdgeIDLocked(e model.Edge) string {
	base := model.EdgeID(e)
	if _, exists := s.edges[base]; !exists {
		return base
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s#%d", base, i)
		if _, exists := s.edges[candidate]; !exists {
			return candidate
		}
	}
}

// UpdateEdge applies fn to the edge with the given id.
//
// It is one of the store's incremental mutations (REQ-STORE-012).
func (s *Store) UpdateEdge(id string, fn func(*model.Edge)) error {
	err := func() error {
		s.mu.Lock()
		defer s.mu.Unlock()

		e, ok := s.edges[id]
		if !ok {
			return fmt.Errorf("%w: edge %s", model.ErrNotFound, id)
		}

		before := *e
		fn(e)
		after := *e

		// An edge that asks to be selected joins the selection
		// (REQ-STORE-021).
		if after.Selected && !s.selection.HasEdge(id) {
			s.selection.Edges = append(s.selection.Edges, id)
			s.selection.Edges = sortedUnique(s.selection.Edges)
		}

		// The selection is the store's: it wins over the edge's own flag.
		after.Selected = s.selection.HasEdge(id)

		if reflect.DeepEqual(before, after) {
			s.syncSelectionLocked()
			return nil
		}

		s.edges[id] = &after
		s.pending.EdgeChanges = append(s.pending.EdgeChanges, model.Change{Kind: model.ChangeUpdate, ID: id, Edge: &after})
		s.revision++

		return nil
	}()
	if err != nil {
		return err
	}

	s.finish()
	return nil
}

// RemoveEdge removes an edge from the graph.
//
// It is one of the store's incremental mutations (REQ-STORE-012).
func (s *Store) RemoveEdge(id string) error {
	err := func() error {
		s.mu.Lock()
		defer s.mu.Unlock()

		if _, ok := s.edges[id]; !ok {
			return fmt.Errorf("%w: edge %s", model.ErrNotFound, id)
		}

		delete(s.edges, id)
		s.edgeOrder = remove(s.edgeOrder, id)
		s.pending.EdgeChanges = append(s.pending.EdgeChanges, model.Change{Kind: model.ChangeRemove, ID: id})
		s.revision++

		// The edge is gone, so it must not stay in the selection or hold
		// the focus (REQ-MODEL-040, REQ-STORE-023).
		s.forgetEdgeLocked(id)

		return nil
	}()
	if err != nil {
		return err
	}

	s.finish()
	return nil
}

// forgetEdgeLocked removes an edge's id from the selection and clears the
// focus if it was on that edge.
//
// The caller must hold the lock.
func (s *Store) forgetEdgeLocked(id string) {
	if s.selection.HasEdge(id) {
		s.selection.Edges = remove(s.selection.Edges, id)
	}
	if s.focusedID == id {
		s.focusedID = ""
	}
}

// removeNodeLocked removes a node, its descendants, its edges and its
// selection state. The caller must hold the lock.
//
// Removing a group removes its whole subtree: leaving the children behind
// would orphan them (REQ-SUB-033).
func (s *Store) removeNodeLocked(id string) {
	// The descendants go first, so that the graph is never observed with a
	// child whose parent has gone.
	for _, descendant := range s.descendantsLocked(id) {
		s.removeOneNodeLocked(descendant)
	}
	s.removeOneNodeLocked(id)
}

// removeOneNodeLocked removes a single node, its edges and its selection
// state, and reports the edges that were removed with it.
//
// The caller must hold the lock.
func (s *Store) removeOneNodeLocked(id string) []model.Edge {
	removed := make([]model.Edge, 0)

	delete(s.nodes, id)
	s.nodeOrder = remove(s.nodeOrder, id)
	s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{Kind: model.ChangeRemove, ID: id})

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
		s.pending.EdgeChanges = append(s.pending.EdgeChanges, model.Change{Kind: model.ChangeRemove, ID: edgeID})
		// The edge is gone, so it must not stay in the selection or hold
		// the focus (REQ-MODEL-040).
		s.forgetEdgeLocked(edgeID)
		removed = append(removed, *e)
	}

	if s.selection.HasNode(id) {
		s.selection.Nodes = remove(s.selection.Nodes, id)
	}
	if s.focusedID == id {
		s.focusedID = ""
	}

	return removed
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
//
// The selection is a pair of id sets — the node ids and the edge ids — and
// both are replaced (REQ-STORE-020).
func (s *Store) SetSelection(nodeIDs, edgeIDs []string) {
	s.mu.Lock()

	s.setSelectionLocked(nodeIDs, edgeIDs)
	s.mu.Unlock()

	s.finish()
	s.runEvents()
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

// AddSelectedNodes adds the given nodes to the selection, keeping the ones
// that are already selected (REQ-STORE-022).
func (s *Store) AddSelectedNodes(ids ...string) {
	s.mu.Lock()

	nodeIDs := append(s.selection.Nodes, ids...)
	s.setSelectionLocked(nodeIDs, s.selection.Edges)
	s.mu.Unlock()

	s.finish()
	s.runEvents()
}

// AddSelectedEdges adds the given edges to the selection, keeping the ones
// that are already selected (REQ-STORE-022).
func (s *Store) AddSelectedEdges(ids ...string) {
	s.mu.Lock()

	edgeIDs := append(s.selection.Edges, ids...)
	s.setSelectionLocked(s.selection.Nodes, edgeIDs)
	s.mu.Unlock()

	s.finish()
	s.runEvents()
}

// UnselectNodesAndEdges removes the given nodes and edges from the selection
// (REQ-STORE-022).
//
// Ids that are not in the selection are ignored.
func (s *Store) UnselectNodesAndEdges(nodeIDs, edgeIDs []string) {
	s.mu.Lock()

	nodes := make([]string, 0, len(s.selection.Nodes))
	for _, id := range s.selection.Nodes {
		if !slices.Contains(nodeIDs, id) {
			nodes = append(nodes, id)
		}
	}
	edges := make([]string, 0, len(s.selection.Edges))
	for _, id := range s.selection.Edges {
		if !slices.Contains(edgeIDs, id) {
			edges = append(edges, id)
		}
	}

	s.setSelectionLocked(nodes, edges)
	s.mu.Unlock()

	s.finish()
	s.runEvents()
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

	s.finish()
}

// syncSelectionLocked mirrors the selection onto the elements. The caller must
// hold the lock.
func (s *Store) syncSelectionLocked() {
	for id, n := range s.nodes {
		selected := s.selection.HasNode(id)
		if n.Selected != selected {
			n.Selected = selected
			s.pending.NodeChanges = append(s.pending.NodeChanges, model.Change{
				Kind:     model.ChangeSelect,
				ID:       id,
				Selected: &selected,
			})
		}
	}
	for id, e := range s.edges {
		selected := s.selection.HasEdge(id)
		if e.Selected != selected {
			e.Selected = selected
			s.pending.EdgeChanges = append(s.pending.EdgeChanges, model.Change{
				Kind:     model.ChangeSelect,
				ID:       id,
				Selected: &selected,
			})
		}
	}
}

// ── Viewport ───────────────────────────────────────────────────────────────

// SetViewport replaces the viewport, clamping the zoom.
//
// The zoom is clamped into the configured limits, and a viewport that is
// already the current one is a no-op (REQ-VIEW-003, REQ-VIEW-004).
func (s *Store) SetViewport(v model.Viewport) {
	s.mu.Lock()

	v.Zoom = model.Clamp(v.Zoom, s.opts.Viewport.MinZoom, s.opts.Viewport.MaxZoom)
	if v == s.viewport {
		s.mu.Unlock()
		return
	}

	s.setViewportLocked(v)
	s.mu.Unlock()

	s.finish()
}

// SetSize tells the store how large the canvas is, in cells.
func (s *Store) SetSize(width, height int) {
	s.mu.Lock()
	s.width, s.height = width, height
	s.mu.Unlock()
}

// GetZoom returns the current zoom.
//
// It matches Viewport().Zoom (REQ-VIEW-015).
func (s *Store) GetZoom() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.viewport.Zoom
}

// PanBy translates the viewport.
//
// The delta is in flow space, and the pan never changes the zoom
// (REQ-VIEW-030, REQ-VIEW-032).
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

	s.setViewportLocked(v)
	s.mu.Unlock()

	s.finish()
}

// ZoomIn multiplies the zoom by the zoom step, anchored at the viewport
// centre.
//
// The step is multiplicative, and the anchor keeps the flow point under the
// anchor where it was (REQ-VIEW-011, REQ-VIEW-010, REQ-VIEW-013).
func (s *Store) ZoomIn(opts ZoomOptions) {
	s.mu.Lock()
	s.zoomAtLocked(s.opts.Viewport.ZoomStep, s.anchorPointLocked())
	s.mu.Unlock()

	s.finish()
}

// ZoomOut divides the zoom by the zoom step, anchored at the viewport centre.
//
// It is the reciprocal of the zoom-in step, and it re-anchors the same way
// (REQ-VIEW-011, REQ-VIEW-010, REQ-VIEW-013).
func (s *Store) ZoomOut(opts ZoomOptions) {
	s.mu.Lock()
	s.zoomAtLocked(1/s.opts.Viewport.ZoomStep, s.anchorPointLocked())
	s.mu.Unlock()

	s.finish()
}

// ZoomTo sets the zoom, anchored at the viewport centre.
//
// The zoom is clamped into the configured limits, and the anchor is kept
// where it was (REQ-VIEW-012, REQ-VIEW-010).
func (s *Store) ZoomTo(zoom float64, opts ZoomOptions) {
	s.mu.Lock()
	s.zoomToLocked(zoom, s.anchorPointLocked())
	s.mu.Unlock()

	s.finish()
}

// zoomToLocked sets the zoom without publishing. The caller holds the lock.
func (s *Store) zoomToLocked(zoom float64, anchor model.Point) {
	current := s.viewport.Zoom
	if current == 0 {
		return
	}
	s.zoomAtLocked(zoom/current, anchor)
}

// anchorPointLocked returns the screen point a zoom is anchored at: the
// viewport centre, or the pointer when a gesture is in progress.
func (s *Store) anchorPointLocked() model.Point {
	if s.state.connection.InProgress {
		return s.state.connection.Pointer
	}
	return model.Point{X: float64(s.width) / 2, Y: float64(s.height) / 2}
}

// applyTranslateExtentLocked clamps the viewport to the translate extent.
//
// The visible rect must *intersect* the extent; it is not required to be
// contained within it (REQ-VIEW-031). So panning far to the right stops with
// the viewport's left edge at the extent's right edge, rather than pulling
// the whole viewport back inside.
//
// When the extent is smaller than the canvas, the extent wins: it is centred,
// so the whole of it stays visible even though the content around it may not
// fill the viewport.
//
// The caller must hold the lock.
func (s *Store) applyTranslateExtentLocked(v *model.Viewport) {
	extent := s.opts.Viewport.TranslateExtent
	if extent == nil {
		return
	}
	if s.width <= 0 || s.height <= 0 {
		return
	}

	// The viewport's visible rect in flow space.
	visibleWidth := float64(s.width) / v.Zoom
	visibleHeight := float64(s.height) / v.Zoom
	left := -v.X / v.Zoom
	top := -v.Y / v.Zoom

	left = clampToExtent(left, visibleWidth, extent.MinX, extent.MaxX)
	top = clampToExtent(top, visibleHeight, extent.MinY, extent.MaxY)

	v.X = -left * v.Zoom
	v.Y = -top * v.Zoom
}

// clampToExtent clamps the start of a visible span so that it intersects the
// extent.
//
// When the extent is at least as large as the span, the start is kept inside
// the extent. When the extent is smaller, the span is centred on it, so that
// the whole of the extent stays visible.
func clampToExtent(start, span, min, max float64) float64 {
	extentSize := max - min
	if extentSize <= span {
		// The extent is smaller than the viewport: centre it.
		return min - (span-extentSize)/2
	}
	return model.Clamp(start, min, max)
}

// FitView frames the graph in the canvas.
//
// A nil Nodes list frames everything; an empty but non-nil list frames nothing.
// The computed viewport frames the content, and centres it when it is smaller
// than the canvas (REQ-VIEW-020, REQ-VIEW-023, REQ-VIEW-025).
func (s *Store) FitView(opts FitViewOptions) error {
	s.mu.Lock()
	err := s.fitViewLocked(opts)
	s.mu.Unlock()

	s.finish()
	return err
}

// fitViewLocked frames the graph without publishing. The caller holds the
// lock.
func (s *Store) fitViewLocked(opts FitViewOptions) error {
	if s.width <= 0 || s.height <= 0 {
		return fmt.Errorf("%w: the canvas has no size", model.ErrInvalid)
	}

	// An empty but non-nil list fits nothing.
	if opts.Nodes != nil && len(opts.Nodes) == 0 {
		return nil
	}

	nodes := s.nodesForFit(opts.Nodes, opts.IncludeHiddenNodes)
	bounds := s.boundsOf(nodes, opts.Nodes, opts.IncludeHiddenNodes)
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

	v := model.GetViewportForBounds(bounds, float64(s.width), float64(s.height), minZoom, maxZoom, s.fitPadding(opts.Padding))
	s.startAnimationLocked(v, time.Duration(opts.Duration)*time.Millisecond, opts.Ease)
	return nil
}

// fitPadding returns the padding to use for a fit.
//
// The zero value means the default margin (REQ-VIEW-022).
func (s *Store) fitPadding(padding model.Padding) model.Padding {
	if padding == (model.Padding{}) {
		return DefaultFitPadding
	}
	return padding
}

// FitBounds frames a rectangle of flow space in the canvas.
//
// The rectangle's screen projection lies within the canvas, allowing for the
// padding (REQ-VIEW-026).
func (s *Store) FitBounds(bounds model.Rect, opts FitBoundsOptions) error {
	s.mu.Lock()
	err := s.fitBoundsLocked(bounds, opts)
	s.mu.Unlock()

	s.finish()
	return err
}

// fitBoundsLocked frames a rectangle without publishing. The caller holds the
// lock.
func (s *Store) fitBoundsLocked(bounds model.Rect, opts FitBoundsOptions) error {
	if s.width <= 0 || s.height <= 0 {
		return fmt.Errorf("%w: the canvas has no size", model.ErrInvalid)
	}

	v := model.GetViewportForBounds(bounds, float64(s.width), float64(s.height),
		s.opts.Viewport.MinZoom, s.opts.Viewport.MaxZoom, s.fitPadding(opts.Padding))
	s.startAnimationLocked(v, time.Duration(opts.Duration)*time.Millisecond, opts.Ease)
	return nil
}

// SetCenter centres the viewport on a flow-space point.
//
// The point lands on the canvas centre, and the zoom is applied and clamped
// when the options ask for one (REQ-VIEW-027).
func (s *Store) SetCenter(x, y float64, opts SetCenterOptions) error {
	s.mu.Lock()
	err := s.setCenterLocked(x, y, opts)
	s.mu.Unlock()

	s.finish()
	return err
}

// setCenterLocked centres the viewport without publishing. The caller holds
// the lock.
func (s *Store) setCenterLocked(x, y float64, opts SetCenterOptions) error {
	if s.width <= 0 || s.height <= 0 {
		return fmt.Errorf("%w: the canvas has no size", model.ErrInvalid)
	}

	v := s.viewport
	if opts.Zoom > 0 {
		v.Zoom = model.Clamp(opts.Zoom, s.opts.Viewport.MinZoom, s.opts.Viewport.MaxZoom)
	}
	v.X = float64(s.width)/2 - x*v.Zoom
	v.Y = float64(s.height)/2 - y*v.Zoom
	s.startAnimationLocked(v, time.Duration(opts.Duration)*time.Millisecond, opts.Ease)
	return nil
}

// nodesLocked returns the nodes without taking the lock. The caller holds it.
func (s *Store) nodesLocked() []model.Node {
	nodes := make([]model.Node, 0, len(s.nodeOrder))
	for _, id := range s.nodeOrder {
		if n, ok := s.nodes[id]; ok {
			nodes = append(nodes, *n)
		}
	}
	return nodes
}

// nodesForFit returns the nodes a fit should consider.
func (s *Store) nodesForFit(ids []string, includeHidden bool) []model.Node {
	if ids == nil {
		return s.nodesLocked()
	}

	nodes := make([]model.Node, 0, len(ids))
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

// boundsOf returns the bounds of the given nodes and the edges between them.
//
// The bounds are the union of the nodes' boxes and the edges' *endpoints*,
// not their curves: an edge that bulges outside the bounds does not widen
// them, but an edge that ends outside every node box does (REQ-VIEW-021).
//
// An edge whose endpoints are hidden, and a dangling edge, are excluded.
//
// When ids is not nil, only the edges between the named nodes count
// (REQ-VIEW-023).
//
// The caller holds the lock.
func (s *Store) boundsOf(nodes []model.Node, ids []string, includeHidden bool) model.Rect {
	visible := make([]model.Node, 0, len(nodes))
	visibleIDs := make(map[string]bool, len(nodes))
	for _, n := range nodes {
		if n.Hidden && !includeHidden {
			continue
		}
		visible = append(visible, n)
		visibleIDs[n.ID] = true
	}

	bounds := model.GetNodesBounds(visible)

	for _, edgeID := range s.edgeOrder {
		edge, ok := s.edges[edgeID]
		if !ok || edge.Hidden {
			continue
		}
		// The edge's endpoints must both be visible, and must exist.
		source, ok := s.nodes[edge.Source]
		if !ok {
			continue
		}
		target, ok := s.nodes[edge.Target]
		if !ok {
			continue
		}
		if (source.Hidden && !includeHidden) || (target.Hidden && !includeHidden) {
			continue
		}
		// When a subset is being fitted, only the edges between the
		// subset's nodes count (REQ-VIEW-023).
		if ids != nil && !(visibleIDs[edge.Source] && visibleIDs[edge.Target]) {
			continue
		}

		for _, point := range s.edgeEndpointsLocked(*edge) {
			bounds = bounds.Union(model.Rect{
				X:      point.X,
				Y:      point.Y,
				Width:  1,
				Height: 1,
			})
		}
	}

	return bounds
}

// edgeEndpointsLocked returns the flow-space endpoints of an edge.
//
// The caller holds the lock.
func (s *Store) edgeEndpointsLocked(edge model.Edge) []model.Point {
	source, ok := s.nodes[edge.Source]
	if !ok {
		return nil
	}
	target, ok := s.nodes[edge.Target]
	if !ok {
		return nil
	}

	return []model.Point{
		s.handlePointLocked(*source, edge.SourceHandleID, model.HandleSource),
		s.handlePointLocked(*target, edge.TargetHandleID, model.HandleTarget),
	}
}

// NodeBounds returns the bounds of every node.
func (s *Store) NodeBounds() model.Rect {
	return model.GetNodesBounds(s.Nodes())
}

// ── Graph queries ───────────────────────────────────────────────────────────

// Incomers returns the nodes with edges into the given node.
func (s *Store) Incomers(nodeID string) []model.Node {
	return s.nodesByID(model.GetIncomers(nodeID, s.Edges()))
}

// Outgoers returns the nodes with edges out of the given node.
func (s *Store) Outgoers(nodeID string) []model.Node {
	return s.nodesByID(model.GetOutgoers(nodeID, s.Edges()))
}

// ConnectedEdges returns the edges that touch the given node.
func (s *Store) ConnectedEdges(nodeID string) []model.Edge {
	return model.GetConnectedEdges(nodeID, s.Edges())
}

func (s *Store) nodesByID(edges []model.Edge) []model.Node {
	nodes := make([]model.Node, 0, len(edges))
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

	s.nodes = map[string]*model.Node{}
	s.nodeOrder = nil
	s.edges = map[string]*model.Edge{}
	s.edgeOrder = nil
	s.selection = model.Selection{}
	s.focusedID = ""
	s.state.gesture = model.Gesture{}
	s.state.connection = model.ConnectionState{}
	s.hoverNodeID = ""
	s.hoverEdgeID = ""

	viewport := s.opts.Viewport.InitialViewport
	if viewport.Zoom == 0 {
		viewport.Zoom = 1
	}
	viewport.Zoom = model.Clamp(viewport.Zoom, s.opts.Viewport.MinZoom, s.opts.Viewport.MaxZoom)
	s.viewport = viewport

	s.revision++
	s.mu.Unlock()

	s.finish()
}

// Snapshot returns an immutable view of the store, for rendering.
func (s *Store) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	nodes := make([]model.Node, 0, len(s.nodeOrder))
	for _, id := range s.nodeOrder {
		if n, ok := s.nodes[id]; ok {
			nodes = append(nodes, n.Clone())
		}
	}
	edges := make([]model.Edge, 0, len(s.edgeOrder))
	for _, id := range s.edgeOrder {
		if e, ok := s.edges[id]; ok {
			edges = append(edges, e.Clone())
		}
	}

	return Snapshot{
		nodes:       nodes,
		edges:       edges,
		selection:   s.selection.Copy(),
		focusedID:   s.focusedID,
		chromeFocus: s.chromeFocus,
		interactive: s.interactive,
		hoverNodeID: s.hoverNodeID,
		hoverEdgeID: s.hoverEdgeID,
		viewport:    s.viewport,
		width:       s.width,
		height:      s.height,
		opts:        s.opts,
		connection:  s.state.connection.Clone(),
		selectRect:  s.state.selectRect,
	}
}

// ── Publishing ──────────────────────────────────────────────────────────────

// finish runs the queued callbacks and publishes the pending changes.
//
// The caller must not hold the lock: a queued callback is a host handler, and
// a handler may call back into the store.
func (s *Store) finish() {
	s.runEvents()
	s.publish()
}

// publish hands the pending changes to the listeners. It must be called with
// the lock released.
func (s *Store) publish() {
	s.mu.Lock()

	// A viewport-only change is still a change: the change set carries the
	// viewport, so a host that watches it must be told (REQ-STORE-030).
	if s.batchDepth > 0 || (s.pending.Empty() && !s.pendingViewport) {
		s.mu.Unlock()
		return
	}

	changes := s.pending
	s.pending = model.ChangeSet{}
	s.pendingViewport = false
	s.selection = s.selection.Copy()
	changes.Selection = s.selection.Copy()
	changes.Viewport = s.viewport
	changes.Focus = s.focusedID

	listeners := make([]func(model.ChangeSet), 0, len(s.listeners))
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

	message, dangling := s.danglingReasonLocked(e)
	if !dangling {
		return
	}

	s.mu.RLock()
	listeners := make([]func(id, message string), 0, len(s.errorListeners))
	for _, listener := range s.errorListeners {
		listeners = append(listeners, listener.fn)
	}
	if handler := s.opts.Events.OnError; handler != nil {
		listeners = append(listeners, handler)
	}
	s.mu.RUnlock()

	for _, listener := range listeners {
		if listener != nil {
			listener(edgeID, message)
		}
	}
}

// ── Helpers ─────────────────────────────────────────────────────────────────

// danglingReasonLocked says why an edge is dangling, if it is.
//
// An edge is dangling when one of its endpoints does not exist, or when it
// names a handle its endpoint does not have (REQ-MODEL-030).
//
// The caller holds the lock.
func (s *Store) danglingReasonLocked(e model.Edge) (string, bool) {
	source, ok := s.nodes[e.Source]
	if !ok {
		return fmt.Sprintf("edge %s refers to a node that does not exist", e.ID), true
	}

	target, ok := s.nodes[e.Target]
	if !ok {
		return fmt.Sprintf("edge %s refers to a node that does not exist", e.ID), true
	}

	if e.SourceHandleID != nil {
		if _, ok := source.FindHandle(*e.SourceHandleID, model.HandleSource); !ok {
			return fmt.Sprintf("edge %s names a handle that %s does not have",
				e.ID, e.Source), true
		}
	}

	if e.TargetHandleID != nil {
		if _, ok := target.FindHandle(*e.TargetHandleID, model.HandleTarget); !ok {
			return fmt.Sprintf("edge %s names a handle that %s does not have",
				e.ID, e.Target), true
		}
	}

	return "", false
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

// sortedUnique returns the ids sorted, with the duplicates removed.
func sortedUnique(ids []string) []string {
	if len(ids) == 0 {
		return ids
	}

	seen := make(map[string]bool, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	sortStrings(out)
	return out
}

// changeListener is a change-set subscriber.
type changeListener struct {
	id int
	fn func(model.ChangeSet)
}

// errorListener is an error subscriber.
type errorListener struct {
	id int
	fn func(id, message string)
}

// setSelectionLocked replaces the selection without publishing it. The caller
// must hold the lock and is responsible for publishing afterwards.
//
// The selection-changed event is queued rather than called, so that a handler
// runs outside the lock and may call back into the store
// (REQ-EVENT-060).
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

	if equalStrings(s.selection.Nodes, nodes) && equalStrings(s.selection.Edges, edges) {
		return
	}

	s.selection = model.Selection{Nodes: nodes, Edges: edges}
	s.syncSelectionLocked()
	s.revision++
	s.queueSelectionChangeLocked()
}

// queueSelectionChangeLocked queues the selection-changed event.
//
// The caller must hold the lock.
func (s *Store) queueSelectionChangeLocked() {
	handler := s.opts.Events.OnSelectionChange
	if handler == nil {
		return
	}

	nodes := make([]model.Node, 0, len(s.selection.Nodes))
	edges := make([]model.Edge, 0, len(s.selection.Edges))
	for _, id := range s.selection.Nodes {
		if n, ok := s.nodes[id]; ok {
			nodes = append(nodes, n.Clone())
		}
	}
	for _, id := range s.selection.Edges {
		if e, ok := s.edges[id]; ok {
			edges = append(edges, e.Clone())
		}
	}

	s.queueEventLocked(func() {
		handler(nodes, edges)
	})
}

// setViewportLocked replaces the viewport without publishing it. The caller
// must hold the lock.
//
// Every effective viewport change is published in the change set and fires
// the moved event, so that a change is observable however it was made
// (REQ-STORE-031).
//
// A viewport change that the animation did not make cancels the animation:
// an animation that fights the user is worse than no animation
// (REQ-VIEW-062).
func (s *Store) setViewportLocked(v model.Viewport) {
	v.Zoom = model.Clamp(v.Zoom, s.opts.Viewport.MinZoom, s.opts.Viewport.MaxZoom)
	if v == s.viewport {
		return
	}
	if !s.animationDriving {
		s.cancelAnimationLocked()
	}
	s.viewport = v
	s.revision++
	s.pendingViewport = true
	s.queueMoveEventLocked(v)
}

// queueMoveEventLocked queues the viewport-moved event.
//
// A programmatic change fires the moved event on its own; a change inside a
// gesture fires it between the gesture's start and end events
// (REQ-EVENT-080).
//
// The caller must hold the lock.
func (s *Store) queueMoveEventLocked(v model.Viewport) {
	s.queueEventLocked(func() {
		if handler := s.opts.Events.OnMove; handler != nil {
			handler(v)
		}
	})
}

// beginMoveLocked marks the start of a viewport move.
//
// The caller must hold the lock.
func (s *Store) beginMoveLocked() {
	if s.state.moving {
		return
	}
	s.state.moving = true
	s.queueEventLocked(func() {
		if handler := s.opts.Events.OnMoveStart; handler != nil {
			handler(s.viewport)
		}
	})
}

// endMoveLocked marks the end of a viewport move.
//
// The caller must hold the lock.
func (s *Store) endMoveLocked(d *deferred) {
	if !s.state.moving {
		return
	}
	s.state.moving = false
	viewport := s.viewport
	d.add(func() {
		if handler := s.opts.Events.OnMoveEnd; handler != nil {
			handler(viewport)
		}
	})
}

// addEdgeLocked adds an edge without publishing it. The caller must hold the
// lock.
func (s *Store) addEdgeLocked(e model.Edge) error {
	if e.ID == "" {
		e.ID = model.EdgeID(e)
	}
	if _, exists := s.edges[e.ID]; exists {
		return fmt.Errorf("%w: %s", model.ErrDuplicateID, e.ID)
	}

	candidate := e
	candidate.Selected = s.selection.HasEdge(e.ID)
	s.edges[e.ID] = &candidate
	s.edgeOrder = append(s.edgeOrder, e.ID)
	s.pending.EdgeChanges = append(s.pending.EdgeChanges, model.Change{Kind: model.ChangeAdd, ID: e.ID, Edge: &candidate})
	s.revision++
	return nil
}
