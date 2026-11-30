# tapes/animated.tape
#
# An animated edge: the dash pattern moves along the path.
#
# Demonstrates REQ-RENDER-038.
#
# This tape is recorded for documentation only. An animation depends on the
# clock, so its recording cannot be byte-reproducible: the GIF would differ
# from run to run, and the transcript would differ in the number of frames the
# recorder caught. REQ-REC-020 allows a tape with no golden transcript, and
# the manifest marks this one.

Output docs/assets/animated.gif

Require showcase

Source tapes/_base.tape

# An empty prompt keeps the shell out of the transcript, and keeps
# two runs of the tape byte-identical.
Env PS1 ""


Hide
Type "clear"
Enter
Type "showcase -scene animated"
Enter
Wait+Screen /Animated/
Show

# Let the dashes move.
Sleep 3s
