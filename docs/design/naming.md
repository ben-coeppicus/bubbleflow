# Naming conventions and the proposed API surface

**Status:** Agreed v1.0
**Scope:** every exported identifier in `model`, `engine`, `render`, `panels`
and `tea`.
**Depends on:** ADR-0011 (API shape), ADR-0001 (package layout), ADR-0019 (the
split of `core` into `model` and `engine`)

> **This document is the proposal, not the reference.** It was written when the
> model and the engine were one package called `core`. ADR-0019 split them.
> The identifiers below are the same; where a name appears, the package it
> lives in is given in the section headings. The live list is the godoc.

This document is the **naming proposal**. It fixes the conventions, then lists
every exported identifier the library will have, so that the whole surface can be
reviewed — and corrected — in one pass rather than discovered during
implementation.

---

## 1. The conventions

Seven rules. Everything in §3–§7 follows them.

### Rule 1 — Svelte Flow's domain vocabulary, Go's ergonomics

The *concepts* are Svelte Flow's: `Node`, `Edge`, `Handle`, `Viewport`,
`Selection`, `Position`, `Marker`. The *shape* of the API is Go's.

So: `Node.Position`, not `Node.Pos`. `SetViewport`, not `setViewport`.
`NewNode`, not `createNode`. `ID`, not `Id`.

Documentation written for Svelte Flow transfers. Code written in Go looks like Go.

### Rule 2 — Package name scopes the type

`model.Node`, not `model.FlowNode`. The package qualifier is already there; a
prefix is noise.

The exception is a *type* whose bare name would be ambiguous or would collide
with a field or method name — `Handle` (the struct) vs `HandleType` (the enum),
`Store` vs `Snapshot`.

### Rule 3 — Type-prefixed constants

A constant's name starts with the noun of its type, so the name alone tells you
its type when read in isolation.

```go
type Position int
const (
    PositionTop    Position = iota
    PositionRight
    PositionBottom
    PositionLeft
)

type HandleType int
const (
    HandleSource HandleType = iota
    HandleTarget
)

type SelectionMode int
const (
    SelectionFull SelectionMode = iota
    SelectionPartial
)
```

The rule drops a redundant suffix (`Type`, `Kind`, `Mode`) when the remaining
noun is unambiguous. `HandleMode` keeps its suffix because `HandleAuto` would
read as a handle *side*.

### Rule 4 — `ID`, and IDs are strings

`ID string` everywhere. Not `Id`, not `NodeID`. Go's convention is that initialisms
are all-caps and singular.

An id is always a `string`. There is no integer-id variant — the ids come from
the host, they are used in JSON, and they are opaque.

### Rule 5 — Accessors omit `Get`

`store.Viewport()`, not `store.GetViewport()`. Go's convention: `Get` is noise.

`Get` *is* used where the noun alone would read badly or clash — `GetZoom()`,
`GetNodesBounds()` — but never as a reflex.

### Rule 6 — Setters are `SetX`, mutators are verbs

```go
store.SetViewport(v)                    // replaces a value
store.SetSelection(nodes, edges)        // replaces a value
store.UpdateNode(id, fn)                // mutates in place
store.AddNode(n)                        // adds
store.RemoveNode(id)                    // removes
store.ZoomIn(opts)                      // acts
store.PanBy(dx, dy)                     // acts
```

`UpdateX` takes a `func(*T)` mutator rather than a replacement value, so a
caller cannot accidentally clobber a concurrent change.

### Rule 7 — No interface prefixes, no `Get`/`Set` on simple getters

Interfaces are named for what they do, not for being interfaces: `Layout`,
`NodeRenderer`, `EdgeRenderer`, `Panel`. Never `ILayout`.

Small value types get value receivers; the `Store` gets pointer receivers.

### Rule 8 — Errors are sentinels

```go
var (
    ErrNotFound    = errors.New("bubbleflow: not found")
    ErrDuplicateID = errors.New("bubbleflow: duplicate id")
    ErrInvalid     = errors.New("bubbleflow: invalid")
)
```

All prefixed `bubbleflow:` so they read well in logs. Callers use `errors.Is`.

### Rule 9 — Listeners can be removed

`OnChange` and `OnError` return an `unsubscribe` function:

```go
unsubscribe := store.OnChange(func(cs model.ChangeSet) { … })
defer unsubscribe()
```

A host that swaps views, tears down a panel or reloads a document needs to
detach a stale callback; a fire-and-forget listener cannot.

### Rule 10 — Batching is explicit

```go
store.Batch(func() {
    store.UpdateNode("a", …)
    store.UpdateNode("b", …)
})
```

Mutations inside a `Batch` produce **one** change set. Without it, a loop
updating a hundred nodes fires a hundred callbacks. The host controls the
granularity; the library never coalesces on a hidden timer.

---

## 2. Reserved and rejected names

| Rejected | Why |
| --- | --- |
| `model.FlowNode` | The package already scopes it (Rule 2). |
| `Node.Pos` | `Position` is the domain word (Rule 1). |
| `Edge.SourceHandle` | It holds an *identifier*, so `SourceHandleID` says so (Rule 4). |
| `store.GetViewport()` | `Get` is noise (Rule 5). |
| `ILayout`, `INodeRenderer` | Go does not prefix interfaces (Rule 7). |
| `Node.Id` | Go initialisms are all-caps (Rule 4). |
| `OnNodeClicked` | `OnXxx` matches Svelte Flow and reads as a hook (Rule 1). |
| `model.Top`, `model.Full` | Unqualified constants are ambiguous (Rule 3). |
| `SetDraggable(bool)` on a node | The tri-state pointer field is the API (REQ-MODEL-015). |
| `OnChange` with no unsubscribe | A host cannot detach a stale callback (Rule 9). |
| Automatic change coalescing | The host controls granularity (Rule 10). |

