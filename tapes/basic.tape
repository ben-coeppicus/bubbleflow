# tapes/basic.tape
#
# The smallest useful bubbleflow graph: two nodes joined by an edge.
#
# Demonstrates REQ-MODEL-001 and REQ-RENDER-020.

Output docs/assets/basic.gif
Output testdata/tapes/basic.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene basic"
Enter
Wait+Screen /Hello/
Show

Sleep 1s
