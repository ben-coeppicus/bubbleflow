# 05 — API specification

**Status:** Agreed v1.0

> The **authoritative list of exported identifiers** is
> [`naming.md`](naming.md), which also records the conventions behind them.
> This document is the narrative guide: what the API is *for* and how to use it.
> Where the two disagree, `naming.md` wins.
>
> The corresponding decisions are recorded in
> [`../decisions/`](../decisions/README.md).

## 1. Package layout

```
github.com/ben-coeppicus/bubbleflow/model    — the graph model and its geometry
github.com/ben-coeppicus/bubbleflow/engine  — the store and the interaction machine
github.com/ben-coeppicus/bubbleflow/render  — cell-buffer rasteriser
github.com/ben-coeppicus/bubbleflow/panels  — the standard chrome panels
github.com/ben-coeppicus/bubbleflow/tea     — Bubble Tea adapter
```

See ADR-0001 and ADR-0019 for the rationale.

---

## 2. `model` — value types

```go
type Position uint8
const (
    PositionTop Position = iota
    PositionRight
    PositionBottom
    PositionLeft
)

type HandleType uint8
const (
    HandleSource HandleType = iota
    HandleTarget
)

type MarkerType uint8
const (
    MarkerNone MarkerType = iota
    MarkerArrow
    MarkerArrowClosed
    MarkerCircle
    MarkerSquare
    MarkerDiamond
)

type SelectionMode uint8
const (
    SelectionFull SelectionMode = iota
    SelectionPartial
)

type ConnectionMode uint8
const (
    ConnectionStrict ConnectionMode = iota
    ConnectionLoose
)

type ZIndexMode uint8
const (
    ZIndexBasic ZIndexMode = iota
    ZIndexAuto
    ZIndexManual
)

type PanScrollMode uint8
const (
    PanScrollFree PanScrollMode = iota
    PanScrollVertical
    PanScrollHorizontal
)

type Point struct{ X, Y float64 }
type Dimensions struct{ Width, Height float64 }
type Rect struct{ X, Y, Width, Height float64 }
type Origin struct{ X, Y float64 }   // 0..1
type Viewport struct{ X, Y, Zoom float64 }
type Extent struct{ MinX, MinY, MaxX, MaxY float64 }
```

`Extent` has a sentinel `ExtentParent` for "clamp to the parent's bounds".

```go
func (v Viewport) Project(p Point) Point
func (v Viewport) Unproject(p Point) Point
func (v Viewport) WithZoom(z float64) Viewport
func (r Rect) Contains(p Point) bool
func (r Rect) Intersects(o Rect) bool
func (r Rect) Union(o Rect) Rect
func (r Rect) Center() Point
```

---

## 3. `model` — the graph

```go
type Node struct {
    ID   string
    Type string            // "" == built-in default
    Position Point
    Data any

    Width, Height float64             // declared size in cells; 0 == use default
    InitialWidth, InitialHeight float64
    Measured *Dimensions

    SourcePosition Position
    TargetPosition Position
    HandleMode     HandleMode
    Handles []Handle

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

    Style lipgloss.Style
    Label string
    Lines []string
}

type Handle struct {
    ID    string
    Type  HandleType
    Side  Position
    Offset float64      // 0..1 along the side
    Width, Height float64
    Connectable *bool
}

type Edge struct {
    ID     string
    Type   string
    Source, Target string
    SourceHandleID, TargetHandleID *string
    Label  string
    LabelStyle lipgloss.Style
    Style  lipgloss.Style
    Animated bool
    Hidden   bool
    Selected bool
    ZIndex   int
    Deletable, Selectable *bool
    MarkerStart, MarkerEnd *Marker
    InteractionWidth float64
    Data any
}

type Marker struct {
    Type  MarkerType
    Color *color.Color
    Width, Height float64
}
```

### Constructors

