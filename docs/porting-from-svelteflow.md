# Porting from Svelte Flow

`bubbleflow` is modelled on [Svelte Flow](https://svelteflow.dev), so the
concepts transfer. This page is the map: what stays the same, what is
renamed, and what genuinely differs because a terminal cell is not a pixel.

---

## The shape of a program

In Svelte Flow, a component owns the state and receives changes as events:

```svelte
<script>
  let nodes = $state([$state.raw({ id: 'a', position: { x: 0, y: 0 } })]);
  let edges = $state([]);

  function onNodesChange(changes) { /* … */ }
</script>

<SvelteFlow {nodes} {edges} {onNodesChange} />
```

In `bubbleflow`, the **store** owns the state, and the host mutates it
directly:

```go
store, err := core.NewStore(core.DefaultOptions())
if err != nil {
	log.Fatal(err)
}

if err := store.SetNodes([]core.Node{
	core.NewNode("a", core.Point{X: 0, Y: 0}, ""),
}); err != nil {
	log.Fatal(err)
}

if err := store.SetEdges([]core.Edge{
	core.NewEdge("a-b", "a", "b"),
}); err != nil {
	log.Fatal(err)
}
```

There is no `onNodesChange` / `onEdgesChange` pair. There is **one** change
stream, and it carries both:

```go
unsubscribe := store.OnChange(func(cs core.ChangeSet) {
	for _, ch := range cs.NodeChanges {
		// ch.Kind, ch.ID, ch.Position, …
	}
	for _, ch := range cs.EdgeChanges {
		// …
	}
})
defer unsubscribe()
```

`OnChange` and `OnError` return an unsubscribe function, so a host can
detach cleanly.

## The name map

| Svelte Flow | bubbleflow |
| --- | --- |
| `node.measured` | `Node.Measured` |
| `node.id` | `Node.ID` |
| `edge.id` | `Edge.ID` |
| `edge.sourceHandle` | `Edge.SourceHandleID` |
| `edge.targetHandle` | `Edge.TargetHandleID` |
| `handle.id` | `Handle.ID` |
| `onNodesChange` / `onEdgesChange` | `Store.OnChange(func(ChangeSet))` |
| `onNodeClick` | `Events.OnNodeClick` |
| `onflowerror` | `Events.OnError` |
| `oninit` | `Events.OnInit` |
| `isValidConnection` | `Events.IsValidConnection` |
| `onBeforeDelete` | `Events.OnBeforeDelete` |
| `onBeforeConnect` | `Events.OnBeforeConnect` |
| `useSvelteFlow()` | the `*core.Store` methods |
| `fitViewOptions.padding` (`"5%"`) | `core.Padding{Fraction: 0.05}` |
| `nodeOrigin` | `ViewportOptions.NodeOrigin` |
| `snapGrid` | `ViewportOptions.SnapGrid` |
| `minZoom` / `maxZoom` | `ViewportOptions.MinZoom` / `MaxZoom` |
| `panOnDrag` | `InteractionOptions.PanOnDrag` |
| `selectionMode` | `InteractionOptions.SelectionMode` |
| `connectionMode` | `InteractionOptions.ConnectionMode` |
| `deleteKey` / `selectionKey` / … | `core.KeyMap` — one struct |
| `onMove` / `onMoveStart` / `onMoveEnd` | `Events.OnMove` / `OnMoveStart` / `OnMoveEnd` |

The full list is in [`design/naming.md`](design/naming.md), which is
authoritative.

## Options are grouped

Svelte Flow passes thirty props to `<SvelteFlow>`. `bubbleflow` groups the
same knobs by concern, so a partially-specified `Options` is still valid:

```go
opts := core.DefaultOptions()

opts.Viewport.MinZoom = 0.5
opts.Viewport.SnapGrid = &core.Point{X: 2, Y: 2}
opts.Interaction.EnableMouse = false
opts.Chrome.Background.Variant = core.BackgroundDots
opts.Rendering.GlyphSet = core.GlyphSetASCII
```

Start from `core.DefaultOptions()` and override what you need; the zero value
of `Options` is *not* the default configuration.

## Tri-state booleans

Svelte Flow resolves `node.draggable ?? nodesDraggable`. Go has no
`undefined`, so `bubbleflow` uses `*bool`:

```go
type Node struct {
	Draggable, Selectable, Connectable, Deletable, Focusable *bool
}
```

`nil` means "inherit the flow's default". `core.Bool(true)` builds a
pointer without taking the address of a literal.

## Events carry snapshots

A callback receives an immutable snapshot of the element, not a live pointer:

```go
opts.Events.OnNodeClick = func(node core.Node, ev core.PointerEvent) {
	// node is a copy; mutating it does nothing.
}
```

`OnBeforeDelete` may **veto and filter**: returning `false` cancels the
deletion, and the slices you return are the ones that get deleted.

## The keyboard comes first

Svelte Flow has `disableKeyboardA11y`, and its keyboard support is a thin
extra. In `bubbleflow` the keyboard model is the primary path, because a
terminal is often used without a mouse and because one cell is a very small
click target. Every pointer gesture has a keyboard equivalent, and every
binding lives in one struct:

```go
opts.Interaction.KeyMap.Delete = []string{"x", "backspace"}
opts.Interaction.KeyMap.ToggleSelect = []string{"ctrl+space"}
```

An empty list disables the action, which is how a host claims a key for
itself.

> **A note on `Ctrl+Enter`.** The library's default binding for toggling
> selection is `ctrl+enter`, but a terminal cannot distinguish `Ctrl+Enter`
> from `Enter` — both arrive as a carriage return. Bind it to `ctrl+space`
> (which arrives as NUL) if you want it to work everywhere.

## Where it genuinely differs

### Coordinates are cells, not pixels

A flow-space unit is one character cell. A node's size must therefore be
known up front: browsers measure the DOM, terminals cannot.

```go
n := core.NewNode("build", core.Point{X: 0, Y: 0}, "Build")
n.WithSize(20, 3) // twenty cells wide, three tall
```

A node that declares no size gets the flow's default (20×3 cells).

### Zoom cannot scale text

SVG scales glyphs; terminals cannot. Below the text-zoom threshold
(`0.6` by default) the renderer draws node **frames only** and drops the
text. This is the single most visible difference from the browser.

### Handles need a hit radius

`connectionRadius` is 20 pixels in Svelte Flow and one cell here. Click
targets are tiny, which is another reason the keyboard model has to be
complete.

### Sub-cell geometry is lossy

Two edges may want the same cell. Conflicts are resolved by a documented
priority order: z-index first, then insertion order.

### Rendering is a cell buffer

`render` writes into a `lipgloss.Canvas`, not into a DOM. That gives correct
occlusion (an edge passes beneath a node), cheap culling, and golden files
that are exact rather than approximate.

### Edges are routed orthogonally by default

Svelte Flow's default edge is a bezier. Ours is not: the default is the
orthogonal route, with sharp ninety-degree corners.

A terminal is a grid of cells, and a curve cannot be drawn on a grid. A bezier
rasterised into cells becomes a staircase of `╲` and `╱` glyphs, which reads as
a zig-zag rather than a line. An orthogonal route is made of the same
box-drawing characters the grid is built from, and its corners join seamlessly.

If you want the Svelte Flow look, name the type:

```go
edge := core.NewEdge("a-b", "a", "b")
edge.WithType("bezier")
```

The built-in types are `""`/`"default"` (orthogonal), `"straight"`,
`"smoothstep"` and `"bezier"`.

## The equivalents you will look for

| Svelte Flow | bubbleflow |
| --- | --- |
| `<Background />` | `ChromeOptions.Background` |
| `<Controls />` | `ChromeOptions.Controls` |
| `<Panel />` | the `panels` package, or `tea.Options.Panels` |
| `<MiniMap />` | *not implemented* — zooming out already gives a schematic overview |
| `<NodeToolbar />` | `render.ToolbarProvider`, or `tea.Options.OnToolbarClick` |
| `<Controls />` (keyboard) | `ctrl+g` moves the focus onto the controls |
| `<Handle />` | `Node.Handles`, or the derived handles |
| `<EdgeReconnectAnchor />` | the reconnect gesture, or the `r` key |
| `<NodeResizer />` | the resize gesture, or the `s` key |
| `<Handle type="source" />` | `core.Handle{Type: core.HandleSource}` |
| `fitView()` | `store.FitView(core.FitViewOptions{…})` |
| `setCenter(x, y, opts)` | `store.SetCenter(x, y, core.SetCenterOptions{…})` |
| `zoomIn()` / `zoomOut()` | `store.ZoomIn(core.ZoomOptions{})` / `ZoomOut` |
| `screenToFlowPosition()` | `store.Viewport().Unproject(p)` |
| `flowToScreenPosition()` | `store.Viewport().Project(p)` |
| `getIncomers(id)` | `store.Incomers(id)` |
| `getOutgoers(id)` | `store.Outgoers(id)` |
| `getConnectedEdges(id)` | `store.ConnectedEdges(id)` |
| `getNodesBounds()` | `store.NodeBounds()` |
| `addEdge(edge, edges)` | `core.AddEdge(edge, edges)` |
| `node.parentId` | `core.Node.ParentID` — the position is relative to the parent |
| `node.expandParent` | `core.Node.ExpandParent` |
| `onNodesChange` | `store.OnChange(func(core.ChangeSet){…})` |
| `onEdgesChange` | `store.OnChange(func(core.ChangeSet){…})` |
| `onInit` | `core.Options.Events.OnInit` |
| `onError` | `core.Options.Events.OnError` |

## Embedding

A host that embeds the flow in a larger program uses `Model.Handle` rather
than `Model.Update`, so that it can decide what the flow consumes and what
it keeps for itself:

```go
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if handled, cmd := m.flow.Handle(msg); handled {
		return m, cmd
	}
	return m, nil
}
```

`Handle` returns `false` for a key the flow does not bind, so the host keeps
its own shortcuts.

## Further reading

- [`docs/vision.md`](vision.md) — why the project exists.
- [`docs/design/naming.md`](design/naming.md) — the naming conventions and
  the full list of exported identifiers.
- [`docs/design/api.md`](design/api.md) — the API, narratively.
- [`examples/`](../examples) — the examples, one per feature area.
