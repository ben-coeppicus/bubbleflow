# tapes/_base.tape
#
# Shared terminal configuration for every bubbleflow recording.
# Every tape starts with `Source _base.tape`.
#
# The terminal size is set in CELLS (not pixels) because bubbleflow's
# coordinate system is cells. A cell-sized terminal is exactly reproducible;
# a pixel-sized one depends on the font metrics of the rendering machine.
#
# See docs/design/recording.md.

Output docs/assets/_placeholder.gif

Set Shell "bash"
Set FontSize 18
Set FontFamily "JetBrains Mono"
Set Theme "Catppuccin Frappe"

# 120x40 cells — the same canvas the library's performance benchmark uses.
Set Columns 120
Set Rows 40

Set Padding 20
Set Margin 20
Set MarginFill "#1E1E2E"
Set BorderRadius 8
Set WindowBar Colorful

# A blinking cursor makes every frame differ and breaks transcript
# reproducibility.
Set CursorBlink false

# Fast enough to keep the GIF short, slow enough to follow.
Set TypingSpeed 50ms
Set Framerate 30