---

## 3. Packages `model` and `engine`

The engine. No Bubble Tea, no terminal, no rendering.

ADR-0019 split what used to be one package into two:

- **`model`** holds the values and the vocabulary: the geometry, the nodes and
  the edges, the key map, the events, the input types, and the rules that do
  not need a store (the draw order, the hidden nodes, the parent chain). It
  holds no state and reads no clock.
- **`engine`** holds the state: the store, the interaction machine, the
  options and the snapshot.

The sections below are in the order the proposal had them. The identifiers in
§3.1–§3.5, §3.8–§3.11, §3.13–§3.18 and §4 live in `model`; the identifiers in
§3.6, §3.7 and §3.12 live in `engine`.

### 3.1 Geometry primitives

```go
type Point struct{ X, Y float64 }
type Dimensions struct{ Width, Height float64 }
type Rect struct{ X, Y, Width, Height float64 }
type Origin struct{ X, Y float64 }
type Extent struct{ MinX, MinY, MaxX, MaxY float64 }
type Viewport struct{ X, Y, Zoom float64 }

func (v Viewport) Project(p Point) Point   // flow -> screen
func (v Viewport) Unproject(p Point) Point // screen -> flow
func (r Rect) Contains(p Point) bool
func (r Rect) Intersects(o Rect) bool
func (r Rect) Union(o Rect) Rect
func (r Rect) Center() Point
func (r Rect) Grow(d float64) Rect
func (r Rect) Inset(d float64) Rect
```

### 3.2 Enums

```go
type Position int
const ( PositionTop Position = iota; PositionRight; PositionBottom; PositionLeft )

type HandleType int
const ( HandleSource HandleType = iota; HandleTarget )

type HandleMode int
const ( HandleModeAuto HandleMode = iota; HandleModeSource; HandleModeTarget; HandleModeNone )

type MarkerType int
const ( MarkerNone MarkerType = iota; MarkerArrow; MarkerArrowClosed; MarkerCircle; MarkerSquare; MarkerDiamond )

type SelectionMode int
const ( SelectionFull SelectionMode = iota; SelectionPartial )

type ConnectionMode int
const ( ConnectionStrict ConnectionMode = iota; ConnectionLoose )

type PanScrollMode int
const ( PanScrollFree PanScrollMode = iota; PanScrollVertical; PanScrollHorizontal )

// GlyphSet is a set of glyphs used to draw the graph.
type GlyphSet int
const (
    // GlyphSetUnicode uses Unicode box-drawing characters. It is the default.
    GlyphSetUnicode GlyphSet = iota
    // GlyphSetASCII uses plain ASCII.
    GlyphSetASCII
    // GlyphSetNerdFont uses Nerd Font glyphs. It is opt-in, because a Nerd
    // Font cannot be detected at runtime.
    GlyphSetNerdFont
)
```

> **Note:** `GlyphSet` lives in `render`. It was in `core` while the options
> were all in one place; ADR-0019 moved the renderer-only options to the
> renderer, and `GlyphSet` is one of them.

`Position` and `HandleType` get a `String()` method returning `"top"`,
`"right"`, … and `"source"`, `"target"`. `PanelPosition` gets one too,
returning `"top-left"`, `"bottom-center"`, `"center"`, and so on.

### 3.3 The model

```go
type Node struct {
    ID       string
    Type     string   // registry key; "" == the default renderer
    Position Point
    Data     any

    Width, Height             float64
    InitialWidth, InitialHeight float64
    Measured                  *Dimensions

    SourcePosition Position
    TargetPosition Position
    HandleMode     HandleMode
    Handles        []Handle

    ParentID     string
    ExpandParent bool
    Extent       *Extent

    Hidden   bool
    Selected bool
    Dragging bool
    ZIndex   int

    Draggable, Selectable, Connectable, Deletable, Focusable *bool

    DragHandle string
    Origin     Origin
    Resizing   bool

    Style  lipgloss.Style
    Label  string
    Lines  []string
}

type Handle struct {
    ID         string
    Type       HandleType
    Side       Position
    Offset     float64
    Width      float64
    Height     float64
    Connectable *bool
}

type Edge struct {
    ID     string
    Type   string   // registry key; "" == the default renderer
    Source string
    Target string

    SourceHandleID *string
    TargetHandleID *string

    Label      string
    LabelStyle lipgloss.Style
    Style      lipgloss.Style

    Animated bool
    Hidden   bool
    Selected bool
    ZIndex   int

    Deletable, Selectable *bool

    MarkerStart, MarkerEnd *Marker
    InteractionWidth      float64

    Data any
}

type Marker struct {
    Type   MarkerType
    Color  color.Color
    Width  float64
    Height float64
}
```

### 3.4 Constructors