```go
func NewNode(id string, pos Point, label string) Node
func NewEdge(id, source, target string) Edge
func (n *Node) WithType(t string) *Node
func (n *Node) WithSize(w, h float64) *Node
func (n *Node) WithData(d any) *Node
func (n *Node) WithHandle(h Handle) *Node
func (n *Node) WithParent(id string) *Node
func (e *Edge) WithHandle(source, target string) *Edge
func (e *Edge) WithLabel(l string) *Edge
```

---

## 4. `engine` — the Store

```go
type Store struct { /* … */ }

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

// Selection & focus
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
func (s *Store) SetCenter(x, y float64, opts SetCenterOptions) error
func (s *Store) ZoomIn(opts ZoomOptions)
func (s *Store) ZoomOut(opts ZoomOptions)
func (s *Store) ZoomTo(z float64, opts ZoomOptions)
func (s *Store) PanBy(dx, dy float64)
func (s *Store) FitBounds(r Rect, opts FitBoundsOptions) error

// Viewport animation
func (s *Store) Animation() (AnimationState, bool)
func (s *Store) AdvanceAnimation(dt time.Duration) bool
func (s *Store) CancelAnimation()

// Graph queries
func (s *Store) Incomers(nodeID string) []Node
func (s *Store) Outgoers(nodeID string) []Node
func (s *Store) ConnectedEdges(nodeID string) []Edge
func (s *Store) NodeBounds() Rect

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

// Events
func (s *Store) OnChange(fn func(ChangeSet)) func()
func (s *Store) OnError(fn func(id, message string)) func()

// Lifecycle
func (s *Store) Reset()
```

### 4.1 Options

Options are **grouped into sub-structs** so that each concern extends
independently and the common cases stay readable.

```go
type Options struct {
    // Viewport behaviour.
    Viewport ViewportOptions

    // Node behaviour.
    Nodes NodeOptions

    // Edge behaviour.
    Edges EdgeOptions

    // Pointer and keyboard interaction.
    Interaction InteractionOptions

    // Chrome: background, controls, panels.
    Chrome ChromeOptions

    // Rendering.
    Rendering RenderingOptions

    // The event handlers (one per event type).
    Events EventHandlers
}

type ViewportOptions struct {
    MinZoom, MaxZoom   float64
    InitialViewport    Viewport
    TranslateExtent    *Extent
    SnapGrid           *Point
    NodeOrigin         Origin
    TextZoomThreshold  float64
    ZoomStep           float64
    WheelZoomStep      float64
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

    // NodeExtent constrains every node to a region of flow space.
    NodeExtent *Extent

    // DragHandleLookup resolves the content token at a screen position
    // inside a node.
    DragHandleLookup func(node Node, screen Point) (string, bool)

    KeyMap KeyMap
}

type ChromeOptions struct {
    Background   BackgroundOptions
    Controls     ControlsOptions
    Panels       PanelsOptions
    ShowToolbars bool
}

type RenderingOptions struct {
    GlyphSet                   GlyphSet
    OnlyRenderVisibleElements  bool
    AlwaysShowHandles          bool
    ElevateNodesOnSelect       bool
    ElevateEdgesOnSelect       bool
    ZIndexMode                 ZIndexMode
    BudgetedModeThreshold      int
}
```

> **Note:** `Options` is a value, so it should be built once and passed to
> `engine.NewStore`. Because it is now nested, `Options{Interaction: InteractionOptions{…}}`
> is the way to override a single group.
>
> **The zero `Options` means the defaults.** `engine.NewStore(engine.Options{})`
> is a usable store (REQ-STORE-001). Because the fields are plain values, a
> boolean cannot be told apart from "unset": to turn a default-on behaviour
> off, start from `engine.DefaultOptions()` and set the field to `false`.
>
> **The theme is not in `engine.Options`.** The renderer is configured on its
> own, so the theme belongs to it:
> `render.New(render.Options{Theme: render.DefaultDarkTheme()})`.
>
> **The renderer-only options live in `render.Options`.** The background, the
> glyph set, the culling and the text threshold are read by the renderer and
> by nobody else, so they are configured there. The controls are the
> exception: the engine has to know which buttons exist, because they are
> keyboard focus targets.
>
> **`Options.Warn`** receives a message when the engine notices a
> configuration that is probably not what the host meant. It is opt-in.

