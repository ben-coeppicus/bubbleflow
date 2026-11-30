# tapes/panels.tape
#
# The standard panels: the help bar, the inspector and the palette.
#
# Demonstrates REQ-CHROME-022.

Output docs/assets/panels.gif
Output testdata/tapes/panels.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene panels"
Enter
Wait+Screen /Panels/
Show

# Focus a node, so the inspector has something to show.
Tab
Sleep 1s
