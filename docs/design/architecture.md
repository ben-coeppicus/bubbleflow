# 03 — Architecture

**Status:** Agreed v1.0
**Changed:** ADR-0019 split the engine into `model` and `engine`.

## 1. Guiding constraints

- The **model** and the **engine** must not depend on Bubble Tea or on a
  terminal. They *may* depend on Lip Gloss (ADR-0003), which is pure Go and
  terminal-agnostic. This keeps the engine unit-testable and reusable from
  `tview`/`tcell`.
- State lives in **one** place: a `Store`. Everything else is a view of it.
- The renderer is a **pure function** of (store snapshot, canvas size) → cell buffer.
  No hidden state, no incremental mutation of the buffer. This makes rendering
  deterministic and testable via golden files.

## 2. Module layout

```
github.com/ben-coeppicus/bubbleflow
├── model/                       # the graph model: values, geometry and vocabulary
│   ├── node.go                  # Node, Edge, Handle, Marker
│   ├── geometry.go              # Point, Rect, Dimensions, Extent, Origin, Viewport
│   ├── enums.go                 # Position, HandleType, SelectionMode, …
│   ├── path.go                  # edge path geometry (port of @xyflow/system)
│   ├── bounds.go                # GetNodesBounds, GetViewportForBounds, Padding
│   ├── graph.go                 # GetIncomers/Outgoers/ConnectedEdges, AddEdge
│   ├── selection.go             # Selection
│   ├── change.go                # Change and ChangeSet
│   ├── keymap.go                # KeyMap and DefaultKeyMap
│   ├── keymap_check.go          # the key map's own checks
│   ├── keys.go                  # the key names and how they match
│   ├── events.go                # the event handlers and their payloads
│   ├── input.go                 # PointerEvent, KeyEvent, Modifiers
│   ├── gesture.go               # Gesture, GestureKind, ConnectionState
│   ├── animation.go             # AnimationState and the easing
│   ├── layout.go                # Layout and LayoutFunc
│   ├── subflow.go               # the draw order, the hidden nodes, the parent chain
│   ├── errors.go                # the error sentinels
│   └── text.go                  # (in the engine: WriteText)
├── engine/                      # the stateful engine: the store and the interaction
│   ├── store.go                 # Store: nodes, edges, selection, viewport, connection state
│   ├── snapshot.go              # Snapshot — the immutable view the renderer sees
│   ├── options.go               # Options and its groups
│   ├── interaction.go           # the interaction machine: dispatch and lifecycle
│   ├── hit.go                   # hit-testing: nodes, edges, handles, corners
│   ├── drag.go                  # dragging nodes
│   ├── pan.go                   # panning the viewport
│   ├── select.go                # rubber-band selection
│   ├── connect.go               # connecting and reconnecting
│   ├── resize.go                # resizing nodes
│   ├── keyboard.go              # key bindings
│   ├── keyboard_modes.go        # the keyboard-driven gestures
│   ├── keys.go                  # the keys the user is holding
│   ├── chrome.go                # the controls, the chrome focus and the lock
│   ├── autopan.go               # the automatic panning
│   ├── animation.go             # the engine's half of the viewport animation
│   ├── layout.go                # the engine's half of the Layout seam
│   ├── subflow.go               # the store's half of grouping
│   └── text.go                  # WriteText — the graph as an indented tree
├── render/                      # rasterisation
│   ├── renderer.go              # Renderer: Snapshot + size -> *render.Frame
│   ├── options.go               # the renderer's own options and the chrome enums
│   ├── glyphs.go                # glyph sets (ASCII / Unicode / Nerd Font)
│   ├── nodes.go                 # node renderers (default/input/output/group)
│   ├── edges.go                 # edge rasteriser
│   ├── overlays.go              # the rubber band and the connection preview
│   ├── controls.go              # the control buttons
│   ├── chrome.go                # lipgloss.Layer/Compositor chrome
│   ├── style.go                 # styles, cells and text
│   └── theme.go                 # Theme struct
├── panels/                      # standard chrome panels
│   └── panels.go                # the help bar, the inspector and the palette
├── tea/                         # Bubble Tea adapter
│   ├── model.go                 # tea.Model implementation
│   └── input.go                 # mouse + key translation into model events
├── cmd/bubbleflow/              # the CLI (Fang) and the SSH server (Wish)
├── examples/
│   ├── basic/                   # 30-line hello graph
│   ├── workflow/                # full editor demo
│   ├── subflow/                 # nested groups
│   ├── markdown-node/           # Glamour node content
│   └── inspector/               # Bubbles palette + inspector + help bar
├── tapes/                       # VHS tapes — one per feature area
│   ├── _base.tape               # shared terminal settings
│   ├── manifest.md              # feature area → tape → GIF → transcript
│   └── *.tape
├── docs/
│   ├── assets/                  # generated GIFs (committed)
│   └── *.md
└── testdata/tapes/              # generated .ascii transcripts (committed)
```

