# tapes/connect.tape
#
# Connecting two nodes.
#
# The gesture itself is a pointer drag from handle to handle, which VHS
# cannot record. The tape therefore shows the keyboard equivalent: the
# connect key starts a connection on the focused node, and the same key
# completes it on the next focused node.
#
# Demonstrates REQ-INPUT-060, REQ-INPUT-068.

Output docs/assets/connect.gif
Output testdata/tapes/connect.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene connect"
Enter
Wait+Screen /Connect from/
Show

# Focus the source node and start a connection.
Tab
Sleep 300ms
Type "c"
Sleep 500ms

# Move the focus to the target node and finish the connection.
Tab
Sleep 300ms
Type "c"
Sleep 1s
