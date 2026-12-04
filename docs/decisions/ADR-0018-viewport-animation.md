# ADR-0018 — Viewport animation: duration and easing, driven by the adapter

> **Amended by [ADR-0019](ADR-0019-the-model-and-the-engine.md).** The decision
> stands — the animation is driven by the adapter, and the engine holds no clock
> — but the package that holds the animation state is now `engine`, and
> `core.AdvanceAnimation`, `core.CancelAnimation` and `core.Animation` are methods
> on `engine.Store`.

- **Status:** Accepted
- **Date:** 2026-12-02
- **Deciders:** ben-coeppicus

## Context

`REQ-VIEW-060`…`063` ask for an animated viewport: `FitView` with a
`Duration` moves the viewport over that duration rather than jumping, with
an easing function, and a user gesture cancels the animation.

Two things had to be decided.

**Where does the animation live?** `REQ-VIEW-063` is explicit: the `core`
package shall not implement a timing loop. It exposes the target and the
parameters, and the `tea` adapter drives the interpolation. The reason is
testability: a clock inside `core` would make the engine's behaviour depend
on wall-clock time, and the tests would become flaky.

**What kind of animation is it?** The requirements say `Duration` in
milliseconds and an easing function `func(float64) float64` mapping `[0,1]`
onto `[0,1]`. That is a *timed* animation, not a spring. ADR-0009 listed
`charm.land/harmonica` for "spring animation for viewport transitions", but
a spring has no fixed duration — it settles when it settles — so it cannot
satisfy a `Duration: 200` contract.

## Decision

**The animation is timed and eased, and the engine holds the state while the
adapter drives the clock.**

- `core` holds the animation: the start viewport, the target viewport, the
  duration, the elapsed time and the easing function.
- `core.AdvanceAnimation(dt)` advances it by a duration the caller supplies
  and applies the interpolated viewport. It reports whether the animation is
  still running.
- `core.CancelAnimation()` stops it where it is.
- The `tea` adapter schedules a tick every 16 ms while an animation is
  running, and calls `AdvanceAnimation` with the interval.
- The default easing is smoothstep, `t => t*t*(3-2*t)`.

**`charm.land/harmonica` is not used.** A spring cannot honour a duration,
and the requirement's contract is a duration. ADR-0009's dependency list is
amended accordingly.

**Any viewport change that the animation did not make cancels it.** That
covers a pan, a zoom, a programmatic `SetViewport` and a `FitView` that
starts a new animation. An animation that fights the user is worse than no
animation.

## Alternatives considered

**Harmonica, and a spring instead of a duration.** A spring feels good, and
it settles naturally.

This was rejected because it does not satisfy `Duration: 200`. The host
asked for a duration, and a spring gives no such promise. It also adds a
dependency to the library's core for a feature the requirements marked
optional.

**The animation in `core`, with a `time.Ticker` inside it.** The engine
would move the viewport by itself.

This was rejected by `REQ-VIEW-063`, and rightly: a clock inside the engine
makes it untestable and non-deterministic. The engine would also be moving
the viewport while the host was drawing it.

**The interpolation in the `tea` adapter.** The adapter would read the
target from the store and work out the viewport itself.

This was rejected because the interpolation is pure arithmetic on two
viewports, and it belongs with the model. The adapter's job is to say how
much time has passed; the engine's job is to say where the viewport is now.

## Consequences

- `core` has no timer and no clock in the viewport path. The import graph
  stays clean, and the animation is tested by calling `AdvanceAnimation`
  with a fixed duration.
- `core.Animation()` reports the animation's state, so a host that is not
  the `tea` adapter can drive it itself.
- The engine publishes a change set per frame, so a host that redraws on
  every change sees the animation.
- `FitViewOptions.Duration` and `.Ease`, `FitBoundsOptions.Duration` and
  `.Ease` and `SetCenterOptions.Duration` and `.Ease` are now honoured
  rather than inert.
- ADR-0009's dependency list no longer includes `charm.land/harmonica`.

## Requirements affected

- `REQ-VIEW-060` — implemented.
- `REQ-VIEW-061` — implemented, with smoothstep as the default easing.
- `REQ-VIEW-062` — implemented.
- `REQ-VIEW-063` — implemented: the engine holds the state, the adapter
  drives the ticks.