### 4.1a Viewport animation

The viewport can be animated towards a target rather than jumping to it. The
engine holds the animation's state; the host advances it (ADR-0018).

```go
// AnimationState describes an in-progress viewport animation.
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

// DefaultEase is the default easing: a smooth ease-in-out.
func DefaultEase(t float64) float64

// InterpolateViewport returns the viewport between two viewports.
func InterpolateViewport(from, to Viewport, progress float64, ease func(float64) float64) Viewport
```

A fit, a `SetCenter` or a `FitBounds` with a `Duration` starts an animation
instead of changing the viewport at once. The `tea` adapter drives it.

### 4.2 Snapshot

The renderer receives an immutable view of the store, never the store itself
(ADR-0011).

```go
// Snapshot is an immutable, read-only view of the store, valid for the
// duration of a render.
type Snapshot struct { /* unexported */ }

func (s *Store) Snapshot() Snapshot

func (s Snapshot) Nodes() []Node
func (s Snapshot) Edges() []Edge
func (s Snapshot) Node(id string) (Node, bool)
func (s Snapshot) Edge(id string) (Edge, bool)
func (s Snapshot) Selection() Selection
func (s Snapshot) FocusedID() string
func (s Snapshot) Viewport() Viewport
func (s Snapshot) Options() Options
```

### 4.3 ChangeSet / Change

```go
type ChangeSet struct {
    NodeChanges []Change
    EdgeChanges []Change
    Selection   Selection
    Viewport    Viewport
    Focus       string
}

type Change struct {
    Kind   ChangeKind
    ID     string
    Node   *Node
    Edge   *Edge
    Position *Point
    Dimensions *Dimensions
    Selected *bool
    Data   any
    Index  *int
}
```

---

## 5. `model` — geometry utilities (ported from `@xyflow/system`)

```go
package model

func GetNodesBounds(nodes []Node) Rect
func GetViewportForBounds(bounds Rect, width, height float64, minZoom, maxZoom float64, padding Padding) Viewport
func GetIncomers(nodeID string, edges []Edge) []Edge
func GetOutgoers(nodeID string, edges []Edge) []Edge
func GetConnectedEdges(nodeID string, edges []Edge) []Edge
func AddEdge(edge Edge, edges []Edge) ([]Edge, bool)
```

### 5.1 Edge path geometry

The path maths lives in `model`, not in a separate package: it is part of the
model, and the renderer needs it.

```go
package model

type Path struct {
    Points    []Point   // polyline in flow space
    LabelPos  Point
    Source    Point
    Target    Point
}

type PathParams struct {
    SourceX, SourceY float64
    TargetX, TargetY float64
    SourcePosition, TargetPosition Position
    Curvature float64     // bezier
    BorderRadius float64  // smoothstep
    Offset float64        // step / smoothstep
}

func BezierPath(p PathParams) Path
func StraightPath(p PathParams) Path
func StepPath(p PathParams) Path
func SmoothStepPath(p PathParams) Path

func EdgePath(edgeType string, p PathParams) Path

func EdgeCenter(p Path) Point

func IsBuiltInEdgeType(edgeType string) bool
```

These are direct ports of the xyflow algorithms so that edge shapes match
Svelte Flow's exactly (before rasterisation).

`EdgePath` dispatches an edge's `Type` to its geometry. The empty type and
`"default"` both mean the built-in default: **orthogonal routing with sharp
ninety-degree corners**. A terminal is a grid of cells, and a curve cannot be
drawn on a grid — it comes out as a staircase of diagonal glyphs. The bezier is
still available by naming the type `"bezier"`.

