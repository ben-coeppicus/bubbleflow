# Recordings

Every feature area of bubbleflow has a recording. Each one is a GIF for the
documentation and an `.ascii» transcript for the regression check, and both
are committed.

The transcript is the accessible equivalent of the GIF: a GIF is opaque to a
screen reader and to a text browser, and the transcript is plain text. It is
shown below every recording, so this page works without seeing a single
frame.

The transcripts are normalised — consecutive identical frames are collapsed —
so that they are readable and so that a difference in how many times the
recorder sampled the screen is not a difference in what was shown. The
canonical form of a transcript is what

```sh
go run ./internal/transcript/cmd/normalise testdata/tapes/basic.ascii
```

prints, and it is what is shown below.

To regenerate them:

```sh
task tapes
```

To check that they have not drifted:

```sh
task check-transcripts
```

This page is generated:

```sh
task recordings
```

The tapes themselves live in [../tapes/](../tapes), and the index of which
recording covers which requirement is in
[../tapes/manifest.md](../tapes/manifest.md).


## The basic graph

Two nodes and an edge, drawn on the canvas.

![The basic graph](assets/basic.gif)

<details>
<summary>The transcript</summary>

```text




    ╭────────────────╮
    │ Hello          │────┐
    ╰────────────────╯    │
                          │
                          │   ╭────────────────╮
                          └───│ World          │
                              ╰────────────────╯

























 +
 -
 ⤢
 🔓

```

</details>


## Moving a node

The focused node is nudged with the arrow keys, and the edge follows it.

![Moving a node](assets/drag-node.gif)

<details>
<summary>The transcript</summary>

```text






          ╭────────────────╮                      ╭────────────────╮
          │ Drag me        │──────────────────────│ Other          │
          ╰────────────────╯                      ╰────────────────╯



























 +
 -
 ⤢
 🔓






          ▪────────────────▪                      ╭────────────────╮
          ○ Drag me        ●──────────────────────│ Other          │
          ▪────────────────▪                      ╰────────────────╯



























 +
 -
 ⤢
 🔓

```

</details>


## Connecting two nodes

The connect key starts a connection on the source node; the same key completes it on the target.

![Connecting two nodes](assets/connect.gif)

<details>
<summary>The transcript</summary>

```text






        ╭────────────────╮                          ╭────────────────╮
        │ Connect from   │                          │ Connect to     │
        ╰────────────────╯                          ╰────────────────╯



























 +
 -
 ⤢
 🔓






        ▪────────────────▪                          ╭────────────────╮
        ○ Connect from   ●                          │ Connect to     │
        ▪────────────────▪                          ╰────────────────╯



























 +
 -
 ⤢
 🔓






        ▪────────────────▪                          ╭────────────────╮
        ○ Connect from   ●                          ○ Connect to     ●
        ▪────────────────▪                          ╰────────────────╯



























 +
 -
 ⤢
 🔓






        ╭────────────────╮                          ▪────────────────▪
        ○ Connect from   ●                          ○ Connect to     ●
        ╰────────────────╯                          ▪────────────────▪



























 +
 -
 ⤢
 🔓






        ╭────────────────╮                          ▪────────────────▪
        │ Connect from   │──────────────────────────○ Connect to     ●
        ╰────────────────╯                          ▪────────────────▪



























 +
 -
 ⤢
 🔓

```

</details>


## Reconnecting an edge

The reconnect key detaches an edge's target end; the same key re-attaches it elsewhere.

![Reconnecting an edge](assets/reconnect.gif)

<details>
<summary>The transcript</summary>

```text






        ╭────────────────╮              ╭────────────────╮              ╭────────────────╮
        │ Reconnect me   │──────────────│ Reconnect to   │              │ Elsewhere      │
        ╰────────────────╯              ╰────────────────╯              ╰────────────────╯



























 +
 -
 ⤢
 🔓






        ╭────────────────╮              ╭────────────────╮              ▪────────────────▪
        │ Reconnect me   │──────────────│ Reconnect to   │              ○ Elsewhere      ●
        ╰────────────────╯              ╰────────────────╯              ▪────────────────▪



























 +
 -
 ⤢
 🔓






        ╭────────────────╮              ╭────────────────╮              ▪────────────────▪
        │ Reconnect me   │──────────────│ Reconnect to   │──────────────○ Elsewhere      ●
        ╰────────────────╯              ╰────────────────╯              ▪────────────────▪



























 +
 -
 ⤢
 🔓