**Dependency boundaries (ADR-0009, ADR-0019):** `model` depends only on Lip
Gloss. `engine` depends on `model`. `render` depends on `model` and `engine`.
`tea` adds Bubble Tea and Harmonica. `cmd/` adds Fang and Wish. `examples/` add
Bubbles, Glamour and Huh.

The dependency graph is limited to the Charm libraries of ADR-0009, and to
nothing else (REQ-QUAL-055).

**Why the engine has no Bubble Tea dependency:** the interaction state machine
is the hardest part to get right. Isolating it means we can drive it with
synthetic pointer events in tests, with no terminal at all.

**Why `model` is separate from `engine`:** the model is the vocabulary. A host
that only wants to describe a graph — a loader, a validator, a test fixture —
should not have to import the state machine that mutates it. The split also
makes the boundary visible: `model` holds no state and reads no clock.

**Why `render` is separate from `engine`:** the same graph should be renderable
to a cell buffer, to an SVG string, or to a text dump. `render` is the default
backend.

## 3. The data model

```go
package model

type Position uint8 // Top, Right, Bottom, Left

type Point struct{ X, Y float64 }

type Dimensions struct{ Width, Height float64 }

type Rect struct{ X, Y, Width, Height float64 }

type Origin struct{ X, Y float64 } // 0..1, like Svelte Flow's nodeOrigin

type Node struct {
    ID       string
    Type     string            // registry key; "" == Default
    Position Point
    Data     any

    // Size. In a terminal the size must be known up-front.
    Width, Height         float64
    InitialWidth, InitialHeight float64
    Measured              *Dimensions

    SourcePosition Position // default handle side
    TargetPosition Position
    Handles        []Handle

    ParentID     string
    ExpandParent bool
    Extent       *Extent // nil == unbounded; ExtentParent == parent bounds

    Hidden    bool
    Selected  bool
    Dragging bool
    ZIndex    int

    // Tri-state capability flags: nil == inherit the flow default.
    Draggable, Selectable, Connectable, Deletable, Focusable *bool

    DragHandle string   // content token that starts a drag
    Origin     Origin   // anchor within the box
    Resizing   bool

    Style      lipgloss.Style // the style of the node's rendered content
    Label      string   // convenience default content
}

type Handle struct {
    ID    string
    Type  HandleType // Source | Target
    Side  Position
    Offset float64   // distance along the side, 0..1
    Width, Height float64
    Connectable *bool
}

type Edge struct {
    ID     string
    Type   string  // "" == default (orthogonal)
    Source, Target string
    SourceHandleID, TargetHandleID *string
    Label   string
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
    Type  MarkerType // Arrow, ArrowClosed, Circle, Square, Diamond, None
    Color *color.Color
    Width, Height float64
}

type Viewport struct {
    X, Y   float64
    Zoom   float64
}
```

### 3.1 Tri-state booleans

Svelte Flow uses plain `bool` for `draggable` etc., and the *effective* value is
resolved by `draggable ?? nodesDraggable`. Go has no `undefined`, so we use
`*bool`. Helper: `func Deref(b *bool, def bool) bool`. To avoid the ergonomics of
`&true` everywhere, the constructor helpers accept plain `bool` and the store
normalises "explicit false" to a pointer.

### 3.2 Styling abstraction

The model must not import `lipgloss` if we want it dependency-light, but Lip Gloss
styles are the natural styling mechanism. **Decision:** the model defines a minimal
`Style` interface (`Render(string) string`, `Width() int`…) or simply stores an
`any`? That is ugly.

**Resolution:** the model imports `charm.land/lipgloss/v2` (ADR-0003). Lip Gloss is
a pure-Go, terminal-agnostic styling library with no Bubble Tea dependency, so it
does not violate the "no Bubble Tea in the engine" rule, and it is what users will
expect. `render` then needs no style translation layer.

## 4. The Store

```go
type Store struct {
    mu sync.RWMutex

    nodes      map[string]*Node
    nodeOrder  []string        // stable ordering / z-order tiebreak
    edges      map[string]*Edge
    edgeOrder  []string

    selection  Selection        // node ids + edge ids
    focusedID  string          // the element focus

    chromeFocus string         // the chrome's own focus (ADR-0015)
    interactive bool           // false while the graph is locked

    viewport   Viewport
    width      int             // canvas size in cells
    height     int

    state      interactionState // the gesture in progress

    // options
    opts Options
}
```

The gesture state lives in one struct rather than one field per gesture, so
that "exactly one gesture is in progress" is a property of the type rather
than of the code that maintains it.

