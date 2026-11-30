# tapes/markers.tape
#
# The five marker shapes: arrow, closed arrow, circle, square and diamond.
#
# Demonstrates REQ-RENDER-036.

Output docs/assets/markers.gif
Output testdata/tapes/markers.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene markers"
Enter
Wait+Screen /Arrow/
Show

# Frame all five markers.
Type "1"
Sleep 2s