```

</details>


## Selecting elements

Enter selects the focused element, Ctrl+A selects everything, Escape clears the selection.

![Selecting elements](assets/select.gif)

<details>
<summary>The transcript</summary>

```text




      ╭────────────────╮      ╭────────────────╮      ╭────────────────╮
      │ Select me      │      │ Second         │      │ Third          │
      ╰────────────────╯      ╰────────────────╯      ╰────────────────╯





























 +
 -
 ⤢
 🔓




      ▪────────────────▪      ╭────────────────╮      ╭────────────────╮
      ○ Select me      ●      │ Second         │      │ Third          │
      ▪────────────────▪      ╰────────────────╯      ╰────────────────╯





























 +
 -
 ⤢
 🔓




      ▪────────────────▪      ╭────────────────╮      ╭────────────────╮
      ○ Select me      ●      ○ Second         ●      ○ Third          ●
      ▪────────────────▪      ╰────────────────╯      ╰────────────────╯





























 +
 -
 ⤢
 🔓




      ▪────────────────▪      ╭────────────────╮      ╭────────────────╮
      ○ Select me      ●      │ Second         │      │ Third          │
      ▪────────────────▪      ╰────────────────╯      ╰────────────────╯





























 +
 -
 ⤢
 🔓

```

</details>


## Selecting more than one

Ctrl+Space adds the focused element to the selection, and takes it out again.

![Selecting more than one](assets/multi-select.gif)

<details>
<summary>The transcript</summary>

```text




      ╭────────────────╮      ╭────────────────╮      ╭────────────────╮
      │ First          │      │ Second         │      │ Third          │
      ╰────────────────╯      ╰────────────────╯      ╰────────────────╯





























 +
 -
 ⤢
 🔓




      ▪────────────────▪      ╭────────────────╮      ╭────────────────╮
      ○ First          ●      │ Second         │      │ Third          │
      ▪────────────────▪      ╰────────────────╯      ╰────────────────╯





























 +
 -
 ⤢
 🔓




      ╭────────────────╮      ▪────────────────▪      ╭────────────────╮
      ○ First          ●      ○ Second         ●      │ Third          │
      ╰────────────────╯      ▪────────────────▪      ╰────────────────╯





























 +
 -
 ⤢
 🔓

```

</details>


## Deleting the selection

The selected node is deleted, and the focus moves on.

![Deleting the selection](assets/delete.gif)

<details>
<summary>The transcript</summary>

```text




      ╭────────────────╮      ╭────────────────╮
      │ Delete me      │      │ Second         │
      ╰────────────────╯      ╰────────────────╯





























 +
 -
 ⤢
 🔓




      ▪────────────────▪      ╭────────────────╮
      ○ Delete me      ●      │ Second         │
      ▪────────────────▪      ╰────────────────╯





























 +
 -
 ⤢
 🔓




                              ╭────────────────╮
                              │ Second         │
                              ╰────────────────╯





























 +
 -
 ⤢
 🔓

```

</details>


## Zooming the viewport

The zoom keys, which are bound to + and -.

![Zooming the viewport](assets/pan-zoom.gif)

<details>
<summary>The transcript</summary>

```text


    ╭────────────────╮
    │ Pan me         │
    ╰────────────────╯





                              ╭────────────────╮
                              │ Second         │
                              ╰────────────────╯





                                                        ╭────────────────╮
                                                        │ Third          │
                                                        ╰────────────────╯















 +
 -
 ⤢
 🔓
e             │
              │
──────────────╯





                        ╭────────────────────╮
                        │ Second             │
                        │                    │
                        ╰────────────────────╯





                                                       ╭────────────────────╮
                                                       │ Third              │
                                                       │                    │
                                                       ╰────────────────────╯















 +
 -
 ⤢
 🔓





                ╭────────────────────────╮
                │ Second                 │
                │                        │
                ╰────────────────────────╯








                                                      ╭────────────────────────╮
                                                      │ Third                  │
                                                      │                        │
                                                      ╰────────────────────────╯















 +
 -
 ⤢
 🔓
e             │
              │
