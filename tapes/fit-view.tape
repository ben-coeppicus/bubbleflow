# tapes/fit-view.tape
#
# Framing the whole graph.
#
# The graph starts too large for the canvas; the fit-view key frames it.
#
# Demonstrates REQ-VIEW-020, REQ-VIEW-025.

Output docs/assets/fit-view.gif
Output testdata/tapes/fit-view.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene fit-view"
Enter
Wait+Screen /Fit me/
Show

# Frame everything.
Type "1"
Sleep 1s
