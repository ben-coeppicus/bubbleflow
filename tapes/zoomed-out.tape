# tapes/zoomed-out.tape
#
# The graph zoomed out past the text threshold, where only the frames are
# drawn.
#
# Demonstrates REQ-RENDER-070, REQ-RENDER-071.

Output docs/assets/zoomed-out.gif
Output testdata/tapes/zoomed-out.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene zoomed-out"
Enter
Wait+Screen /Overview/
Show

# Zoom out past the text threshold.
Type "-"
Sleep 300ms
Type "-"
Sleep 300ms
Type "-"
Sleep 300ms
Type "-"
Sleep 1s