──────────────╯





                       ╭────────────────────╮
                       │ Second             │
                       │                    │
                       ╰────────────────────╯





                                                       ╭────────────────────╮
                                                       │ Third              │
                                                       │                    │
                                                       ╰────────────────────╯















 +
 -
 ⤢
 🔓


    ╭────────────────╮
    │ Pan me         │
    ╰────────────────╯





                              ╭────────────────╮
                              │ Second         │
                              ╰────────────────╯





                                                        ╭────────────────╮
                                                        │ Third          │
                                                        ╰────────────────╯















 +
 -
 ⤢
 🔓

```

</details>


## Framing the graph

A graph that starts too large for the canvas, framed by the fit-view key.

![Framing the graph](assets/fit-view.gif)

<details>
<summary>The transcript</summary>

```text


    ╭────────────────╮
    │ Fit me         │
    ╰────────────────╯















                                                            ╭────────────────╮
                                                            │ Second         │
                                                            ╰────────────────╯













 +
 -
 ⤢
 🔓


╭──────────────╮
│ Fit me       │
╰──────────────╯













                                                  ╭──────────────╮
                                                  │ Second       │
                                                  ╰──────────────╯













                                                                                                       ╭──────────────╮
                                                                                                       │ Third        │
 +                                                                                                     ╰──────────────╯
 -
 ⤢
 🔓

```

</details>


## The keyboard model

Tab cycles the focus, Shift+Tab goes back, and the arrow keys nudge the focused node.

![The keyboard model](assets/keyboard.gif)

<details>
<summary>The transcript</summary>

```text





        ╭────────────────╮        ╭────────────────╮        ╭────────────────╮
        │ Focus me       │        │ Second         │        │ Third          │
        ╰────────────────╯        ╰────────────────╯        ╰────────────────╯




























 +
 -
 ⤢
 🔓





        ▪────────────────▪        ╭────────────────╮        ╭────────────────╮
        ○ Focus me       ●        │ Second         │        │ Third          │
        ▪────────────────▪        ╰────────────────╯        ╰────────────────╯




























 +
 -
 ⤢
 🔓





        ╭────────────────╮        ▪────────────────▪        ╭────────────────╮
        │ Focus me       │        ○ Second         ●        │ Third          │
        ╰────────────────╯        ▪────────────────▪        ╰────────────────╯




























 +
 -
 ⤢
 🔓





        ▪────────────────▪        ╭────────────────╮        ╭────────────────╮
        ○ Focus me       ●        │ Second         │        │ Third          │
        ▪────────────────▪        ╰────────────────╯        ╰────────────────╯




























 +
 -
 ⤢
 🔓

```

</details>


## Resizing a node

The resize key turns the arrow keys into a resize of the focused node.

![Resizing a node](assets/resize.gif)

<details>
<summary>The transcript</summary>

```text






          ╭────────────────╮                      ╭────────────────╮
          │ Resize me      │                      │ Other          │
          ╰────────────────╯                      ╰────────────────╯



























 +
 -
 ⤢
 🔓






          ▪────────────────▪                      ╭────────────────╮
          ○ Resize me      ●                      │ Other          │
          ▪────────────────▪                      ╰────────────────╯



























 +
 -
 ⤢
 🔓






          ▪────────────────────▪                  ╭────────────────╮
          ○ Resize me          ●                  │ Other          │
          ▪────────────────────▪                  ╰────────────────╯



























 +
 -
 ⤢
 🔓






          ▪────────────────────▪                  ╭────────────────╮
          │ Resize me          │                  │ Other          │
          ○                    ●                  ╰────────────────╯
          │                    │
          ▪────────────────────▪

























 +
 -
 ⤢
 🔓

