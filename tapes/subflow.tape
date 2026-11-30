# tapes/subflow.tape
#
# A group containing two nodes, and an edge that leaves the group.
#
# Demonstrates REQ-SUB-001, REQ-SUB-020.

Output docs/assets/subflow.gif
Output testdata/tapes/subflow.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene subflow"
Enter
Wait+Screen /Group/
Show

# Step into the group and back out again.
Tab
Sleep 300ms
Tab
Sleep 300ms
Tab
Sleep 1s
