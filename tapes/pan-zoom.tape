# tapes/pan-zoom.tape
#
# Zooming the viewport.
#
# Panning is a pointer drag on the canvas, which VHS cannot record, so the
# tape shows the zoom half of the pair: the zoom keys, which are bound to
# "+" and "-".
#
# Demonstrates REQ-VIEW-030, REQ-VIEW-040.

Output docs/assets/pan-zoom.gif
Output testdata/tapes/pan-zoom.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene pan-zoom"
Enter
Wait+Screen /Pan me/
Show

# Zoom in.
Type "+"
Sleep 300ms
Type "+"
Sleep 500ms

# Zoom back out.
Type "-"
Sleep 300ms
Type "-"
Sleep 1s