The other built-in types are `"straight"`, `"smoothstep"` and `"bezier"`. An
unregistered type falls back to the default, and is reported once through the
renderer's warning hook.

Two of xyflow's constants are measured in SVG units, where a node is much wider
than it is here, so they are scaled down to cells: the edge `offset` is 2 cells
rather than 20, and the `borderRadius` is 1 cell rather than 5.

---

## 6. `render` — the renderer

```go
package render

type Renderer struct {
    theme         Theme
    nodeRenderers map[string]NodeRenderer
    edgeRenderers map[string]EdgeRenderer
}

type NodeRenderer func(ctx NodeRenderContext) NodeRenderResult
type EdgeRenderer func(ctx EdgeRenderContext) EdgeGeometry

func New(opts Options) *Renderer
func (r *Renderer) RegisterNodeType(name string, fn NodeRenderer)
func (r *Renderer) RegisterEdgeType(name string, fn EdgeRenderer)
func (r *Renderer) RegisterBrailleEdgeType(name string, fn EdgeRenderer)
func (r *Renderer) DescribeNodeType(nodeType, name, description string)
func (r *Renderer) NodeTypes() []string
func (r *Renderer) SetPanels(panels []PanelContent)
func (r *Renderer) SetToolbars(provider ToolbarProvider)
func (r *Renderer) Render(st engine.Snapshot, w, h int) *Frame
func (r *Renderer) RenderFrame(st engine.Snapshot, w, h int, phase int) *Frame
```

`engine.Snapshot` is an immutable read-only view of the store handed to the renderer,
so rendering cannot mutate the model.

### 6.1 `Frame` — the render result

ADR-0007 makes `*lipgloss.Canvas` the underlying buffer. Whether we expose it
directly or wrap it is open question **Q-23**; the draft below wraps it.

```go
// Frame is the result of a render pass.
type Frame struct {
    canvas *lipgloss.Canvas
}

// String returns the frame as a styled string, ready for tea.NewView.
func (f *Frame) String() string

// Width and Height are the frame's dimensions in cells.
func (f *Frame) Width() int
func (f *Frame) Height() int

// Canvas exposes the underlying cell buffer for advanced use.
func (f *Frame) Canvas() *lipgloss.Canvas

// CellAt returns the rune at a screen position, for hit-testing and tests.
func (f *Frame) CellAt(x, y int) rune

// ChromeHit returns the id of the chrome element under a screen position.
func (f *Frame) ChromeHit(x, y int) (string, bool)
```

```go
type NodeRenderContext struct {
    Node  model.Node
    Rect  model.Rect      // screen-space rect
    Theme Theme
}

// NodeRenderResult is what a node renderer produces.
type NodeRenderResult struct {
    Lines   []string
    Size    *model.Dimensions
    NoFrame bool           // the frame is drawn unless this is set
}

type EdgeRenderContext struct {
    Edge  model.Edge
    Path  model.Path       // flow space
    Theme Theme
}
```

### 6.2 Theme

```go
type Theme struct {
    Background        lipgloss.Style
    Node              lipgloss.Style
    NodeSelected      lipgloss.Style
    NodeFocused       lipgloss.Style
    NodeTitle         lipgloss.Style
    NodeBody          lipgloss.Style
    Focus             lipgloss.Style
    NodePadding       int
    NodeTypes         map[string]NodeTheme
    Edge              lipgloss.Style
    EdgeSelected      lipgloss.Style
    EdgeLabel         lipgloss.Style
    EdgeLabelBackground lipgloss.Style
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

func DefaultDarkTheme() Theme
func DefaultLightTheme() Theme
```

---

## 6.5 `panels` — the standard panels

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
    Types    []PaletteEntry
    Registry PaletteRegistry
}

type PaletteEntry struct {
    Type        string
    Label       string
    Description string
}
```

The palette reads the renderer's registry, so that registering a node type
adds it to the palette.

---

## 7. `tea` — the Bubble Tea adapter

```go
package tea

