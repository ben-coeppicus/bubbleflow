# tapes/drag-node.tape
#
# Moving a node.
#
# The gesture itself is a pointer drag, which VHS cannot record. The tape
# therefore shows the keyboard equivalent: the arrow keys nudge the focused
# node by one cell (REQ-KEYS-006), and the edge follows it.
#
# Demonstrates REQ-INPUT-021, REQ-INPUT-022.

Output docs/assets/drag-node.gif
Output testdata/tapes/drag-node.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene drag"
Enter
Wait+Screen /Drag me/
Show

# Focus the node.
Tab
Sleep 300ms

# Move it four cells to the right.
Right 4
Sleep 1s