```go
func NewNode(id string, pos Point, label string) Node
func NewEdge(id, source, target string) Edge
func NewHandle(id string, t HandleType, side Position) Handle

func (n *Node) WithType(t string) *Node
func (n *Node) WithSize(w, h float64) *Node
func (n *Node) WithData(d any) *Node
func (n *Node) WithLabel(label string) *Node
func (n *Node) WithLines(lines ...string) *Node
func (n *Node) WithHandle(h Handle) *Node
func (n *Node) WithParent(id string) *Node
func (n *Node) WithExtent(e Extent) *Node

func (e *Edge) WithType(t string) *Edge
func (e *Edge) WithLabel(label string) *Edge
func (e *Edge) WithHandles(source, target string) *Edge
func (e *Edge) WithMarkerEnd(m Marker) *Edge
func (e *Edge) WithMarkerStart(m Marker) *Edge
func (e *Edge) WithAnimated(animated bool) *Edge
```

The `With*` methods mutate the receiver and return it, so they chain:

```go
n := model.NewNode("a", model.Point{}, "Build")
n.WithType("service").WithSize(30, 8)
```

> **Note:** the builders have pointer receivers, and `NewNode` returns a value,
> so `model.NewNode(...).WithType(...)` does not compile — the result of
> `NewNode` is not addressable. Assign it first, as above. This is the usual
> Go trade-off: a value-returning constructor that slots straight into
> `[]model.Node{...}`, at the cost of one extra line when you want to tweak it.

### 3.5 Node helpers

```go
func (n Node) Bounds() Rect                 // the box in flow space
func (n Node) AbsolutePosition() Point      // composed through the parent chain
func (n Node) Anchor() Point                // the node's origin point, in flow space
func (n Node) EffectiveSize() Dimensions    // declared, else measured, else default
func (n Node) EffectiveHandles() []Handle   // explicit, else derived
func (n Node) ContentLines() []string       // the label, then the body lines
func (n Node) IsDraggable(def bool) bool
func (n Node) IsSelectable(def bool) bool
func (n Node) IsConnectable(def bool) bool
func (n Node) IsDeletable(def bool) bool
func (n Node) IsFocusable(def bool) bool
```

`Bool(b bool) *bool` is provided so callers can build tri-state fields without
taking the address of a literal.

### 3.6 Store

```go
type Store struct{ /* … */ }

func NewStore(opts Options) (*Store, error)

// Collections
func (s *Store) Nodes() []Node
func (s *Store) Edges() []Edge
func (s *Store) Node(id string) (Node, bool)
func (s *Store) Edge(id string) (Edge, bool)
func (s *Store) SetNodes(nodes []Node) error
func (s *Store) SetEdges(edges []Edge) error
func (s *Store) AddNode(n Node) error
func (s *Store) UpdateNode(id string, fn func(*Node)) error
func (s *Store) RemoveNode(id string) error
func (s *Store) RemoveNodes(ids []string) error
func (s *Store) AddEdge(e Edge) error
func (s *Store) UpdateEdge(id string, fn func(*Edge)) error
func (s *Store) RemoveEdge(id string) error

// Selection and focus
func (s *Store) Selection() Selection
func (s *Store) SetSelection(nodeIDs, edgeIDs []string)
func (s *Store) AddSelectedNodes(ids ...string)
func (s *Store) AddSelectedEdges(ids ...string)
func (s *Store) UnselectNodesAndEdges(nodeIDs, edgeIDs []string)
func (s *Store) SelectAll()
func (s *Store) ClearSelection()
func (s *Store) FocusedID() string
func (s *Store) SetFocused(id string)

// Viewport
func (s *Store) Viewport() Viewport
func (s *Store) SetViewport(v Viewport)
func (s *Store) FitView(opts FitViewOptions) error
func (s *Store) FitBounds(bounds Rect, opts FitBoundsOptions) error
func (s *Store) SetCenter(x, y float64, opts SetCenterOptions) error
func (s *Store) ZoomIn(opts ZoomOptions)
func (s *Store) ZoomOut(opts ZoomOptions)
func (s *Store) ZoomTo(z float64, opts ZoomOptions)
func (s *Store) GetZoom() float64
func (s *Store) PanBy(dx, dy float64)

// Viewport animation
func (s *Store) Animation() (AnimationState, bool)
func (s *Store) AdvanceAnimation(dt time.Duration) bool
func (s *Store) CancelAnimation()

// Graph queries
func (s *Store) Incomers(nodeID string) []Node
func (s *Store) Outgoers(nodeID string) []Node
func (s *Store) ConnectedEdges(nodeID string) []Edge
func (s *Store) NodeBounds() Rect
func (s *Store) NodesInitialized() bool

// Subflows
func (s *Store) Children(id string) []string
func (s *Store) Descendants(id string) []string
func (s *Store) AbsolutePosition(id string) Point
func (s *Store) ApplyLayout(layout Layout) error

// Chrome
func (s *Store) ControlIDs() []string
func (s *Store) SetChromeFocus(id string)
func (s *Store) ChromeFocus() string
func (s *Store) ActivateControl(id string) bool
func (s *Store) SetInteractive(interactive bool)
func (s *Store) Interactive() bool

// Keys and time
func (s *Store) SetKeyHeld(key string, held bool)
func (s *Store) KeyHeld(key string) bool
func (s *Store) Tick(dt time.Duration) bool

// Input
func (s *Store) HandlePointer(ev PointerEvent) bool   // reports whether it was consumed
func (s *Store) HandleKey(ev KeyEvent) bool          // reports whether it was consumed

// Observation
func (s *Store) OnChange(fn func(ChangeSet)) func()   // returns an unsubscribe
func (s *Store) OnError(fn func(id, message string)) func()
func (s *Store) OnInit(fn func()) func()               // returns an unsubscribe
func (s *Store) NotifyInit()                           // fires OnInit once
func (s *Store) SetSize(width, height int)
func (s *Store) Snapshot() Snapshot
func (s *Store) Revision() uint64
func (s *Store) Gesture() Gesture
func (s *Store) ConnectionState() ConnectionState

// Batching — mutations inside Batch produce one change set
func (s *Store) Batch(fn func())

// Lifecycle
func (s *Store) Reset()
```