type Options struct {
    Store    *engine.Store
    Renderer *render.Renderer
    Title    string
    DisableAltScreen bool
    Panels   []render.PanelContent
    OnChromeClick func(id string, ev model.PointerEvent) bool
    OnToolbarClick func(id string, ev model.PointerEvent) bool
}

type Model struct { /* … */ }

func New(opts Options) (*Model, error)
func MustNew(opts Options) *Model
func (m *Model) Init() tea.Cmd
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd)
func (m *Model) View() tea.View

// Convenience for embedding into a host model.
func (m *Model) Handle(msg tea.Msg) (handled bool, cmd tea.Cmd)
func (m *Model) Store() *engine.Store

// Suspending the flow, for a host that runs a modal interaction of its own.
func (m *Model) Suspend()
func (m *Model) Resume()
```

### 7.1 Host embedding example

```go
package main

import (
    tea "charm.land/bubbletea/v2"
    "github.com/ben-coeppicus/bubbleflow/engine"
    "github.com/ben-coeppicus/bubbleflow/model"
    "github.com/ben-coeppicus/bubbleflow/render"
    flowtea "github.com/ben-coeppicus/bubbleflow/tea"
)

type model struct {
    flow *flowtea.Model
}

func (m model) Init() tea.Cmd { return m.flow.Init() }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    if handled, cmd := m.flow.Handle(msg); handled {
        return m, cmd
    }
    return m, nil
}

func (m model) View() tea.View {
    v := m.flow.View()
    return v
}

func main() {
    store := engine.NewStore(engine.Options{})
    store.SetNodes([]model.Node{
        model.NewNode("a", model.Point{X: 0, Y: 0}, "Node A"),
        model.NewNode("b", model.Point{X: 20, Y: 6}, "Node B"),
    })
    store.SetEdges([]model.Edge{model.NewEdge("a-b", "a", "b")})

    flow, err := flowtea.New(flowtea.Options{
        Store:    store,
        Renderer: render.New(render.Options{}),
    })
    if err != nil {
        log.Fatal(err)
    }

    m := model{flow: flow}
    p := tea.NewProgram(m)
    p.Run()
}
```

---

## 8. `model` — KeyMap

```go
type KeyMap struct {
    Delete          []string
    SelectAll       []string
    MultiSelect     []string
    SelectionBox    []string
    PanActivation   []string
    ZoomActivation  []string
    MoveUp          []string
    MoveDown        []string
    MoveLeft        []string
    MoveRight       []string
    MoveStep        float64
    MoveStepLarge   float64
    FocusNext       []string
    FocusPrev       []string
    ChromeFocus     []string
    Confirm         []string
    ToggleSelect    []string
    Connect         []string
    Reconnect       []string
    Resize          []string
    ZoomIn          []string
    ZoomOut         []string
    ZoomReset       []string
    FitView         []string
    FocusSelection  []string
    Cancel          []string
    Quit            []string
}

func DefaultKeyMap() KeyMap
```

---

## 9. `model` — Layout interface

```go
type Layout interface {
    Layout(nodes []Node, edges []Edge) ([]Node, error)
}

type LayoutFunc func(nodes []Node, edges []Edge) ([]Node, error)
func (f LayoutFunc) Layout(nodes []Node, edges []Edge) ([]Node, error) { return f(nodes, edges) }

func (s *Store) ApplyLayout(layout Layout) error
```

---

## 10. API design principles

1. **No interfaces where a struct suffices.** Go users prefer concrete types.
   Interfaces exist only where we need pluggability (renderers, layouts).
2. **Errors returned, not panicked.** Mutating methods return `error`.
3. **Zero value usable where sensible.** `model.Node{}` is a valid (if empty) node.
4. **Options structs, not 20 positional args.**
5. **Pointers only where mutation-in-place is meaningful** (`*bool` tri-state,
   `*Extent`, `*Marker`).
6. **The store is the only mutable thing.** Everything else is a value.
