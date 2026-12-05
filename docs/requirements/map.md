# The map from source file to requirement

Every requirement the code implements is cited by its id in a comment
above the code that implements it, and by the test that checks it. This
table is the reverse index: which file answers which requirement.

It is generated. Rewrite it with:

```sh
go run ./internal/reqmap --write
```

## The implementation

| Source file | Requirements |
| --- | --- |
| `model/animation.go` | `REQ-VIEW-061`, `REQ-VIEW-063` |
| `model/bounds.go` | `REQ-SUB-034`, `REQ-VIEW-022` |
| `model/doc.go` | `REQ-STORE-002` |
| `model/enums.go` | `REQ-CHROME-020`, `REQ-INPUT-044`, `REQ-INPUT-062`, `REQ-MODEL-003`, `REQ-MODEL-019`, `REQ-MODEL-034` |
| `model/events.go` | `REQ-EVENT-001`, `REQ-EVENT-003`, `REQ-EVENT-010`, `REQ-EVENT-021`, `REQ-EVENT-024`, `REQ-EVENT-030`, `REQ-EVENT-031`, `REQ-EVENT-032`, `REQ-EVENT-040`, `REQ-EVENT-042`, `REQ-EVENT-050`, `REQ-EVENT-051`, `REQ-EVENT-052`, `REQ-EVENT-100`, `REQ-INPUT-063`, `REQ-INPUT-082`, `REQ-INPUT-122`, `REQ-STORE-061` |
| `model/geometry.go` | `REQ-MODEL-001`, `REQ-MODEL-002`, `REQ-MODEL-004`, `REQ-VIEW-001`, `REQ-VIEW-002` |
| `model/gesture.go` | `REQ-EVENT-002`, `REQ-STORE-002` |
| `model/input.go` | `REQ-INPUT-001`, `REQ-INPUT-002`, `REQ-INPUT-003`, `REQ-INPUT-122`, `REQ-STORE-041`, `REQ-STORE-042` |
| `model/keymap.go` | `REQ-KEYS-001`, `REQ-KEYS-003`, `REQ-KEYS-011`, `REQ-KEYS-011a`, `REQ-KEYS-014` |
| `model/keymap_check.go` | `REQ-INPUT-005`, `REQ-KEYS-004`, `REQ-KEYS-006` |
| `model/keys.go` | `REQ-KEYS-006`, `REQ-KEYS-011` |
| `model/layout.go` | `REQ-OUT-001` |
| `model/node.go` | `REQ-EVENT-002`, `REQ-INPUT-013`, `REQ-MODEL-010`, `REQ-MODEL-012`, `REQ-MODEL-014`, `REQ-MODEL-019`, `REQ-MODEL-034`, `REQ-MODEL-035`, `REQ-STORE-002`, `REQ-SUB-002` |
| `model/path.go` | `REQ-RENDER-031a`, `REQ-RENDER-039` |
| `model/selection.go` | `REQ-STORE-002` |
| `model/subflow.go` | `REQ-MODEL-003`, `REQ-MODEL-018`, `REQ-MODEL-022`, `REQ-MODEL-023`, `REQ-RENDER-027`, `REQ-RENDER-034`, `REQ-SUB-001`, `REQ-SUB-002`, `REQ-SUB-003`, `REQ-SUB-012`, `REQ-SUB-013`, `REQ-SUB-031` |
| `engine/animation.go` | `REQ-VIEW-060`, `REQ-VIEW-062`, `REQ-VIEW-063` |
| `engine/autopan.go` | `REQ-INPUT-140`, `REQ-INPUT-141`, `REQ-INPUT-142`, `REQ-VIEW-063` |
| `engine/chrome.go` | `REQ-CHROME-012`, `REQ-CHROME-013`, `REQ-CHROME-015` |
| `engine/connect.go` | `REQ-EVENT-004`, `REQ-EVENT-041`, `REQ-EVENT-051`, `REQ-EVENT-100`, `REQ-INPUT-060`, `REQ-INPUT-062`, `REQ-INPUT-063`, `REQ-INPUT-064`, `REQ-INPUT-066`, `REQ-INPUT-068`, `REQ-INPUT-080`, `REQ-INPUT-081`, `REQ-INPUT-082` |
| `engine/doc.go` | `REQ-STORE-001`, `REQ-STORE-002`, `REQ-STORE-003`, `REQ-STORE-004` |
| `engine/drag.go` | `REQ-EVENT-020`, `REQ-INPUT-004`, `REQ-INPUT-020`, `REQ-INPUT-021`, `REQ-INPUT-022`, `REQ-INPUT-023`, `REQ-INPUT-024`, `REQ-MODEL-021`, `REQ-MODEL-023`, `REQ-SUB-020`, `REQ-SUB-031`, `REQ-VIEW-050`, `REQ-VIEW-051`, `REQ-VIEW-052` |
| `engine/hit.go` | `REQ-INPUT-010`, `REQ-INPUT-013`, `REQ-INPUT-014`, `REQ-INPUT-080`, `REQ-INPUT-100`, `REQ-QUAL-014`, `REQ-SUB-012`, `REQ-SUB-030` |
| `engine/interaction.go` | `REQ-CHROME-012`, `REQ-CHROME-013`, `REQ-EVENT-004`, `REQ-EVENT-005`, `REQ-EVENT-021`, `REQ-INPUT-001`, `REQ-INPUT-002`, `REQ-INPUT-003`, `REQ-INPUT-004`, `REQ-INPUT-015`, `REQ-INPUT-026`, `REQ-INPUT-042`, `REQ-INPUT-067`, `REQ-INPUT-121`, `REQ-INPUT-122`, `REQ-INPUT-130`, `REQ-INPUT-131`, `REQ-KEYS-009`, `REQ-KEYS-013`, `REQ-STORE-041`, `REQ-STORE-042`, `REQ-VIEW-040`, `REQ-VIEW-041`, `REQ-VIEW-043`, `REQ-VIEW-044` |
| `engine/keyboard.go` | `REQ-CHROME-012`, `REQ-EVENT-004`, `REQ-EVENT-091`, `REQ-INPUT-067`, `REQ-KEYS-002`, `REQ-KEYS-005`, `REQ-KEYS-006` |
| `engine/keyboard_modes.go` | `REQ-EVENT-004`, `REQ-KEYS-011a`, `REQ-QUAL-030`, `REQ-QUAL-042` |
| `engine/layout.go` | `REQ-OUT-001` |
| `engine/options.go` | `REQ-EVENT-001`, `REQ-INPUT-024`, `REQ-INPUT-062`, `REQ-INPUT-121`, `REQ-INPUT-122`, `REQ-MODEL-021`, `REQ-STORE-001`, `REQ-STORE-007`, `REQ-VIEW-003`, `REQ-VIEW-006`, `REQ-VIEW-013`, `REQ-VIEW-014`, `REQ-VIEW-050` |
| `engine/pan.go` | `REQ-EVENT-070`, `REQ-EVENT-071`, `REQ-INPUT-040`, `REQ-INPUT-041`, `REQ-INPUT-042`, `REQ-INPUT-043`, `REQ-VIEW-032` |
| `engine/quit.go` | `REQ-KEYS-014` |
| `engine/resize.go` | `REQ-INPUT-101`, `REQ-INPUT-102`, `REQ-INPUT-103` |
| `engine/select.go` | `REQ-INPUT-043`, `REQ-INPUT-045` |
| `engine/snapshot.go` | `REQ-VIEW-022`, `REQ-VIEW-024` |
| `engine/store.go` | `REQ-EVENT-004`, `REQ-EVENT-010`, `REQ-EVENT-060`, `REQ-EVENT-080`, `REQ-INPUT-067`, `REQ-KEYS-014`, `REQ-MODEL-016`, `REQ-MODEL-022`, `REQ-MODEL-030`, `REQ-MODEL-032`, `REQ-MODEL-040`, `REQ-QUAL-014`, `REQ-STORE-001`, `REQ-STORE-002`, `REQ-STORE-004`, `REQ-STORE-005`, `REQ-STORE-006`, `REQ-STORE-012`, `REQ-STORE-015`, `REQ-STORE-020`, `REQ-STORE-021`, `REQ-STORE-022`, `REQ-STORE-023`, `REQ-STORE-030`, `REQ-STORE-031`, `REQ-STORE-050`, `REQ-STORE-061`, `REQ-SUB-003`, `REQ-SUB-033`, `REQ-VIEW-003`, `REQ-VIEW-004`, `REQ-VIEW-005`, `REQ-VIEW-010`, `REQ-VIEW-011`, `REQ-VIEW-012`, `REQ-VIEW-013`, `REQ-VIEW-015`, `REQ-VIEW-020`, `REQ-VIEW-021`, `REQ-VIEW-022`, `REQ-VIEW-023`, `REQ-VIEW-025`, `REQ-VIEW-026`, `REQ-VIEW-027`, `REQ-VIEW-030`, `REQ-VIEW-031`, `REQ-VIEW-032`, `REQ-VIEW-041`, `REQ-VIEW-060`, `REQ-VIEW-062`, `REQ-VIEW-063` |
| `engine/subflow.go` | `REQ-SUB-021`, `REQ-SUB-022` |
| `engine/text.go` | `REQ-SUB-002` |
| `render/braille.go` | `REQ-RENDER-039` |
| `render/chrome.go` | `REQ-CHROME-017`, `REQ-CHROME-021`, `REQ-CHROME-030`, `REQ-CHROME-031`, `REQ-CHROME-032`, `REQ-CHROME-040`, `REQ-RENDER-062` |
| `render/controls.go` | `REQ-CHROME-010`, `REQ-CHROME-011`, `REQ-CHROME-013`, `REQ-CHROME-016` |
| `render/doc.go` | `REQ-CHROME-042` |
| `render/edges.go` | `REQ-RENDER-031`, `REQ-RENDER-032`, `REQ-RENDER-033`, `REQ-RENDER-036`, `REQ-RENDER-038` |
| `render/glyphs.go` | `REQ-CHROME-016`, `REQ-RENDER-045`, `REQ-RENDER-050` |
| `render/nodes.go` | `REQ-QUAL-043`, `REQ-RENDER-020`, `REQ-RENDER-021`, `REQ-RENDER-022`, `REQ-RENDER-023`, `REQ-RENDER-025`, `REQ-RENDER-026`, `REQ-RENDER-051`, `REQ-RENDER-052`, `REQ-RENDER-053`, `REQ-RENDER-070`, `REQ-SUB-010` |
| `render/options.go` | `REQ-RENDER-044` |
| `render/overlays.go` | `REQ-RENDER-060`, `REQ-RENDER-061` |
| `render/renderer.go` | `REQ-CHROME-001`, `REQ-CHROME-002`, `REQ-CHROME-003`, `REQ-CHROME-004`, `REQ-CHROME-025`, `REQ-CHROME-040`, `REQ-INPUT-100`, `REQ-MODEL-030`, `REQ-QUAL-003`, `REQ-QUAL-012`, `REQ-RENDER-001`, `REQ-RENDER-002`, `REQ-RENDER-003`, `REQ-RENDER-005`, `REQ-RENDER-006`, `REQ-RENDER-010`, `REQ-RENDER-011`, `REQ-RENDER-012`, `REQ-RENDER-013`, `REQ-RENDER-023`, `REQ-RENDER-024`, `REQ-RENDER-030`, `REQ-RENDER-034`, `REQ-RENDER-035`, `REQ-RENDER-037`, `REQ-RENDER-039`, `REQ-RENDER-040`, `REQ-RENDER-044`, `REQ-RENDER-072`, `REQ-RENDER-081`, `REQ-RENDER-082`, `REQ-SUB-011` |
| `render/style.go` | `REQ-RENDER-004` |
| `render/theme.go` | `REQ-CHROME-041`, `REQ-QUAL-031`, `REQ-QUAL-041` |
| `panels/panels.go` | `REQ-CHROME-022`, `REQ-CHROME-023a`, `REQ-CHROME-024`, `REQ-CHROME-025` |
| `tea/input.go` | `REQ-CHROME-011` |
| `tea/model.go` | `REQ-CHROME-023`, `REQ-CHROME-033`, `REQ-EVENT-010`, `REQ-INPUT-120`, `REQ-INPUT-140`, `REQ-KEYS-012`, `REQ-KEYS-014`, `REQ-QUAL-001`, `REQ-QUAL-040`, `REQ-RENDER-083`, `REQ-VIEW-040`, `REQ-VIEW-060` |
| `internal/testutil/golden.go` | `REQ-REC-030`, `REQ-REC-031` |
| `internal/testutil/screen.go` | `REQ-QUAL-010`, `REQ-QUAL-024a`, `REQ-REC-005`, `REQ-REC-030`, `REQ-REC-031`, `REQ-REC-032`, `REQ-REC-033` |
| `.github/workflows/ci.yml` | `REQ-QUAL-025`, `REQ-QUAL-050`, `REQ-QUAL-052`, `REQ-QUAL-053`, `REQ-QUAL-054` |
| `.github/workflows/tapes.yml` | `REQ-REC-010`, `REQ-REC-021` |
| `Taskfile.yaml` | `REQ-QUAL-025`, `REQ-REC-011`, `REQ-REC-023`, `REQ-REC-024`, `REQ-REC-033`, `REQ-REC-041` |
| `tapes/manifest.md` | `REQ-CHROME-001`, `REQ-CHROME-010`, `REQ-CHROME-014`, `REQ-CHROME-022`, `REQ-CHROME-025`, `REQ-EVENT-091`, `REQ-INPUT-020`, `REQ-INPUT-021`, `REQ-INPUT-022`, `REQ-INPUT-043`, `REQ-INPUT-044`, `REQ-INPUT-060`, `REQ-INPUT-068`, `REQ-INPUT-080`, `REQ-INPUT-081`, `REQ-INPUT-100`, `REQ-INPUT-103`, `REQ-KEYS-004`, `REQ-KEYS-005`, `REQ-KEYS-006`, `REQ-KEYS-007`, `REQ-MODEL-001`, `REQ-QUAL-032`, `REQ-REC-001`, `REQ-REC-002`, `REQ-REC-003`, `REQ-REC-004`, `REQ-REC-005`, `REQ-REC-006`, `REQ-REC-007`, `REQ-REC-008`, `REQ-REC-009`, `REQ-REC-010a`, `REQ-REC-011`, `REQ-REC-020`, `REQ-REC-022`, `REQ-REC-040`, `REQ-REC-041`, `REQ-REC-042`, `REQ-RENDER-020`, `REQ-RENDER-031`, `REQ-RENDER-036`, `REQ-RENDER-038`, `REQ-RENDER-062`, `REQ-RENDER-070`, `REQ-RENDER-071`, `REQ-SUB-001`, `REQ-SUB-010`, `REQ-SUB-011`, `REQ-SUB-020`, `REQ-VIEW-020`, `REQ-VIEW-025`, `REQ-VIEW-030`, `REQ-VIEW-040` |
| `docs/design/api-stability.md` | `REQ-EVENT-004`, `REQ-MODEL-002`, `REQ-QUAL-030`, `REQ-QUAL-060`, `REQ-QUAL-061`, `REQ-RENDER-002`, `REQ-STORE-001`, `REQ-STORE-003`, `REQ-STORE-004` |
| `docs/design/architecture.md` | `REQ-QUAL-055` |

