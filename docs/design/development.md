# The development loop — how it works

**Status:** Agreed v1.0

This is the working guide: how to run the editor while you change it, why the
hot reload needs a helper program, and what the loop does and does not do.

---

## 1. The idea

The editor is a terminal program, so the hot reload is a **process restart**:
the binary is rebuilt, the old process is stopped, and the new one starts.

Air does the watching and the rebuilding. It is the tool for the job, and it
is the one the rest of the Go world uses.

```sh
task dev         # the editor, in this terminal, restarted on every save
```

There is a second mode, for the times when the editor should not have the
terminal:

```sh
task dev:watch   # air rebuilds; the editor is run in a second terminal
task dev:run     # the editor, built by the watch mode
```

---

## 2. Why the editor needs a helper

Air starts the program it runs in a **process group of its own**, and that
group is in the *background* of the terminal: the terminal belongs to whoever
started air.

A terminal has one **foreground** process group. Its members may read the
keys. The others are stopped by the kernel the moment they try:

```
$ ps -o pid,pgid,tpgid,stat,command -ax
  89321  89316  88803 T    ./tmp/bubbleflow demo
                        ↑ stopped: SIGTTIN
```

`T` is a stopped process. The editor is not slow, and it is not waiting for
anything: it is waiting for the kernel to let it read the terminal. No key
ever arrives, and the editor looks like it hangs.

The fix is to take the foreground before the editor starts. That is what
[`internal/ttyrun`](../../internal/ttyrun) is for:

```
air ──▶ sh -c "./tmp/ttyrun ./tmp/bubbleflow demo"
                 │
                 ├── tcsetpgrp: the process group of ttyrun becomes the
                 │               foreground group of the terminal
                 │
                 └── the editor inherits that group, and reads the keys
```

`ttyrun` does three things:

1. **It takes the foreground.** `tcsetpgrp` (the `TIOCSPGRP` ioctl) gives
   the terminal to the process group of `ttyrun`. The editor inherits that
   group, so it is in the foreground and may read the keys. The `SIGTTOU`
   that the kernel raises for a background process that does this is
   ignored — stopping is exactly what must not happen.
2. **It hands the terminal over.** The editor gets the terminal as its
   standard input, output and error, so Bubble Tea sees a terminal and not a
   pipe.
3. **It gives the terminal back.** When the editor ends, the foreground goes
   back to the group that had it, so the shell is usable again.

It also puts the terminal back into a sane state before the editor starts: a
program that was killed leaves the alternate screen up and the input raw,
and `stty sane` plus a reset of the screen is what undoes that.

`ttyrun` is a **development tool**. It is not part of the library, and the
library does not depend on it: a program that runs in the foreground — from
a shell, or from a terminal multiplexer — needs none of this.

---

## 3. The configuration

[`.air.toml`](../../.air.toml) is the whole configuration.

| Setting | What it does |
| --- | --- |
| `build.cmd` | Builds the editor and `ttyrun` into `tmp/`. |
| `build.entrypoint` | What air runs. The shell expands it, so the watch mode can change it. |
| `build.include_ext` | Only a Go file is worth a rebuild. |
| `build.exclude_dir` | The directories that hold nothing that is compiled into the editor. |
| `build.exclude_regex` | A test file does not change what runs. |
| `build.send_interrupt` | The editor is interrupted before it is killed, so that it can put the terminal back. |
| `build.kill_delay` | How long the editor has to leave the terminal in order. |
| `build.stop_on_error` | A build that fails restarts the editor with the build before it. |

Two of these carry the weight:

- **`send_interrupt = true`.** Without it air kills the editor with
  `SIGKILL`, and a killed editor cannot restore the terminal: the shell comes
  back in raw mode, in the alternate screen, and is unusable.
- **`stop_on_error = false`.** A build that fails does not take the editor
  down: air starts the build that worked, so the editor stays on the screen
  and the error is printed over it.

### The two modes

The entrypoint is expanded by the shell, so the mode is a variable:

```toml
entrypoint = [
  "${BUBBLEFLOW_DEV_BIN:-./tmp/ttyrun}",
  "${BUBBLEFLOW_DEV_ARGS:-./tmp/bubbleflow demo}",
]
```

| Mode | The variables | What runs |
| --- | --- | --- |
| `task dev` | the defaults | `ttyrun ./tmp/bubbleflow demo` |
| `task dev:watch` | `BUBBLEFLOW_DEV_ARGS=./tmp/bubbleflow --version` | the version command |

The watch mode has no editor to run — the editor is started by hand in a
second terminal — so air runs the version command instead. Every rebuild
prints the version, which is the proof that the new binary works.

---

## 4. What the loop does, and what it does not

**It does:**

- rebuild the editor on every save, in about a second;
- restart the editor in the same terminal, with the terminal intact;
- keep the editor on the screen when the build fails.

**It does not:**

- **keep the state.** The editor comes back with the demo graph as it was at
  startup. A reload is a new process, and a new process has nothing to
  remember.
- **run the new code when the build fails.** The editor is restarted with the
  build that worked, so it stays on the screen with the error printed over
  it. The next save brings the new code.
- **stop when the editor stops.** Press `q` to close the editor; air keeps
  watching, and `Ctrl-C` stops the loop.

### The keys

The editor is in raw mode, so `Ctrl-C` is a keystroke and not a signal. The
demo quits on `q` and on `ctrl+c`, and the terminal is put back the way it
was found.

### The other commands

The loop runs any command of the CLI, not only the demo. The SSH server is
the other one that is worth running while you change it:

```sh
BUBBLEFLOW_DEV_BIN=./tmp/bubbleflow \
BUBBLEFLOW_DEV_ARGS="serve --addr localhost:2323" \
task dev
```

The server has no terminal of its own — the terminal belongs to whoever
connects to it — so it is run without `ttyrun`.

---

## 5. The other tools

| Command | What it does |
| --- | --- |
| `task build` | Build every package. |
| `task test` | Run the tests. |
| `task lint` | `gofmt`, `go vet` and `staticcheck`. |
| `task coverage` | The coverage report. |
| `task check-coverage` | The coverage floor. |
| `task tapes` | Record the tapes. |
| `go run ./internal/apidiff --check` | The API gate. |
| `go run ./internal/reqmap --write` | Regenerate the requirement map. |
