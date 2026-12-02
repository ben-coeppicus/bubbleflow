# ADR-0020 — The chrome's buttons are sized from their glyphs

- **Status:** Accepted
- **Date:** 2026-12-02
- **Deciders:** ben-coeppicus

## Context

The control stack drew each button as a padded glyph and gave every button the
same hardcoded width of three cells:

```go
content := style.Render(" " + string(button.Glyph) + " ")
// ...
const buttonWidth = 3
```

The lock button's glyph was a padlock emoji, `🔒` (U+1F512), and an emoji is
**East Asian Wide**: two cells. The lock button was therefore drawn four cells
wide while every other button was three, so it stuck out of the space the
renderer had given it and read as a bigger button than the ones above it.

The bug was invisible in the code. The width was a constant and the glyph was a
rune, and nothing anywhere checked that the two agreed: the glyph's width was
a property of Unicode that no part of the renderer knew about.

## Decision

### 1. Every control glyph is one cell wide

The glyph sets use icons rather than emoji:

| Button | Unicode | ASCII | Nerd Font |
| --- | --- | --- | --- |
| Zoom in | `⊕` | `+` | `fa-plus-circle` |
| Zoom out | `⊖` | `-` | `fa-minus-circle` |
| Fit view | `⤢` | `F` | `⤢` |
| Lock | `▣` / `▢` | `L` / `U` | `fa-lock` / `fa-unlock` |

An emoji is rejected for two reasons: it is two cells wide, and it is drawn by
a different font, so it is drawn at a different size — which is the part the
user notices.

The square pair is used for the lock rather than the more common `■`/`□`,
because `□` (U+25A1) is already the square edge marker of the Unicode set, and
a glyph that means two things means nothing.

### 2. A button's width is derived from its glyphs

The width is the widest glyph in the stack plus a cell of padding on each
side. It is not a constant.

A glyph set that uses a wider glyph still produces a button that contains it,
and the whole stack grows to the widest glyph. The layout stays correct
whatever the glyphs are; only the *size* of the stack changes, and that is
visible at a glance rather than a silent overflow.

### 3. The rule is a requirement, and there is a test

REQ-CHROME-016 says the buttons are the same size and that a glyph never
overflows its button. A test walks the three glyph sets and fails if any
control glyph is not exactly one cell wide, so the rule cannot be broken by a
later change to a glyph table.

## Consequences

- The control stack is a column of equal-sized buttons, whatever glyph set is
  in use.
- Adding a two-cell icon to a glyph set grows the stack instead of breaking
  it. The cost is a wider stack, which is the visible kind of wrong.
- The renderer measures the glyphs with `x/ansi`'s `StringWidth`, which it
  already depended on for the text it draws.
- The glyph tables are the only place a control's appearance is decided, which
  is what makes the change a table edit rather than a change to the renderer.
