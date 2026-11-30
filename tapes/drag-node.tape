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

Require go

Source _base.tape

Hide
Type "go build -o .tapes/showcase ./examples/showcase && echo BUILD_OK"
Enter
Wait+Line /BUILD_OK/
Show

Type "./.tapes/showcase -scene drag"
Enter
Wait+Screen /Drag me/

# Focus the node.
Tab
Sleep 300ms

# Move it four cells to the right.
Right 4
Sleep 1s
