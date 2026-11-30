# tapes/chrome.tape
#
# The canvas chrome: the dotted background and the zoom controls.
#
# Demonstrates REQ-CHROME-001, REQ-CHROME-010.

Output docs/assets/chrome.gif
Output testdata/tapes/chrome.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene chrome"
Enter
Wait+Screen /Chrome/
Show

# Zoom in, so the background pattern and the controls are both visible.
Type "+"
Sleep 500ms
Type "+"
Sleep 1s
