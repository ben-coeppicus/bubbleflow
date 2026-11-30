# tapes/export-text.tape
#
# The graph as plain text.
#
# This is the terminal's answer to the accessibility tree: a text dump that
# is readable by a screen reader, diffable and loggable (REQ-QUAL-032).
#
# The scene is not a screen — the program prints the text tree and exits.
#
# Demonstrates REQ-QUAL-032.

Output docs/assets/export-text.gif
Output testdata/tapes/export-text.ascii

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene export-text"
Enter
Wait+Screen /Build/
Show
Sleep 1s
