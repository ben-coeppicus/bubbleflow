# tapes/_base.tape
#
# Shared terminal configuration for every bubbleflow recording.
# Every tape starts with `Source tapes/_base.tape`.
#
# The source path is relative to the repository root, which is where the
# recording runner starts: `vhs tapes/basic.tape` from the root, or
# `docker run -v "$PWD:/vhs" … vhs tapes/basic.tape`. VHS resolves a
# `Source` path against the working directory, and it needs the path to
# contain a slash — `Source _base.tape` is rejected by the parser.
#
# The terminal size is set in CELLS (not pixels) because bubbleflow's
# coordinate system is cells. A cell-sized terminal is exactly reproducible;
# a pixel-sized one depends on the font metrics of the rendering machine.
#
# See docs/design/recording.md.
#
# Note: there is deliberately no `Output` here. Every tape declares its own
# two outputs — a GIF in docs/assets/ and an .ascii transcript in
# testdata/tapes/ — so that the base tape holds settings only.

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

# An empty prompt keeps the shell noise out of the transcripts.
#
# This has to come *after* every `Set`: VHS ignores a `Set` directive that
# appears after another command, and warns that it has done so.
Env PS1 ""

# The pty the application draws on is pinned to the same size.
#
# `Set Columns` and `Set Rows` size the *recorder*: they tell the headless
# browser how large the viewport is, and the browser reports the grid it
# fitted into it. The pty the shell — and with it the application — runs on
# is a different thing, and it can be a column narrower than the grid the
# recorder asked for. The canvas the application draws on is that pty's
# width, and the zoom anchors at the centre of the canvas, so a column
# moves every node in a zoomed frame and the recording stops matching the
# committed transcript.
#
# The command below pins the pty to the size the tape asked for, before the
# application starts (REQ-REC-005).
#
# The typing is hidden, so the command is not in the recording, and the
# empty prompt keeps it out of the transcript.
Hide
Type "stty cols 120 rows 40"
Enter
