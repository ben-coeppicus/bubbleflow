# Batch 09 — Quality, performance & accessibility

**Status:** Agreed v1.0
**Area:** `QUAL`

The non-functional bar: speed, correctness, testing, accessibility, compatibility
and hygiene.

---

## 1. Correctness

### REQ-QUAL-001 — No panics from host input

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall never panic as a result of host input, malformed graphs, or out-of-range coordinates. |
| **Rationale** | A TUI that crashes mid-gesture loses the user's work and looks broken. |
| **Acceptance** | A fuzz test feeding arbitrary pointer events, key names and graph mutations produces no panic. |
| **Edge cases** | A nil `*Store` used by the adapter returns an error rather than panicking. |

### REQ-QUAL-002 — Invariants hold

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The structural invariants of REQ-MODEL-040 shall hold after every operation. |
| **Rationale** | Invariants are the library's internal contract; a test suite asserts them after each mutation. |
| **Acceptance** | A property-based test asserts the invariants after a randomised sequence of operations. |

### REQ-QUAL-003 — Determinism

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Given the same snapshot, size and theme, the renderer shall produce byte-identical output. |
| **Rationale** | Determinism is what makes golden tests meaningful (ADR-0008). |
| **Acceptance** | Rendering the same snapshot twice yields identical strings. |
| **Edge cases** | Animated edges take the phase as a parameter, so even they are deterministic. |

### REQ-QUAL-004 — No hidden global state

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | All state shall live in the `Store`, the `Renderer` or the caller's scope. The library shall use no package-level mutable variables. |
| **Rationale** | Global state makes concurrent use and testing impossible. |
| **Acceptance** | Two stores in one process behave independently. |

---

## 2. Performance

### REQ-QUAL-010 — The frame budget

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A full render of 500 nodes and 500 edges at 120×40 cells shall complete in under 16 ms at the 95th percentile, measured on a 2020-era laptop. |
| **Rationale** | 16 ms is a 60 fps frame. This is the target that keeps the editor feeling live. |
| **Acceptance** | A benchmark in the repository reports the figure. |
| **Edge cases** | The measurement excludes the terminal's own write-out time, which we do not control. |

### REQ-QUAL-011 — Interaction latency

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The engine shall process a pointer event within 1 ms of receiving it, excluding rendering. |
| **Rationale** | Input handling must not be the bottleneck during a drag. |
| **Acceptance** | A drag of 500 nodes updates the model in under 1 ms per event. |

### REQ-QUAL-012 — Culling is on by default

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Elements outside the canvas shall not be rendered. |
| **Rationale** | REQ-RENDER-080. |
| **Acceptance** | Rendering cost scales with *visible* elements, not total elements. |

### REQ-QUAL-013 — Memory is bounded

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | A long-running session shall not grow the heap without bound. Per-frame allocations shall be reused where practical. |
| **Rationale** | A TUI that leaks is a TUI that dies. |
| **Acceptance** | A soak test running 10 000 frames shows no unbounded growth. |
| **Edge cases** | The edge path cache is bounded by the number of edges. |

### REQ-QUAL-014 — Cached paths are invalidated correctly

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The edge path cache shall be invalidated when the edge, its endpoints, or the viewport changes, and never serve a stale path. |
| **Rationale** | A stale path is a correctness bug that looks like a rendering bug. |
| **Acceptance** | Moving a node updates the edge's rendered path in the same frame. The cache lives in the store, not in the renderer: the renderer is a pure function of the snapshot (ADR-0008), and it recomputes the paths it draws. |

---

## 3. Testing

### REQ-QUAL-020 — Unit tests

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Geometry, the store, the change model, the path maths and the gesture state machine shall have unit tests. |
| **Rationale** | These are the parts with subtle logic. |
| **Acceptance** | The gesture state machine is tested by table-driven tests over synthetic pointer events. |

### REQ-QUAL-021 — Golden tests

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Every built-in node type, edge type, theme and overlay shall have a golden-file test. |
| **Rationale** | Rendering regressions are invisible to unit tests. |
| **Acceptance** | Goldens are stored under `testdata/` and regenerated with `-update`. |
| **Notes** | ADR-0008: `x/exp/golden`, with ANSI escaped so the goldens are reviewable. |

### REQ-QUAL-022 — Integration tests

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | At least one end-to-end test shall drive a real Bubble Tea program through synthetic input and assert on the final model and output. |
| **Rationale** | The adapter is where translation bugs live. |
| **Acceptance** | A test creates a graph, drags a node, connects two nodes, and asserts the resulting store state. |
| **Notes** | ADR-0008: `x/exp/teatest/v2`. |

