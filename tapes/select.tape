# tapes/select.tape
#
# Selecting elements.
#
# The rubber-band selection itself is a pointer drag, which VHS cannot
# record. The tape therefore shows the keyboard equivalent: Enter selects the
# focused element, Ctrl+A selects everything, and Escape clears the
# selection.
#
# Demonstrates REQ-INPUT-043, REQ-INPUT-044.

Output docs/assets/select.gif
Output testdata/tapes/select.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene select"
Enter
Wait+Screen /Select me/
Show

# Focus the first node and select it.
Tab
Sleep 300ms
Enter
Sleep 500ms

# Select everything.
Ctrl+A
Sleep 500ms

# Clear the selection.
Escape
Sleep 1s
