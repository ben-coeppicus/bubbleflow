# tapes/reconnect.tape
#
# Re-attaching an edge to a different node.
#
# The gesture itself is a pointer drag from an edge's endpoint anchor, which
# VHS cannot record. The tape therefore shows the keyboard equivalent: the
# reconnect key detaches the focused edge's target end, and the same key
# re-attaches it to the next focused node.
#
# Demonstrates REQ-INPUT-080, REQ-INPUT-081.

Output docs/assets/reconnect.gif
Output testdata/tapes/reconnect.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene reconnect"
Enter
Wait+Screen /Reconnect me/
Show

# Focus the edge — the focus cycles through the nodes first, then the edges.
Tab 4
Sleep 300ms

# Detach the edge's target end.
Type "r"
Sleep 500ms

# Move the focus to another node and re-attach it.
Tab 3
Sleep 300ms
Type "r"
Sleep 1s
