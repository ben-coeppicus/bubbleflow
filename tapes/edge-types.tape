# tapes/edge-types.tape
#
# The four built-in edge types: bezier, straight, step and smoothstep.
#
# Demonstrates REQ-RENDER-031, REQ-RENDER-036.

Output docs/assets/edge-types.gif
Output testdata/tapes/edge-types.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene edge-types"
Enter
Wait+Screen /Bezier/
Show

# Frame all four edges.
Type "1"
Sleep 1s