### 3.6a The resize corner

```go
// ResizeCorner is one of a node's four resize corners.
type ResizeCorner struct {
    X int // -1 for the left edge, 1 for the right edge
    Y int // -1 for the top edge, 1 for the bottom edge
}

var (
    ResizeTopLeft     = ResizeCorner{X: -1, Y: -1}
    ResizeTopRight    = ResizeCorner{X: 1, Y: -1}
    ResizeBottomLeft  = ResizeCorner{X: -1, Y: 1}
    ResizeBottomRight = ResizeCorner{X: 1, Y: 1}
)
```

### 3.7 Snapshot

```go
type Snapshot struct{ /* unexported */ }

func (s Snapshot) Nodes() []Node
func (s Snapshot) Edges() []Edge
func (s Snapshot) Node(id string) (Node, bool)
func (s Snapshot) Edge(id string) (Edge, bool)
func (s Snapshot) Selection() Selection
func (s Snapshot) FocusedID() string
func (s Snapshot) ChromeFocus() string
func (s Snapshot) Interactive() bool
func (s Snapshot) HoveredNodeID() string
func (s Snapshot) HoveredEdgeID() string
func (s Snapshot) Viewport() Viewport
func (s Snapshot) Size() (width, height int)
func (s Snapshot) Options() Options
func (s Snapshot) ConnectionState() ConnectionState
func (s Snapshot) SelectionRect() (Rect, bool)
func (s Snapshot) NodeBounds() Rect
func (s Snapshot) AbsolutePosition(id string) Point
```

### 3.8 Selection

```go
type Selection struct {
    Nodes []string
    Edges []string
}

func (s Selection) HasNode(id string) bool
func (s Selection) HasEdge(id string) bool
func (s Selection) Empty() bool
```

### 3.9 Changes

```go
type ChangeKind int
const (
    ChangeAdd ChangeKind = iota
    ChangeRemove
    ChangePosition
    ChangeDimensions
    ChangeSelect
    ChangeReplace
    ChangeUpdate
    ChangeData
)

type Change struct {
    Kind       ChangeKind
    ID         string
    Node       *Node
    Edge       *Edge
    Position   *Point
    Dimensions *Dimensions
    Selected   *bool
    Data       any
    Index      *int
}

type ChangeSet struct {
    NodeChanges []Change
    EdgeChanges []Change
    Selection   Selection
    Viewport    Viewport
    Focus       string
}
```

### 3.10 Input events

```go
type PointerKind int
const (
    PointerDown PointerKind = iota
    PointerUp
    PointerMove
    PointerWheel
    PointerDoubleClick
)

type MouseButton int
const (
    MouseLeft MouseButton = iota
    MouseMiddle
    MouseRight
)

type Modifiers uint8
const (
    ModShift Modifiers = 1 << iota
    ModAlt
    ModCtrl
    ModSuper
)

type PointerEvent struct {
    Kind   PointerKind
    Button MouseButton
    X, Y   float64
    Mods   Modifiers
    Count  int
    Time   time.Time
}

type KeyEvent struct {
    Key  string
    Mods Modifiers
}
```

`KeyEvent.Key` uses Bubble Tea's canonical key names (`"ctrl+a"`,
`"shift+tab"`, `"+"`, `"esc"`), so a `KeyMap` is portable across adapters.

### 3.11 Gesture and connection state

```go
type GestureKind int
const (
    GestureNone GestureKind = iota
    GestureDragNodes
    GesturePan
    GestureSelect
    GestureConnect
    GestureReconnect
    GestureResize
)

type Gesture struct {
    Kind  GestureKind
    Nodes []string   // the nodes being dragged
}

type ConnectionState struct {
    InProgress bool
    From       Point
    FromHandle Handle
    FromNode   Node
    FromPos    Position
    To         Point
    ToHandle   *Handle
    ToNode     *Node
    ToPos      *Position
    IsValid    *bool
    Pointer    Point
}
```

### 3.12 Options