## The tests

| Test file | Requirements |
| --- | --- |
| `model/change_test.go` | `REQ-QUAL-020` |
| `model/example_test.go` | `REQ-QUAL-052`, `REQ-SUB-001` |
| `model/geometry_test.go` | `REQ-QUAL-020` |
| `model/keymap_test.go` | `REQ-KEYS-014` |
| `model/keys_test.go` | `REQ-KEYS-004` |
| `model/node_test.go` | `REQ-MODEL-011`, `REQ-MODEL-013` |
| `model/path_test.go` | `REQ-QUAL-020`, `REQ-QUAL-024` |
| `engine/animation_test.go` | `REQ-VIEW-060`, `REQ-VIEW-061`, `REQ-VIEW-062` |
| `engine/autopan_test.go` | `REQ-INPUT-140` |
| `engine/benchmark_test.go` | `REQ-QUAL-011` |
| `engine/chrome_test.go` | `REQ-CHROME-014` |
| `engine/collections_test.go` | `REQ-MODEL-040`, `REQ-STORE-011`, `REQ-STORE-013`, `REQ-STORE-015`, `REQ-STORE-023` |
| `engine/connect_test.go` | `REQ-EVENT-041`, `REQ-EVENT-043`, `REQ-INPUT-061`, `REQ-INPUT-065`, `REQ-INPUT-067`, `REQ-MODEL-017`, `REQ-MODEL-030`, `REQ-MODEL-031`, `REQ-STORE-014`, `REQ-STORE-040` |
| `engine/drag_test.go` | `REQ-INPUT-022`, `REQ-INPUT-023`, `REQ-INPUT-025`, `REQ-MODEL-021`, `REQ-SUB-031` |
| `engine/errors_test.go` | `REQ-EVENT-011`, `REQ-STORE-004`, `REQ-STORE-004a`, `REQ-STORE-050`, `REQ-STORE-051` |
| `engine/events_test.go` | `REQ-EVENT-004`, `REQ-EVENT-022`, `REQ-EVENT-023`, `REQ-EVENT-061`, `REQ-EVENT-090`, `REQ-EVENT-091` |
| `engine/fuzz_test.go` | `REQ-MODEL-040`, `REQ-QUAL-001`, `REQ-QUAL-002`, `REQ-STORE-014` |
| `engine/hit_test.go` | `REQ-INPUT-010`, `REQ-INPUT-011`, `REQ-INPUT-012`, `REQ-INPUT-013`, `REQ-INPUT-014` |
| `engine/interaction_test.go` | `REQ-INPUT-130`, `REQ-KEYS-013`, `REQ-QUAL-020` |
| `engine/keyboard_test.go` | `REQ-KEYS-003`, `REQ-KEYS-004`, `REQ-KEYS-006`, `REQ-KEYS-007`, `REQ-KEYS-010`, `REQ-KEYS-011`, `REQ-STORE-023` |
| `engine/options_test.go` | `REQ-KEYS-003`, `REQ-STORE-001` |
| `engine/pan_test.go` | `REQ-INPUT-041`, `REQ-INPUT-042`, `REQ-VIEW-040`, `REQ-VIEW-041`, `REQ-VIEW-042`, `REQ-VIEW-043` |
| `engine/quality_test.go` | `REQ-CHROME-012`, `REQ-QUAL-030`, `REQ-QUAL-031`, `REQ-QUAL-040` |
| `engine/resize_test.go` | `REQ-INPUT-100` |
| `engine/select_test.go` | `REQ-INPUT-020`, `REQ-INPUT-044`, `REQ-INPUT-046`, `REQ-KEYS-006`, `REQ-KEYS-008`, `REQ-MODEL-040`, `REQ-STORE-010`, `REQ-STORE-022` |
| `engine/snapshot_test.go` | `REQ-STORE-002` |
| `engine/soak_test.go` | `REQ-QUAL-013`, `REQ-QUAL-014` |
| `engine/store_test.go` | `REQ-EVENT-002`, `REQ-MODEL-016`, `REQ-MODEL-032`, `REQ-QUAL-004`, `REQ-QUAL-020`, `REQ-STORE-002`, `REQ-STORE-004b`, `REQ-STORE-006`, `REQ-STORE-021`, `REQ-STORE-060` |
| `engine/subflow_test.go` | `REQ-SUB-004`, `REQ-SUB-031`, `REQ-SUB-032` |
| `engine/validation_test.go` | `REQ-MODEL-003`, `REQ-MODEL-012`, `REQ-MODEL-014`, `REQ-MODEL-015`, `REQ-MODEL-023`, `REQ-MODEL-041` |
| `engine/viewport_test.go` | `REQ-STORE-030`, `REQ-VIEW-004`, `REQ-VIEW-021`, `REQ-VIEW-022`, `REQ-VIEW-031` |
| `render/benchmark_test.go` | `REQ-QUAL-010`, `REQ-QUAL-012` |
| `render/chrome_test.go` | `REQ-CHROME-017`, `REQ-QUAL-023` |
| `render/controls_test.go` | `REQ-CHROME-010`, `REQ-CHROME-013`, `REQ-CHROME-016`, `REQ-CHROME-041` |
| `render/culling_test.go` | `REQ-QUAL-012`, `REQ-RENDER-080` |
| `render/edges_test.go` | `REQ-MODEL-033`, `REQ-VIEW-016` |
| `render/golden_test.go` | `REQ-QUAL-021`, `REQ-RENDER-070`, `REQ-RENDER-071` |
| `render/nodes_test.go` | `REQ-MODEL-017`, `REQ-MODEL-020` |
| `render/renderer_test.go` | `REQ-MODEL-031`, `REQ-RENDER-023`, `REQ-RENDER-081` |
| `panels/panels_test.go` | `REQ-CHROME-024`, `REQ-KEYS-013` |
| `tea/chrome_test.go` | `REQ-CHROME-011`, `REQ-INPUT-122` |
| `tea/integration_test.go` | `REQ-KEYS-006`, `REQ-QUAL-022` |
| `tea/model_test.go` | `REQ-VIEW-060` |
| `tea/snapshot_test.go` | `REQ-CHROME-010`, `REQ-REC-021a`, `REQ-REC-030` |
| `internal/testutil/golden_test.go` | `REQ-REC-031` |

## Requirements with no citation

None: every requirement is cited.