```

</details>


## Nested groups

A group containing two nodes, and an edge that leaves the group.

![Nested groups](assets/subflow.gif)

<details>
<summary>The transcript</summary>

```text




      ┌──────────────────────────────────────────┐
      │ Group                                    │
      │                                          │
      │ ╭──────────────╮  ╭──────────────╮  ╭─────
      │ │ Compile      │  │ Package      │  │ Clip
      │ ╰──────────────╯  ╰──────────────╯  ╰─────
      │                                          │  │         ╭────────────────╮
      │                                          │  └─────────│ Publish        │
      │                                          │            ╰────────────────╯
      │                                          │
      │                                          │
      └──────────────────────────────────────────┘




















 +
 -
 ⤢
 🔓




      ▪──────────────────────────────────────────▪
      │ Group                                    │
      │                                          │
      │ ╭──────────────╮  ╭──────────────╮  ╭─────
      │ │ Compile      │  │ Package      │  │ Clip
      ○ ╰──────────────╯  ╰──────────────╯  ╰────●
      │                                          │  │         ╭────────────────╮
      │                                          │  └─────────│ Publish        │
      │                                          │            ╰────────────────╯
      │                                          │
      │                                          │
      ▪──────────────────────────────────────────▪




















 +
 -
 ⤢
 🔓




      ┌──────────────────────────────────────────┐
      │ Group                                    │
      │                                          │
      │ ▪──────────────▪  ╭──────────────╮  ╭─────
      │ ○ Compile      ●  │ Package      │  │ Clip
      │ ▪──────────────▪  ╰──────────────╯  ╰─────
      │                                          │  │         ╭────────────────╮
      │                                          │  └─────────│ Publish        │
      │                                          │            ╰────────────────╯
      │                                          │
      │                                          │
      └──────────────────────────────────────────┘




















 +
 -
 ⤢
 🔓




      ┌──────────────────────────────────────────┐
      │ Group                                    │
      │                                          │
      │ ╭──────────────╮  ▪──────────────▪  ╭─────
      │ │ Compile      │  ○ Package      ●  │ Clip
      │ ╰──────────────╯  ▪──────────────▪  ╰─────
      │                                          │  │         ╭────────────────╮
      │                                          │  └─────────│ Publish        │
      │                                          │            ╰────────────────╯
      │                                          │
      │                                          │
      └──────────────────────────────────────────┘




















 +
 -
 ⤢
 🔓

```

</details>


## Background and controls

The dotted background pattern and the zoom controls.

![Background and controls](assets/chrome.gif)

<details>
<summary>The transcript</summary>

```text
·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
          ╭────────────────╮
          │ Chrome         │
          ╰────────────────╯
·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ╭────────────────╮  ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
                                        │ Second         │
                                        ╰────────────────╯

·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



 +  ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
 -
 ⤢
 🔓
·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·

╭────────────────────╮
│ Chrome             │
│                    │  ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
╰────────────────────╯


·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·

                                    ╭────────────────────╮
                                    │ Second             │
·   ·   ·   ·   ·   ·   ·   ·   ·   │                    │  ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
                                    ╰────────────────────╯


·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



 +  ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
 -
 ⤢
 🔓
             │  ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
             │
─────────────╯

·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·  ╭────────────────────────╮   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
                               │ Second                 │
                               │                        │
                               ╰────────────────────────╯
·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·



 +  ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·   ·
 -
 ⤢
 🔓

```

</details>


## The standard panels

The help bar, the inspector for the focused node, and the palette of node types.

![The standard panels](assets/panels.gif)

<details>
<summary>The transcript</summary>

```text






                    ╭────────────────╮            ╭────────────────╮
                    │ Panels         │            │ Second         │
                    ╰────────────────╯            ╰────────────────╯









╭──────────────────────────╮                                                                         ╭─────────────────╮
│ Service — a unit of work │                                                                         │ no node focused │
╰──────────────────────────╯                                                                         ╰─────────────────╯















 +
 -                      ╭──────────────────────────────────────────────────────────────────────╮
 ⤢                      │ tab focus · up move · ctrl multi-select · shift box-select · delete/ │
 🔓                     ╰──────────────────────────────────────────────────────────────────────╯






                    ▪────────────────▪            ╭────────────────╮
                    ○ Panels         ●            │ Second         │
                    ▪────────────────▪            ╰────────────────╯








                                                                                                       ╭───────────────╮
╭──────────────────────────╮                                                                           │ Panels        │
│ Service — a unit of work │                                                                           │ Type: service │
╰──────────────────────────╯                                                                           │ Label: Panels │
                                                                                                       │ ID: one       │
                                                                                                       ╰───────────────╯













 +
 -                      ╭──────────────────────────────────────────────────────────────────────╮
 ⤢                      │ tab focus · up move · ctrl multi-select · shift box-select · delete/ │
 🔓                     ╰──────────────────────────────────────────────────────────────────────╯