`Store` is safe for concurrent use (a `sync.RWMutex`), because hosts may want to
mutate from a goroutine while the UI thread reads. Mutations go through methods
that (a) apply the change, (b) bump a revision counter, (c) notify subscribers.

### 4.1 Change model

Two complementary notification styles:

1. **Fine-grained changes** — `Change` values exactly mirroring Svelte Flow:
   ```go
   type ChangeKind uint8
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
       Kind    ChangeKind
       ID      string
       Node    *Node   // for add/replace
       Edge    *Edge
       Position *Point
       Dimensions *Dimensions
       Selected *bool
       Data    any
       Index   *int
   }
   ```
   Emitted as `[]Change` on `OnChange`. Useful for undo/redo and diffing.

2. **Coarse snapshot** — `OnChange(func(ChangeSet))` where `ChangeSet` carries the
   new node/edge collections, the selection and the viewport revision.

`Store` will offer both; the fine-grained stream is the Svelte-Flow-shaped one and
is what the requirement doc calls *observable*.

### 4.2 Host ownership model

The host application owns *nothing* by default; `Store` is the single source of
truth. The host mutates via:

```go
func (s *Store) SetNodes(nodes []Node)
func (s *Store) AddNode(node Node) 
func (s *Store) UpdateNode(id string, fn func(*Node))
func (s *Store) RemoveNode(id string)
func (s *Store) SetEdges(edges []Edge)
func (s *Store) AddEdge(edge Edge)
func (s *Store) UpdateEdge(id string, fn func(*Edge))
func (s *Store) RemoveEdge(id string)
func (s *Store) SetSelection(nodeIDs, edgeIDs []string)
func (s *Store) SetViewport(v Viewport)
```

These are the Go equivalent of `bind:nodes` in Svelte.

## 5. Coordinate model

```
flow space  --(viewport: zoom, translate)-->  screen space (cells, integer)
```

```go
func (v Viewport) Project(p Point) Point       // flow -> screen (float)
func (v Viewport) Unproject(p Point) Point     // screen -> flow (float)
```

`Project` is `screen = flow*zoom + v.xy`; `Unproject` is `flow = (screen - v.xy)/zoom`.

The **interaction layer works in flow space**; the **renderer works in screen space**.
All hit-testing therefore converts the pointer's screen cell position into flow
space first, then compares against node rects.

Node rect in flow space:

```
x = position.X - origin.X * width
y = position.Y - origin.Y * height
w = width, h = height
```

Handle position in flow space:

```
side = handle.Side
switch side {
case Top:    x = nodeX + w*offset; y = nodeY
case Bottom: x = nodeX + w*offset; y = nodeY + h
case Left:   x = nodeX;       y = nodeY + h*offset
case Right:  x = nodeX + w;   y = nodeY + h*offset
}
```

## 6. Rendering pipeline

```
Store snapshot ──▶ Projector (viewport transform)
              ├──▶ culling (compute visible node/edge ids)
              ├──▶ edge layer   (paths → polylines → glyphs, written as cells)
              ├──▶ background layer (under everything)
              ├──▶ node layer   (frames + content)
              ├──▶ overlay layers: selection rect, connection line, handles, toolbars
              └──▶ chrome layers: background, controls, panels
                        │
                        ▼
              *lipgloss.Canvas  ──▶ .Render() ──▶ string ──▶ tea.View
```

Layer order (bottom → top):

1. Background pattern
2. Edges (below nodes, as in Svelte Flow)
3. Nodes
4. Node/edge toolbars
5. Selection rectangle
6. Connection (drag) line
7. Handles (only when the node is hovered/selected/connectable-pending)
8. Controls, Panels (chrome, never panned)

ADR-0007 fixes the substrate: the target is a `*lipgloss.Canvas`.

**How the two mechanisms divide the work:**

| Layers | Mechanism | Why |
| --- | --- | --- |
| 1–7 (the graph) | Our code, writing `uv.Cell`s directly into the canvas | Edges are polylines and need direction-aware glyphs; per-node string layers would mean parsing a styled string per node per frame; we need flow-space hit-testing anyway. |
| 8 (chrome) | `lipgloss.Layer` + `lipgloss.Compositor` | Chrome *is* rectangular text blocks at fixed screen positions, and `Compositor.Hit` gives us bounding-box hit-testing with IDs — exactly what a button needs. |

The renderer returns a `*lipgloss.Canvas`; `tea.Model.View` calls `Canvas.Render()`
to produce the styled string.

### 6.1 Why a cell buffer rather than composing strings

Composing strings per node loses z-order control and makes culling expensive.
A cell buffer gives us:
- correct occlusion (nodes overwrite edges),
- cheap culling and dirty-rect rendering later,
- easy hit-testing against the *rendered* result,
- golden-file testing.

