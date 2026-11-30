# tapes/multi-select.tape
#
# Selecting more than one element.
#
# The scene rebinds the toggle to Ctrl+Space, because a terminal cannot tell
# Ctrl+Enter from Enter — both arrive as a carriage return. Ctrl+Space
# arrives as NUL, which every terminal delivers.
#
# Demonstrates REQ-INPUT-020, REQ-INPUT-022.

Output docs/assets/multi-select.gif
Output testdata/tapes/multi-select.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene multi-select"
Enter
Wait+Screen /First/
Show

# Focus the first node and add it to the selection.
Tab
Sleep 300ms
Ctrl+Space
Sleep 300ms

# Focus the second node and add it too.
Tab
Sleep 300ms
Ctrl+Space
Sleep 1s