### REQ-QUAL-023 — Screen-level assertions

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | Rendering tests shall assert on emulated screen contents (which rune is at which cell) in addition to golden strings. |
| **Rationale** | Cell-level assertions are far more robust than byte-comparing escape sequences. |
| **Acceptance** | A test asserts that cell (10, 5) contains `┐`. |
| **Notes** | ADR-0008: `charm.land/x/vttest`. |

### REQ-QUAL-024 — Fuzzing

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | The path maths and the change application shall be fuzz-tested. |
| **Rationale** | Geometry code is where infinities and NaNs appear. |
| **Acceptance** | `go test -fuzz` runs without a crash finding. |

### REQ-QUAL-024a — Visual regression

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The test suite shall include cell-level screen snapshot tests and end-to-end VHS tape transcripts, as specified in [batch 11](11-recording-and-visual-testing.md). |
| **Rationale** | A graph editor is visual. Unit tests cannot see the screen; the recording and snapshot tiers can. |
| **Acceptance** | See REQ-REC-001…042. |
| **Notes** | Batch 11 holds the full specification; this requirement links it into the quality bar. |

### REQ-QUAL-025 — Coverage

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | The `model`, `engine` and `render` packages shall maintain at least 80 % statement coverage. |
| **Rationale** | A useful bar for a library that others depend on. |

---

## 4. Accessibility

### REQ-QUAL-030 — The keyboard model is complete

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Every action available by pointer shall be available by keyboard. |
| **Rationale** | Terminals are used without a mouse, and a complete keyboard model is also an accessibility win. |
| **Acceptance** | The flow is fully usable with the mouse disabled. |
| **Edge cases** | The help bar lists the available bindings. |

### REQ-QUAL-031 — Focus is always visible

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The keyboard-focused element shall always carry a visible focus indicator. |
| **Rationale** | Without it, keyboard navigation is unusable. |
| **Acceptance** | The focused element is distinguishable at every zoom level, including below the text threshold. |

### REQ-QUAL-032 — The graph is exportable as text

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall provide a function that renders the graph as an indented plain-text tree of nodes and their edges. |
| **Rationale** | A text dump is readable by a screen reader, diffable, loggable, and useful for debugging. It is the terminal's answer to the DOM's accessibility tree. |
| **Acceptance** | `engine.WriteText(w, snapshot)` writes something like: <br>`▸ build [service] <br>`  ▸ deploy [service] <br>`    edges: build → deploy`. |
| **Edge cases** | The output is deterministic and sorted, so it diffs cleanly between runs. |

### REQ-QUAL-033 — No ARIA

| | |
| --- | --- |
| **Level** | Won't |
| **Statement** | The library shall not attempt ARIA roles or screen-reader annotations. |
| **Rationale** | Terminals have no accessibility tree. REQ-QUAL-032 is the meaningful equivalent. |
| **Notes** | Recorded in [10-out-of-scope.md](10-out-of-scope.md) as REQ-OUT-007. |

---

## 5. Compatibility

### REQ-QUAL-040 — Minimum terminal size

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The flow shall render and remain usable at 40×10 cells. |
| **Rationale** | Small terminals are common over SSH. |
| **Acceptance** | At 40×10 the canvas renders, nodes are drawn (clipped as needed), and the keyboard model works. |
| **Edge cases** | Below 40×10 the adapter shall show a resize hint rather than a broken canvas. |

### REQ-QUAL-041 — Colour degradation

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall detect the terminal's colour capability and degrade gracefully to 256-colour, 16-colour or no colour. |
| **Rationale** | Lip Gloss and `colorprofile` handle this; we must not fight it. |
| **Acceptance** | On a monochrome terminal the graph is still legible by shape alone — borders, glyphs and layout carry the information, colour only reinforces it. |
| **Edge cases** | Non-TTY output (piped) uses the no-colour profile. The profile is applied by the writer — Lip Gloss and Bubble Tea both use `colorprofile` — so the library emits ordinary ANSI and does not fight the detection (ADR-0009). |

### REQ-QUAL-042 — The mouse is optional

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | With mouse reporting unavailable or disabled, the flow shall remain fully usable. |
| **Rationale** | Q-10. Many terminals and SSH sessions do not report mouse events. |
| **Acceptance** | `Options.EnableMouse = false` disables all pointer gestures; the keyboard model covers everything. |
| **Edge cases** | The adapter requests `MouseModeCellMotion` only when the mouse is enabled. |

### REQ-QUAL-043 — Unicode fallback

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | The library shall offer an ASCII-only glyph set for terminals that cannot render box-drawing characters. |
| **Rationale** | Some terminals (and some SSH clients) mangle Unicode. |
| **Acceptance** | `Options.GlyphSet = GlyphSetASCII` renders `+`, `-`, `|` instead of `╭`, `─`, `│`. |
| **Edge cases** | The ASCII set uses `.` for the background pattern and `>` for markers. |

