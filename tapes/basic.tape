# tapes/basic.tape
#
# The basic graph: two nodes and an edge, drawn on the canvas.
#
# Demonstrates REQ-MODEL-001 and REQ-RENDER-020.

Output docs/assets/basic.gif
Output testdata/tapes/basic.ascii

Require go

Source _base.tape

Hide
Type "go build -o .tapes/showcase ./examples/showcase && echo BUILD_OK"
Enter
Wait+Line /BUILD_OK/
Show

Type "./.tapes/showcase -scene basic"
Enter
Wait+Screen /Hello/

# Frame the whole graph.
Type "1"
Sleep 1s