```

</details>


## Edge types

The four built-in edge types: orthogonal (the default), straight, smoothstep and bezier.

![Edge types](assets/edge-types.gif)

<details>
<summary>The transcript</summary>

```text
    ╭────────────────╮
    │ From           │────────╲
    ╰────────────────╯         ╲────╲
                                   Bezier
                                         ╲────╲         ╭────────────────╮
                                               ╲────────│ Bezier         │
                                                        ╰────────────────╯



    ╭────────────────╮
    │ From           │───╲
    ╰────────────────╯    ╲───────╲
                                  Straight
                                           ╲───────╲    ╭────────────────╮
                                                    ╲───│ Straight       │
                                                        ╰────────────────╯



    ╭────────────────╮
    │ From           │─────────────────┐
    ╰────────────────╯                 │
                                 Orthogonal
                                       │                ╭────────────────╮
                                       └────────────────│ Orthogonal     │
                                                        ╰────────────────╯



    ╭────────────────╮
    │ From           │────────────────╲
    ╰────────────────╯                 ╲
                                 Smoothstep
                                       ╲                ╭────────────────╮
                                        ╲───────────────│ Smoothstep     │
 +                                                      ╰────────────────╯
 -
 ⤢
 🔓
                      ╭─────────────────╮
                      │ From            │───────╲
                      ╰─────────────────╯        ╲─────╲
                                                        Bezier
                                                            ╲────╲            ╭─────────────────╮
                                                                  ╲───────────│ Bezier          │
                                                                              ╰─────────────────╯



                      ╭─────────────────╮
                      │ From            │
                      ╰─────────────────╯────╲
                                              ╲───────╲
                                                       Straight
                                                                 ╲───────╲    ╭─────────────────╮
                                                                          ╲───│ Straight        │
                                                                              ╰─────────────────╯



                      ╭─────────────────╮
                      │ From            │
                      ╰─────────────────╯──────────────────┐
                                                      Orthogonal
                                                           │                  ╭─────────────────╮
                                                           │                  │ Orthogonal      │
                                                           └──────────────────╰─────────────────╯




                      ╭─────────────────╮
                      │ From            │
                      ╰─────────────────╯─────────────────╲
                                                      Smoothstep
 +                                                         │                  ╭─────────────────╮
 -                                                         ╲                  │ Smoothstep      │
 ⤢                                                          ╲─────────────────╰─────────────────╯
 🔓

```

</details>


## Edge markers

The five marker shapes, one per edge: arrow, closed arrow, circle, square and diamond.

![Edge markers](assets/markers.gif)

<details>
<summary>The transcript</summary>

```text
    ╭────────────────╮                  ╭────────────────╮
    │ From           │───── Arrow  ────>│ Arrow          │
    ╰────────────────╯                  ╰────────────────╯




    ╭────────────────╮                  ╭────────────────╮
    │ From           │──── Closed  ────▶│ Closed         │
    ╰────────────────╯                  ╰────────────────╯




    ╭────────────────╮                  ╭────────────────╮
    │ From           │──── Circle  ────○│ Circle         │
    ╰────────────────╯                  ╰────────────────╯




    ╭────────────────╮                  ╭────────────────╮
    │ From           │──── Square  ────□│ Square         │
    ╰────────────────╯                  ╰────────────────╯




    ╭────────────────╮                  ╭────────────────╮
    │ From           │──── Diamond  ───◆│ Diamond        │
    ╰────────────────╯                  ╰────────────────╯





 +
 -
 ⤢
 🔓
                         ╭─────────────────────╮                       ╭─────────────────────╮
                         │ From                │──────── Arrow  ───────│ Arrow               │
                         │                     │                       │                     │
                         ╰─────────────────────╯                       ╰─────────────────────╯





                         ╭─────────────────────╮                       ╭─────────────────────╮
                         │ From                │─────── Closed  ───────│ Closed              │
                         │                     │                       │                     │
                         ╰─────────────────────╯                       ╰─────────────────────╯





                         ╭─────────────────────╮                       ╭─────────────────────╮
                         │ From                │─────── Circle  ───────│ Circle              │
                         │                     │                       │                     │
                         ╰─────────────────────╯                       ╰─────────────────────╯





                         ╭─────────────────────╮                       ╭─────────────────────╮
                         │ From                │─────── Square  ───────│ Square              │
                         │                     │                       │                     │
                         ╰─────────────────────╯                       ╰─────────────────────╯





 +                       ╭─────────────────────╮                       ╭─────────────────────╮
 -                       │ From                │─────── Diamond  ──────│ Diamond             │
 ⤢                       │                     │                       │                     │
 🔓                      ╰─────────────────────╯                       ╰─────────────────────╯