```go
type Options struct {
    Viewport    ViewportOptions
    Nodes       NodeOptions
    Edges       EdgeOptions
    Interaction InteractionOptions
    Chrome      ChromeOptions
    Rendering   RenderingOptions
    Events      EventHandlers
}

type ViewportOptions struct {
    MinZoom, MaxZoom  float64
    InitialViewport   Viewport
    TranslateExtent   *Extent
    SnapGrid          *Point
    NodeOrigin        Origin
    TextZoomThreshold float64
    ZoomStep          float64
    WheelZoomStep     float64
}

type NodeOptions struct {
    Draggable, Connectable, Focusable bool
    DefaultWidth, DefaultHeight       float64
    HandleMode                        HandleMode
}

type EdgeOptions struct {
    Default            Edge
    InteractionWidth   float64
    DefaultMarkerColor *color.Color
}

type InteractionOptions struct {
    ElementsSelectable bool
    PanOnDrag          bool
    SelectionOnDrag    bool
    SelectionMode      SelectionMode
    ConnectionMode     ConnectionMode
    ConnectionRadius   float64
    AutoPanOnConnect   bool
    AutoPanOnNodeDrag  bool
    AutoPanOnSelection bool
    AutoPanMargin      float64
    AutoPanSpeed       float64
    ZoomOnScroll       bool
    PanOnScroll        bool
    PanOnScrollMode    PanScrollMode
    ZoomOnDoubleClick  bool
    NodeDragThreshold  float64
    PaneDragThreshold  float64
    ClickConnect       bool
    EnableMouse        bool
    KeyMap             KeyMap
}

type ChromeOptions struct {
    Background   BackgroundOptions
    Controls     ControlsOptions
    Panels       PanelsOptions
    ShowToolbars bool
}

type BackgroundOptions struct {
    Variant BackgroundVariant
    Gap     int
    Size    int
    Color   *color.Color
}

type BackgroundVariant int
const (
    BackgroundNone BackgroundVariant = iota
    BackgroundDots
    BackgroundLines
    BackgroundCross
)

type ControlsOptions struct {
    Enabled    bool
    Position   PanelPosition
    Vertical   bool
    ShowZoom   bool
    ShowFitView bool
    ShowLock   bool
}

type PanelsOptions struct {
    EnableHelp      bool
    EnableInspector bool
    EnablePalette   bool
}

type PanelPosition int
const (
    PanelTopLeft PanelPosition = iota
    PanelTopCenter
    PanelTopRight
    PanelBottomLeft
    PanelBottomCenter
    PanelBottomRight
    PanelCenterLeft
    PanelCenterRight
)

type RenderingOptions struct {
    GlyphSet                  GlyphSet
    OnlyRenderVisibleElements bool
    ElevateNodesOnSelect      bool
    ElevateEdgesOnSelect      bool
    ZIndexMode                ZIndexMode
    BudgetedModeThreshold     int
}
```

### 3.13 Events

```go
type EventHandlers struct {
    OnInit  func()
    OnError func(id, message string)

    OnNodeClick        func(node Node, ev PointerEvent)
    OnNodeDoubleClick  func(node Node, ev PointerEvent)
    OnNodeDragStart    func(node Node, ev PointerEvent)
    OnNodeDrag         func(node Node, ev PointerEvent)
    OnNodeDragStop     func(node Node, ev PointerEvent)
    OnNodePointerEnter func(node Node, ev PointerEvent)
    OnNodePointerLeave func(node Node, ev PointerEvent)

    OnEdgeClick        func(edge Edge, ev PointerEvent)
    OnEdgePointerEnter func(edge Edge, ev PointerEvent)
    OnEdgePointerLeave func(edge Edge, ev PointerEvent)

    OnConnectStart func(node Node, handle Handle, ev PointerEvent)
    OnBeforeConnect func(conn Connection) (Connection, bool)
    OnConnect       func(conn Connection)
    OnConnectEnd    func(state ConnectionState)

    OnReconnectStart func(edge Edge, ev PointerEvent)
    OnBeforeReconnect func(edge Edge, conn Connection) (Connection, bool)
    OnReconnect       func(edge Edge, conn Connection)
    OnReconnectEnd    func(edge Edge, ev PointerEvent)

    OnSelectionChange func(nodes []Node, edges []Edge)
    OnSelectionDragStart func(ev PointerEvent)
    OnSelectionDrag      func(ev PointerEvent)
    OnSelectionDragStop  func(ev PointerEvent)

    OnPaneClick     func(ev PointerEvent)
    OnSecondaryClick func(target SecondaryTarget, ev PointerEvent)

    OnMoveStart func(v Viewport)
    OnMove      func(v Viewport)
    OnMoveEnd   func(v Viewport)

    OnBeforeDelete func(nodes []Node, edges []Edge) (bool, []Node, []Edge)
    OnDelete       func(nodes []Node, edges []Edge)

    IsValidConnection func(conn Connection) bool
}

type Connection struct {
    Source         string
    Target         string
    SourceHandleID *string
    TargetHandleID *string
}

type SecondaryTarget struct {
    Kind SecondaryTargetKind
    Node Node
    Edge Edge
}

type SecondaryTargetKind int
const (
    SecondaryTargetPane SecondaryTargetKind = iota
    SecondaryTargetNode
    SecondaryTargetEdge
)
```

### 3.14 Key map

```go
type KeyMap struct {
    Delete         []string
    SelectAll      []string
    MultiSelect    []string
    SelectionBox   []string
    PanActivation  []string
    ZoomActivation []string
    MoveUp         []string
    MoveDown       []string
    MoveLeft       []string
    MoveRight      []string
    MoveStep       float64
    MoveStepLarge  float64
    FocusNext      []string
    FocusPrev      []string
    ChromeFocus    []string
    Confirm        []string
    ToggleSelect   []string
    Connect        []string
    Reconnect      []string
    Resize         []string
    ZoomIn         []string
    ZoomOut        []string
    ZoomReset      []string
    FitView        []string
    FocusSelection []string
    Cancel         []string
    Quit           []string
}

func DefaultKeyMap() KeyMap
```

### 3.15 Viewport options

```go
type Padding struct {
    Fraction float64
    Absolute float64
}

type FitViewOptions struct {
    Padding            Padding
    Nodes              []string
    IncludeHiddenNodes bool
    MinZoom            float64
    MaxZoom            float64
    Duration           int
    Ease               func(float64) float64
}

type FitBoundsOptions struct {
    Padding  Padding
    Duration int
    Ease     func(float64) float64
}

type SetCenterOptions struct {
    Zoom     float64
    Duration int
    Ease     func(float64) float64
}

type ZoomOptions struct {
    Duration int
    Ease     func(float64) float64
}
```

