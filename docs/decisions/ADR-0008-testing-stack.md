# ADR-0008 — Testing stack: x/exp/golden, x/exp/teatest/v2 and x/vt

- **Status:** Accepted
- **Date:** 2026-11-30
- **Deciders:** bencoeppicus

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

### Golden files: `charm.land/x/exp/golden`

```go
golden.RequireEqual(tb, out)             // compare with testdata/*.golden
golden.RequireEqualEscape(tb, out, true) // escape ANSI so goldens are diffable
```

The `-update` flag regenerates goldens.

We use `RequireEqualEscape` for the render tests, because a golden full of raw
escape bytes is unreviewable. The escaped form shows the intended colours as
readable markers.

### Integration tests: `charm.land/x/exp/teatest/v2`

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

### Screen-level assertions: `charm.land/x/vt`

`x/vt` is a VT emulator with a screen buffer. We use it to assert on the
*emulated screen contents* (which runes are at which cells) rather than on raw
ANSI bytes. This gives far more robust assertions: "cell (10, 5) contains `┐`"
rather than "the output contains `\x1b[1;31m┐\x1b[0m`".

### Pure-function requirement

The renderer shall remain a pure function of (store snapshot, canvas size, theme)
so that golden tests are deterministic. This is a hard constraint on the design
of `render.Renderer`.

## Consequences

- No hand-rolled golden helper or test harness.
- Test dependencies are Charm libraries, consistent with the rest of the stack.
- `x/vt` adds a heavier dependency, but it is test-only and gives us
  screen-level assertions that are worth it.
- The renderer must not depend on wall-clock time, randomness, or global state;
  animated edges take the animation phase as an explicit parameter.
