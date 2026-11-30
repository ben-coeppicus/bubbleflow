# tapes/resize.tape
#
# Resizing a node.
#
# The gesture itself is a pointer drag on a resize corner, which VHS cannot
# record. The tape therefore shows the keyboard equivalent: the resize key
# turns the arrow keys into a resize of the focused node.
#
# Demonstrates REQ-INPUT-100, REQ-INPUT-103.

Output docs/assets/resize.gif
Output testdata/tapes/resize.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene resize"
Enter
Wait+Screen /Resize me/
Show

# Focus the node and turn the resize mode on.
Tab
Sleep 300ms
Type "s"
Sleep 500ms

# Make it bigger.
Right 4
Sleep 300ms
Down 2
Sleep 1s
