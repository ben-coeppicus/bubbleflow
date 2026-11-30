# ADR-0008 — Testing stack: x/exp/golden, x/exp/teatest/v2 and x/vttest

- **Status:** Accepted
- **Date:** 2026-11-30
- **Deciders:** ben-coeppicus

## Context

We have three kinds of test to write:

1. **Unit tests** for the engine — geometry, store mutations, the gesture state
   machine. These need no terminal at all.
2. **Render tests** — "does this graph produce this picture?" These need golden
   files.
3. **Integration tests** — "when the user presses these keys in this order, does
   the app end up in this state?" These need to drive a Bubble Tea program.

We had planned to hand-roll a golden-file helper and a test harness. The Charm
ecosystem provides both.

## Decision

### Golden files: `github.com/charmbracelet/x/exp/golden`

```go
golden.RequireEqual(tb, out)             // compare with testdata/*.golden
```

The `-update` flag regenerates goldens.

`RequireEqual` escapes ANSI sequences when it *reports* a difference, so a
failing golden is readable in a terminal and reviewable in a pull request
while the golden file itself holds the raw bytes.

> The `charm.land/x/…` vanity paths are not declared by the `x/` modules: the
> import path is `github.com/charmbracelet/x/exp/golden`.

### Integration tests: `github.com/charmbracelet/x/exp/teatest/v2`

```go
tm := teatest.NewTestModel(t, model, teatest.WithInitialTermSize(120, 40))
tm.Send(msg)
tm.Type("hello")
tm.WaitFinished(t)
final := tm.FinalModel(t)
out := tm.FinalOutput(t)
```

`teatest` drives a real `tea.Program` with synthetic input, so our tests exercise
the actual Bubble Tea integration, not a mock of it.

### Screen-level assertions: `github.com/charmbracelet/x/vttest`

`x/vttest` is a **pseudo-terminal with a VT emulator behind it**: a program
under test believes it is talking to a terminal, while the test inspects the
resulting screen.

```go
term, err := vttest.NewTerminal(t, 120, 40)
require.NoError(t, err)

cmd := exec.Command("go", "run", "./examples/workflow")
require.NoError(t, term.Start(cmd))

term.SendText("\x1b[C") // right arrow
snap := term.Snapshot()
```

`Snapshot` is a JSON document of every cell's content, style and link, plus
the cursor position, the alt-screen flag and the terminal modes. Assertions
are made on the **cell grid**, not on the bytes the program happened to
write: "cell (10, 5) contains `┐`" rather than "the output contains
`\x1b[1;31m┐\x1b[0m`". `term.Image()` renders the screen to a PNG, which is
what the test helper writes to `testdata/failures/` when an assertion fails.

`x/vttest` builds on `charm.land/x/vt`, the VT emulator itself. We depend on
`x/vttest`, not on `x/vt` directly: `x/vt` is the screen buffer, and the
pseudo-terminal is what lets a program believe it has a terminal.

### Pure-function requirement

The renderer shall remain a pure function of (store snapshot, canvas size, theme)
so that golden tests are deterministic. This is a hard constraint on the design
of `render.Renderer`.

## Consequences

- No hand-rolled golden helper or test harness.
- Test dependencies are Charm libraries, consistent with the rest of the stack.
- `x/vttest` adds a heavier dependency, but it is test-only and gives us
  screen-level assertions that are worth it.
- The renderer must not depend on wall-clock time, randomness, or global state;
  animated edges take the animation phase as an explicit parameter.

## Revision log

| Version | Date | Change |
| --- | --- | --- |
| v0.1 | 2026-11-30 | Initial decision. |
| v0.2 | 2026-11-30 | Screen-level assertions move from `charm.land/x/vt` to `charm.land/x/vttest`. Batch 11 specifies `vttest.NewTerminal`, `Snapshot` and `Image`, which are the APIs the screen-snapshot tests need; `x/vt` alone is the emulator behind them. |
