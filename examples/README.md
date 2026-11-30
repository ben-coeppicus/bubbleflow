# Examples

Every example is a small, self-contained program. Run one with:

```sh
go run ./examples/<name>
```

| Example | What it shows |
| --- | --- |
| [`basic`](basic) | The smallest useful graph: two nodes, one edge, one frame. |
| [`workflow`](workflow) | A full editor — drag, connect, select, delete — with event handlers. |
| [`subflow`](subflow) | Nested groups: a node that contains other nodes. |
| [`custom-nodes`](custom-nodes) | Registering your own node renderers. |
| [`markdown-node`](markdown-node) | A node whose content is Markdown, rendered with Glamour. |
| [`inspector`](inspector) | The standard panels: help bar, inspector and palette. |
| [`ssh`](ssh) | The editor served over SSH with Wish. |
| [`headless`](headless) | The engine with no terminal at all. |
| [`showcase`](showcase) | The scenes the recordings are made from. |

[`flows/ci-pipeline.json`](flows/ci-pipeline.json) is a sample flow file —
the format `bubbleflow render` reads:

```sh
bubbleflow render examples/flows/ci-pipeline.json
```

## The demo graph

`workflow` and the recordings share one graph, so that a recording of the
demo is a recording of the product:

```
checkout ─┬─▶ build ─┐
          ├─▶ test  ─┼─▶ deploy
          └─▶ lint  ─┘
```

It is a diamond on purpose: fan-out, fan-in, several edges sharing a node,
and a node with more than one outgoing edge.

![The demo graph](../docs/assets/basic.gif)

## The showcase

[`showcase`](showcase) is the program the recordings are made from. Each
scene sets up a graph, a set of options and a viewport, and then waits for
the user; the tapes drive it with synthetic keystrokes.

```sh
go run ./examples/showcase -list              # the scenes
go run ./examples/showcase -scene connect     # one of them
```

It exists because a recording that is made from a one-off script is a
recording of the script. The showcase is the product.

## Embedding

A host that wants to embed the flow in a larger program uses `Model.Handle`
rather than `Model.Update`, so that it can decide what the flow consumes and
what it keeps for itself:

```go
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if handled, cmd := m.flow.Handle(msg); handled {
		return m, cmd
	}
	return m, nil
}
```