---

## 6. Hygiene

### REQ-QUAL-050 — Static analysis is clean

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `gofmt`, `go vet` and `staticcheck` shall report no issues. |
| **Rationale** | A library that other people depend on must be clean. |
| **Acceptance** | CI runs all three. |

### REQ-QUAL-052 — Public API is documented

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | Every exported identifier shall have a doc comment beginning with its name, and each package shall have a package comment with an example. |
| **Rationale** | Godoc is the documentation. |
| **Acceptance** | `go doc ./model` and `go doc ./engine` read well. |

### REQ-QUAL-053 — Continuous integration

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | CI shall run the tests (with the race detector), the benchmarks, and the static analysis on every change. |
| **Rationale** | Standard practice. |

### REQ-QUAL-054 — Race-free

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | `go test -race ./...` shall pass. |
| **Rationale** | REQ-STORE-005. |

### REQ-QUAL-055 — Minimal dependencies

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | The library's dependency graph shall be limited to the Charm libraries listed in ADR-0009. |
| **Rationale** | Every dependency is a maintenance and licensing obligation for our users. |
| **Acceptance** | `go list -deps` shows no unexpected third-party module. |

---

## 7. API stability

### REQ-QUAL-060 — Semantic versioning

| | |
| --- | --- |
| **Level** | Must |
| **Statement** | The library shall follow semantic versioning. Breaking changes to the `model`, `engine` and `render` packages shall require a major version. |
| **Rationale** | Hosts depend on the API. |
| **Acceptance** | CI compares the exported API with the committed baseline in `internal/apidiff/baseline.txt` and fails when it has changed without the baseline being updated. The comparison sees changed signatures, changed struct fields and changed constant values, not only changed names. |
| **Notes** | The policy is written out in [`../../design/api-stability.md`](../../design/api-stability.md). The gate is `go run ./internal/apidiff/cmd/apidiff --check`, and it uses `golang.org/x/exp/apidiff`. |

### REQ-QUAL-061 — Deprecation policy

| | |
| --- | --- |
| **Level** | Should |
| **Statement** | A deprecated identifier shall be marked `// Deprecated:` in its doc comment and kept for at least one minor release. |
| **Rationale** | Gives hosts time to migrate. |
| **Acceptance** | The policy is written out in [`../../design/api-stability.md`](../../design/api-stability.md), and every deprecated identifier in the library carries the marker. |

---

## 8. Traceability

| Requirement | Svelte Flow equivalent |
| --- | --- |
| REQ-QUAL-001…004 | (new — our quality bar) |
| REQ-QUAL-010…014 | `onlyRenderVisibleElements` |
| REQ-QUAL-020…025 | (new) |
| REQ-QUAL-024a | (new — see batch 11) |
| REQ-QUAL-030 | `disableKeyboardA11y` (inverted: keyboard is mandatory) |
| REQ-QUAL-031 | focus management |
| REQ-QUAL-032 | (new — the accessibility tree's equivalent) |
| REQ-QUAL-033 | `ariaLabel`, `ariaRole`, `<A11yDescriptions/>` |
| REQ-QUAL-040…043 | (new) |
| REQ-QUAL-050…055 | (new) |
| REQ-QUAL-060…061 | (new) |

---

## 9. Confirmed defaults

Confirmed 2026-11-30.

| Item | Value |
| --- | --- |
| Frame budget | 16 ms p95 @ 500 nodes / 500 edges, 120×40 cells |
| Interaction latency | 1 ms per pointer event |
| Minimum terminal | 40×10 cells |
| Coverage floor | 80 % statements in `model`, `engine` and `render` |
| Default glyph set | Unicode box-drawing; ASCII and Nerd Font available |
| Default mouse mode | enabled, degrading gracefully |
| Renderer | pure — no incremental state (ADR-0008) |
| Text export | in scope — `engine.WriteText` |

## 10. Open questions still blocking this batch

None. Every question that touched this batch has been answered (Q-10).

## 11. Revision log

| Version | Date | Change |
| --- | --- | --- |
| v0.1 | 2026-11-30 | Initial batch. Answers incorporated: 500 nodes @ 16 ms; 40×10 minimum terminal; text export included; SVG export out of scope. |
| v0.3 | 2026-11-30 | Defaults confirmed; 80 % coverage floor. |
| v1.0 | 2026-12-01 | The frame budget is met: a render of 500 nodes and 500 edges at 120×40 takes about 10 ms, and a pointer event about 0.7 ms. There are benchmarks, fuzz targets, a property-based invariant test, a soak test and a coverage gate in CI. |