### 3.15a The viewport animation

```go
type AnimationState struct {
    From     Viewport
    To       Viewport
    Duration time.Duration
    Elapsed  time.Duration
    Ease     func(float64) float64
    Active   bool
}

func (a AnimationState) Progress() float64
func (a AnimationState) Easing() func(float64) float64

func DefaultEase(t float64) float64

func InterpolateViewport(from, to Viewport, progress float64, ease func(float64) float64) Viewport
```

> **Note:** the animation is timed and eased, and the host drives the clock
> (ADR-0018). The engine holds the state; `AdvanceAnimation` moves it on.

> **Note:** the zoom operations take `ZoomOptions`, not `ViewportOptions` —
> the latter is the viewport *configuration* group inside `Options`, and the
> two would otherwise collide.

### 3.16 Geometry utilities

```go
func GetNodesBounds(nodes []Node) Rect
func GetViewportForBounds(bounds Rect, width, height, minZoom, maxZoom float64, padding Padding) Viewport
func GetIncomers(nodeID string, edges []Edge) []Edge
func GetOutgoers(nodeID string, edges []Edge) []Edge
func GetConnectedEdges(nodeID string, edges []Edge) []Edge
func AddEdge(edge Edge, edges []Edge) ([]Edge, bool)
func Bool(b bool) *bool
```

### 3.17 Layout

```go
type Layout interface {
    Layout(nodes []Node, edges []Edge) ([]Node, error)
}

type LayoutFunc func(nodes []Node, edges []Edge) ([]Node, error)

func (s *Store) ApplyLayout(layout Layout) error
```

### 3.17a The built-in types

```go
const (
    NodeTypeDefault = "default"
    NodeTypeInput   = "input"
    NodeTypeOutput  = "output"
    GroupType       = "group"
)

func IsBuiltInNodeType(nodeType string) bool
func IsBuiltInEdgeType(edgeType string) bool
```

### 3.17b Layout

```go
type Layout interface {
    Layout(nodes []Node, edges []Edge) ([]Node, error)
}

type LayoutFunc func(nodes []Node, edges []Edge) ([]Node, error)

func (f LayoutFunc) Layout(nodes []Node, edges []Edge) ([]Node, error)
```

### 3.18 Errors

```go
var (
    ErrNotFound    = errors.New("bubbleflow: not found")
    ErrDuplicateID = errors.New("bubbleflow: duplicate id")
    ErrInvalid     = errors.New("bubbleflow: invalid")
)
```

---

## 4. Edge path geometry

Edge geometry is part of `model`, not a separate package: the engine needs it
to hit-test edges against their paths, and a separate package would have to
import `model`, which `model` could not then import back.

It is a port of `@xyflow/system`'s edge maths.

```go
package model

type Path struct {
    Points   []Point
    LabelPos Point
    Source   Point
    Target   Point
}

type PathParams struct {
    SourceX, SourceY float64
    TargetX, TargetY float64
    SourcePosition   Position
    TargetPosition   Position
    Curvature        float64
    BorderRadius     float64
    Offset           float64
    StepPosition     float64
}

func BezierPath(p PathParams) Path
func StraightPath(p PathParams) Path
func StepPath(p PathParams) Path
func SmoothStepPath(p PathParams) Path
func EdgePath(edgeType string, p PathParams) Path
func EdgeCenter(p Path) Point
```

> **Note:** `StepPath` and `SmoothStepPath` produce the same underlying path;
> they differ only in the corner radius, which is a rendering concern. In a cell
> grid a sharp corner is a `┌` glyph and a rounded one is a diagonal.

> **Note:** `EdgePath` is the single dispatch from an edge's `Type` to its
> geometry. The renderer and the hit-tester both go through it, so the path
> that is drawn is always the path that is hit-tested. The built-in types are
> `""`/`"default"` (orthogonal), `"straight"`, `"smoothstep"` and `"bezier"`;
> an unregistered type falls back to the default.

The built-in edge type names are constants, so that a caller does not have to
spell them:

```go
const (
    EdgeTypeDefault    = "default"    // orthogonal, sharp corners
    EdgeTypeBezier     = "bezier"
    EdgeTypeStraight   = "straight"
    EdgeTypeStep       = "step"       // orthogonal, sharp corners
    EdgeTypeSmoothStep = "smoothstep"
)
```

---

## 5. Package `render`

