# tapes/delete.tape
#
# Deleting the selection.
#
# Demonstrates REQ-KEYS-007, REQ-EVENT-091.

Output docs/assets/delete.gif
Output testdata/tapes/delete.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene delete"
Enter
Wait+Screen /Delete me/
Show

# Focus the node and select it.
Tab
Sleep 300ms
Enter
Sleep 500ms

# Delete it.
Delete
Sleep 1s
