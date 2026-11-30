# tapes/toolbars.tape
#
# A node toolbar and an edge toolbar.
#
# A toolbar appears for the selected element, the way Svelte Flow's
# `<NodeToolbar/>` and `<EdgeToolbar/>` do.
#
# Demonstrates REQ-RENDER-062.

Output docs/assets/toolbars.gif
Output testdata/tapes/toolbars.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene toolbars"
Enter
Wait+Screen /Toolbar/
Show

# Select the node: its toolbar appears above it.
Tab
Sleep 300ms
Enter
Sleep 1s

# Select the edge: its toolbar appears on the path.
Tab
Sleep 300ms
Tab
Sleep 300ms
Enter
Sleep 1s