```

</details>


## Animated edges

An animated edge, whose dash pattern moves along the path.

![Animated edges](assets/animated.gif)


## Node and edge toolbars

A toolbar appears for the selected element, the way Svelte Flow's toolbars do.

![Node and edge toolbars](assets/toolbars.gif)

<details>
<summary>The transcript</summary>

```text








          ╭────────────────╮                                ╭────────────────╮
          │ Toolbar        │────────────────────────────────│ Second         │
          ╰────────────────╯                                ╰────────────────╯

























 +
 -
 ⤢
 🔓








          ▪────────────────▪                                ╭────────────────╮
          ○ Toolbar        ●────────────────────────────────│ Second         │
          ▪────────────────▪                                ╰────────────────╯

























 +
 -
 ⤢
 🔓




             ╭───────────╮
             │ Duplicate │
             │ Delete    │
             ╰───────────╯
          ▪────────────────▪                                ╭────────────────╮
          ○ Toolbar        ●────────────────────────────────│ Second         │
          ▪────────────────▪                                ╰────────────────╯

























 +
 -
 ⤢
 🔓




             ╭───────────╮
             │ Duplicate │
             │ Delete    │
             ╰───────────╯
          ╭────────────────╮                                ▪────────────────▪
          ○ Toolbar        ●────────────────────────────────○ Second         ●
          ╰────────────────╯                                ▪────────────────▪

























 +
 -
 ⤢
 🔓




             ╭───────────╮
             │ Duplicate │
             │ Delete    │
             ╰───────────╯
          ╭────────────────╮                                ╭────────────────╮
          ○ Toolbar        ●────────────────────────────────│ Second         │
          ╰────────────────╯                                ╰────────────────╯

























 +
 -
 ⤢
 🔓






                                     ╭───────────╮
                                     │ Edit path │
          ╭────────────────╮         ╰───────────╯          ╭────────────────╮
          │ Toolbar        │────────────────────────────────│ Second         │
          ╰────────────────╯                                ╰────────────────╯

























 +
 -
 ⤢
 🔓

```

</details>


## The zoomed-out overview

Zoomed out past the text threshold, where only the frames are drawn.

![The zoomed-out overview](assets/zoomed-out.gif)

<details>
<summary>The transcript</summary>

```text


    ╭────────────────╮
    │ Overview       │
    ╰────────────────╯









                                        ╭────────────────╮
                                        │ Second         │
                                        ╰────────────────╯









                                                                            ╭────────────────╮
                                                                            │ Third          │
                                                                            ╰────────────────╯







 +
 -
 ⤢
 🔓




             ╭─────────────╮
             │ Overview    │
             ╰─────────────╯








                                           ╭─────────────╮
                                           │ Second      │
                                           ╰─────────────╯







                                                                         ╭─────────────╮
                                                                         │ Third       │
                                                                         ╰─────────────╯








 +
 -
 ⤢
 🔓







                     ╭───────────╮
                     │ Overview  │






                                              ╭───────────╮
                                              │ Second    │







                                                                       ╭───────────╮
                                                                       │ Third     │










 +
 -
 ⤢
 🔓









                           ╭────────╮
                           │ Overv… │





                                                ╭────────╮
                                                │ Second │





                                                                     ╭────────╮
                                                                     │ Third  │











 +
 -
 ⤢
 🔓











                                ╭───────╮





                                                  ╭───────╮




                                                                   ╭───────╮













 +
 -
 ⤢
 🔓

```

</details>


## The text export

The graph as an indented plain-text tree — the terminal's answer to the accessibility tree.

![The text export](assets/export-text.gif)

<details>
<summary>The transcript</summary>

```text
showcase -scene export-text
▸ Build [service]
  edges: Build → Deploy
▸ Deploy [service]

(press any key to exit)



































```

</details>
