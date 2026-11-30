# tapes/keyboard.tape
#
# The keyboard model: cycling the focus and nudging the focused node.
#
# Demonstrates REQ-KEYS-004, REQ-KEYS-005, REQ-KEYS-006.

Output docs/assets/keyboard.gif
Output testdata/tapes/keyboard.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene keyboard"
Enter
Wait+Screen /Focus me/
Show

# Cycle the focus forwards, then backwards.
Tab
Sleep 300ms
Tab
Sleep 300ms
Shift+Tab
Sleep 500ms

# Nudge the focused node.
Right
Sleep 300ms
Down
Sleep 1s