Lip Gloss's `Canvas` provides all of this, plus correct handling of wide
characters, combining runes, OSC 8 hyperlinks and trailing-space trimming.

## 7. Interaction state machine

The engine owns a small explicit state machine so that gestures cannot conflict:

```
          ┌──────────┐
          │   Idle   │◀──────────────────────────────┐
          └────┬─────┘                               │
   press on   │  press on pane      press on handle  │
   node ──────┼──────────▶ ┌───────────┐  ┌──────────┐│
               │           │ Panning   │  │Connecting││
               ▼           └───────────┘  └──────────┘│
          ┌──────────┐                              │
          │ Dragging │──────────────────────────────┤
          │  Nodes   │                              │
          └──────────┘   drag on empty pane         │
               │        ┌────────────┐              │
               └───────▶│ Selecting  │──────────────┘
                        └────────────┘

   press on node corner  ──▶ ┌───────────┐
                            │ Resizing  │
                            └───────────┘
   press on edge endpoint  ──▶ ┌───────────┐
                            │Reconnecting│
                            └───────────┘
```

Transitions are driven by pure functions over `(state, pointerEvent) → (state, actions)`.
This is what makes the engine testable headlessly.

## 8. Bubble Tea adapter

```go
package tea

type Model struct {
    store   *engine.Store
    opts    Options
    width   int
    height  int
}

func New(store *engine.Store, opts Options) *Model
func (m *Model) Init() tea.Cmd
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd)
func (m *Model) View() tea.View
```

`Update` handles:
- `tea.WindowSizeMsg` → resize canvas,
- `tea.KeyPressMsg` → keymap dispatch,
- `tea.MouseClickMsg` / `tea.MouseReleaseMsg` / `tea.MouseMotionMsg` / `tea.MouseWheelMsg`
  → pointer events → the engine's interaction machine,
- custom messages (`engine.RequestFitViewMsg` etc.) → imperative API commands.

The adapter also owns the *imperative API* that Svelte Flow exposes via
`useSvelteFlow()`. In Go this is simply the `*engine.Store`, so no adapter needed
for most calls. Only viewport *animations* need the Bubble Tea tick loop; the
adapter provides `store.Animated()` opt-in.

### 8.1 Embedding in a host app

```go
type appModel struct {
    flow *bubbleflow.Flow   // or *tea.Model
    // ... host state
}

func (m appModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyPressMsg:
        // let the flow handle it first; it returns whether it consumed the event
        if handled, cmd := m.flow.HandleKey(msg); handled {
            return m, cmd
        }
        // ... host handling
    }
    return m, nil
}
```

To make this ergonomic the adapter exposes `Handle(msg) (handled bool, cmd tea.Cmd)`
in addition to the plain `tea.Model` implementation.

## 9. Theming

A `Theme` struct holds styles for: background, node border/fill/title, node types
(input/output/group), selected node, edge stroke, edge label, selected edge,
handle, connection line, selection rectangle, controls, panels.

Users can register per-node-type themes. A default dark and light theme ship with
the library.

## 10. Performance strategy

- **Culling** — compute the visible flow-space rect from the viewport and skip
  nodes/edges outside it (`onlyRenderVisibleElements` equivalent, on by default).
- **Bucketed rendering** — draw order: background → edges → nodes; each layer
  iterates only over visible items.
- **Edge path caching** — cache the computed polyline per edge keyed by
  (source/target/handles/viewport) so panning does not re-sample curves.
- **Rasterisation fast path** — straight-line and orthogonal edges rasterise with
  integer Bresenham-like walks; bezier edges are sampled once into a polyline and
  then walked.
- **Incremental frames** — v1 renders the full canvas each frame; a
  dirty-region renderer is a v1.1 goal.

## 11. Error handling

No panics in the engine. Errors surface as:

- `model.ErrInvalid` and friends, returned by mutating methods,
- an `OnError(id, message)` callback, mirroring Svelte Flow's `onflowerror`,
- validation failures (unknown node id, duplicate id, invalid connection) are
  reported, not fatal.

## 12. Testing strategy

- **Unit**: geometry (project/unproject, bounds, paths), store mutations, change
  application, interaction state machine (table-driven over synthetic pointer
  events).
- **Golden**: rendering — a set of `.golden` files (text + ANSI) produced by the
  renderer for fixed store states and canvas sizes.
- **Fuzz**: path maths, change application (no panics, invariants hold).
- **Integration**: a Bubble Tea program driven by synthetic messages, asserting on
  the resulting store state.

Invariants checked by a dedicated test:
- node ids are unique,
- every edge references existing nodes (or is flagged dangling),
- selection only contains existing ids,
- viewport zoom is clamped to `[minZoom, maxZoom]`,
- node positions respect `extent`.
