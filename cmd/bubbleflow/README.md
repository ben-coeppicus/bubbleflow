# `bubbleflow` — the CLI

```sh
go install github.com/ben-coeppicus/bubbleflow/cmd/bubbleflow@latest
```

| Command | What it does |
| --- | --- |
| `bubbleflow demo` | Run the built-in demo editor. |
| `bubbleflow render <file>` | Render a flow file to the terminal. |
| `bubbleflow serve --addr` | Serve the editor over SSH. |

## `demo`

Runs the demo pipeline. Drag the nodes, connect them, select them and delete
them; press `?` for the key bindings.

## `render`

```sh
bubbleflow render pipeline.json --cols 120 --rows 40 --theme dark
```

There is a sample to try it on:

```sh
bubbleflow render examples/flows/ci-pipeline.json
```

The file is a JSON description of a graph. The graph is framed to fit the
canvas, so the output shows the whole flow whatever its coordinates.

```json
{
  "nodes": [
    {
      "id": "build",
      "type": "service",
      "label": "Build",
      "position": { "x": 26, "y": 0 },
      "width": 20,
      "height": 3
    }
  ],
  "edges": [
    { "id": "checkout-build", "source": "checkout", "target": "build" }
  ]
}
```

Every field except `id`, `position`, `source` and `target` is optional. The
format is deliberately not a save file: it holds no viewport, no selection and
no history, so two files that describe the same graph are byte-identical and
diff cleanly.

The format is a public package — [`flowfile`](https://pkg.go.dev/github.com/ben-coeppicus/bubbleflow/flowfile) —
so a host can read and write it too:

```go
f, err := flowfile.Load("pipeline.json")
if err != nil {
	return err
}
if err := f.Apply(store); err != nil {
	return err
}
```

## `serve`

```sh
bubbleflow serve --addr localhost:2323
ssh localhost -p 2323
```

Each connection gets its own graph.

**The server has no authentication.** Anyone who can reach the address can
use the editor. It binds to `localhost` for that reason — pass `--addr` to
listen elsewhere, and only do so on a network you trust.

The server is built on [Wish](https://github.com/charmbracelet/wish), which
runs one Bubble Tea program per connection. The session's terminal size
arrives as a `tea.WindowSizeMsg` exactly as it does locally, so the canvas
logic is unchanged over SSH.

The server's host key is an Ed25519 key at `~/.ssh/bubbleflow_ed25519`,
created on first use and reused afterwards.