```go
package render

type Renderer struct{ /* … */ }

type Options struct {
    Theme    Theme
    GlyphSet GlyphSet

    // Panels are the blocks of content drawn on top of the graph.
    Panels []PanelContent

    // Toolbars produces the node and edge toolbars drawn on top of the
    // graph. It is nil when there are none.
    Toolbars ToolbarProvider

    // Warn receives the warnings about unregistered node and edge types.
    // It is nil by default.
    Warn func(format string, args ...any)
}

func New(opts Options) *Renderer
func (r *Renderer) RegisterNodeType(name string, fn NodeRenderer)
func (r *Renderer) RegisterEdgeType(name string, fn EdgeRenderer)
func (r *Renderer) RegisterBrailleEdgeType(name string, fn EdgeRenderer)
func (r *Renderer) DescribeNodeType(nodeType, name, description string)
func (r *Renderer) NodeTypes() []string
func (r *Renderer) EdgeTypes() []string
func (r *Renderer) NodeTypeInfo(nodeType string) (name, description string)
func (r *Renderer) SetPanels(panels []PanelContent)
func (r *Renderer) Panels() []PanelContent
func (r *Renderer) Render(snapshot engine.Snapshot, w, h int) *Frame

// RenderFrame draws a snapshot at a given dash phase.
//
// The phase shifts the dash pattern of an animated edge along its path, so
// drawing the same snapshot at successive phases is what makes the animation
// move. Render is RenderFrame with a phase of zero.
func (r *Renderer) RenderFrame(snapshot engine.Snapshot, w, h int, phase int) *Frame

// SetToolbars replaces the provider of the toolbars the renderer draws.
func (r *Renderer) SetToolbars(provider ToolbarProvider)

// Toolbar is a block of content anchored to an element.
type Toolbar struct {
    ID     string
    NodeID string
    EdgeID string
    Lines  []string
}

// ToolbarProvider produces the toolbars for a snapshot.
//
// A host that wants toolbars supplies one; the renderer draws whatever it
// returns.
type ToolbarProvider func(snapshot engine.Snapshot) []Toolbar

// Frame is the result of a render pass.
type Frame struct{ /* … */ }

func (f *Frame) String() string
func (f *Frame) Width() int
func (f *Frame) Height() int
func (f *Frame) CellAt(x, y int) rune
func (f *Frame) Canvas() *lipgloss.Canvas

// ChromeHit returns the id of the chrome element under a screen position.
func (f *Frame) ChromeHit(x, y int) (string, bool)

// Node rendering
type NodeRenderer func(ctx NodeRenderContext) NodeRenderResult

// NodeRenderResult is what a node renderer produces.
type NodeRenderResult struct {
    Lines   []string
    Size    *model.Dimensions
    NoFrame bool
}

type NodeRenderContext struct {
    Node  model.Node
    Rect  model.Rect
    Theme Theme
}

// Edge rendering
type EdgeRenderer func(ctx EdgeRenderContext) EdgeGeometry

type EdgeRenderContext struct {
    Edge  model.Edge
    Path  model.Path
    Theme Theme
}

type EdgeGeometry struct {
    Points   []model.Point
    LabelPos model.Point
}

// Theme
type Theme struct {
    Background        lipgloss.Style
    Node              lipgloss.Style
    NodeSelected      lipgloss.Style
    NodeFocused       lipgloss.Style
    NodeTitle         lipgloss.Style
    NodeBody          lipgloss.Style
    NodePadding       int
    NodeTypes         map[string]NodeTheme
    Edge              lipgloss.Style
    EdgeSelected      lipgloss.Style
    EdgeLabel         lipgloss.Style
    EdgeLabelBackground lipgloss.Style
    Focus             lipgloss.Style
    Handle            lipgloss.Style
    HandleTarget      lipgloss.Style
    ConnectionLine    lipgloss.Style
    ConnectionValid   lipgloss.Style
    ConnectionInvalid lipgloss.Style
    SelectionRect     lipgloss.Style
    Controls          lipgloss.Style
    Panel             lipgloss.Style
    Toolbar           lipgloss.Style
}

type NodeTheme struct {
    Style  lipgloss.Style
    Border lipgloss.Border
    Title  lipgloss.Style
    Body   lipgloss.Style
}

func DefaultDarkTheme() Theme
func DefaultLightTheme() Theme

// StaticPanel is a panel with fixed content.
type StaticPanel struct{ /* … */ }

func NewStaticPanel(id string, position model.PanelPosition, lines []string) *StaticPanel

// The Braille edge renderer draws its edges with dots rather than with
// box-drawing glyphs.
func NewBrailleEdgeRenderer() EdgeRenderer
func NewBrailleEdgeRendererOfType(edgeType string) EdgeRenderer
```

> **Note:** `GlyphSet` lives in `render`. It was in `core` while the options
> were all in one place; ADR-0019 moved the renderer-only options to the
> renderer, and `GlyphSet` is one of them.

---

## 6. Package `panels`

The standard chrome panels: the key-binding help bar, the node inspector and the
node palette.

```go
package panels

type Panel interface {
    ID() string
    Position() model.PanelPosition
    Lines(snapshot engine.Snapshot) []string
}

func NewHelpBar(opts HelpOptions) Panel
func NewInspector(opts InspectorOptions) Panel
func NewPalette(opts PaletteOptions) Panel

type HelpOptions struct {
    KeyMap model.KeyMap
    Width  int
}

type InspectorOptions struct {
    Fields []Field
}

type Field struct {
    Label string
    Value func(n model.Node) string
}

type PaletteOptions struct {
    Types []PaletteEntry
}

type PaletteEntry struct {
    Type        string
    Label       string
    Description string
}
```

> **Note:** a panel is *content*, not drawing. The renderer draws it, which
> keeps this package free of drawing code and free of a dependency on the
> renderer. A host supplies its own panels by implementing `render.PanelContent`,
> which `panels.Panel` satisfies.

---

## 7. Package `tea`

The Bubble Tea adapter.

```go
package tea

type Options struct {
    // Store is the graph the flow shows. It is required.
    Store *engine.Store

    // Renderer draws the graph. When it is nil a renderer with the dark
    // theme is used.
    Renderer *render.Renderer

    // Title is set as the terminal's window title.
    Title string

    // DisableAltScreen keeps the flow in the normal screen buffer.
    DisableAltScreen bool

    // Panels are the blocks of content drawn on top of the graph. When it is
    // nil the standard panels are used, as enabled by the store's options.
    // A host panel at the same position as a standard one replaces it.
    Panels []render.PanelContent

    // OnChromeClick is called when a pointer event lands on a piece of
    // chrome: a panel, a toolbar or a control. It reports whether it
    // handled the event.
    OnChromeClick func(id string, ev model.PointerEvent) bool

    // OnToolbarClick is called when a pointer event lands on a toolbar.
    OnToolbarClick func(id string, ev model.PointerEvent) bool
}

type Model struct{ /* … */ }

func New(opts Options) (*Model, error)
func MustNew(opts Options) *Model
func (m *Model) Init() tea.Cmd
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd)
func (m *Model) View() tea.View
func (m *Model) Handle(msg tea.Msg) (handled bool, cmd tea.Cmd)
func (m *Model) Store() *engine.Store

// Suspending the flow, for a host that runs a modal interaction of its own.
func (m *Model) Suspend()
func (m *Model) Resume()
func (m *Model) SetEnabled(enabled bool)
func (m *Model) Enabled() bool
```

> **Note:** the model implements `tea.Model`, so it can be given straight to
> `tea.NewProgram`. A host that embeds the flow in a larger program calls
> `Handle` instead of `Update`, and keeps the messages the flow did not
> consume.

---

## 8. Names that changed from Svelte Flow

| Svelte Flow | bubbleflow | Why |
| --- | --- | --- |
| `Node.measured` | `Node.Measured` | Same meaning, exported. |
| `Edge.sourceHandle` | `Edge.SourceHandleID` | It holds an id. |
| `Edge.targetHandle` | `Edge.TargetHandleID` | It holds an id. |
| `Handle.id` / `NodeHandle.id` | `Handle.ID` | Go initialisms. |
| `Node.id` | `Node.ID` | Go initialisms. |
| `Edge.id` | `Edge.ID` | Go initialisms. |
| `onNodesChange` | `Store.OnChange(func(ChangeSet))` | One stream, not two. |
| `onEdgesChange` | *(same)* | Merged. |
| `onNodeClick` | `Events.OnNodeClick` | Grouped under `Events`. |
| `onflowerror` | `Events.OnError` | Go naming. |
| `oninit` | `Events.OnInit` | Go naming. |
| `isValidConnection` | `Events.IsValidConnection` | Grouped. |
| `onBeforeDelete` | `Events.OnBeforeDelete` | Go naming. |
| `useSvelteFlow()` | `*engine.Store` methods | Go has no hooks. |
| `fitViewOptions.padding` (`"5%"`) | `model.Padding{Fraction: 0.05}` | Typed. |
| `nodeOrigin` | `ViewportOptions.NodeOrigin` | Grouped. |
| `snapGrid` | `ViewportOptions.SnapGrid` | Grouped. |
| `minZoom` / `maxZoom` | `ViewportOptions.MinZoom` / `MaxZoom` | Grouped. |
| `panOnDrag` | `InteractionOptions.PanOnDrag` | Grouped. |
| `selectionMode` | `InteractionOptions.SelectionMode` | Grouped. |
| `connectionMode` | `InteractionOptions.ConnectionMode` | Grouped. |
| `deleteKey` / `selectionKey` / … | `model.KeyMap` | One struct. |
| `onMove` / `onMoveStart` / `onMoveEnd` | `Events.OnMove` / `OnMoveStart` / `OnMoveEnd` | Grouped. |

---

## 9. What this document does not settle

Nothing. Every open question has been answered:

| Question | Resolution |
| --- | --- |
| Q-22 — implicit handle modes | `Node.HandleMode` — `HandleModeAuto`, `HandleModeSource`, `HandleModeTarget`, `HandleModeNone` |
| Q-26 — node content model | `Node.Label` + `Node.Lines` + a type-keyed renderer registry |
| Q-24 — hosting Bubbles components | The panel renders the component's `View()` to a string and composites it as a layer |
| Q-13 — undo/redo | Left to the host; the change stream is the substrate |
| Q-14 — content regions | Node-level `DragHandle` content tokens |
| — | change batching | Explicit `Store.Batch(func())` |
| — | listener removal | `OnChange`/`OnError` return an unsubscribe function |

---

## 10. Revision log

| Version | Date | Change |
| --- | --- | --- |
| v0.1 | 2026-11-30 | Initial naming proposal. Conventions confirmed: `core` package, subpackages only, plain type names, `OnXxx` callbacks, `SourceHandleID`, type-prefixed constants, hybrid parity. |
| v0.2 | 2026-11-30 | All open questions resolved: `HandleMode`, `Label`+`Lines`, Bubbles hosting, undo/redo left to the host, `DragHandle` tokens, explicit `Batch`, unsubscribe functions. Rules 9 and 10 added. |
| v0.3 | 2026-11-30 | The edge path geometry moved into `core` (the engine needs it to hit-test edges), and the `render` section was rewritten to match the implementation. `Theme.NodePadding` added. |
| v0.4 | 2026-11-30 | Added the `panels` and `tea` sections, and `render.NodeRenderResult` for custom node renderers. |
| v0.5 | 2026-12-02 | `core` split into `model` and `engine` (ADR-0019). The renderer-only options — the background, the glyph set, the culling, the text threshold — moved to `render.Options`; the z-index mode was removed. The identifiers are unchanged; only the package they live in moved. |
