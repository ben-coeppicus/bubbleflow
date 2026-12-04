# Security Policy

## Supported versions

| Version | Supported |
| --- | --- |
| `main` | ✅ |
| `< v0.1.0` | ❌ |

The project has not been released yet. Every version that is published from
`main` is supported until the next one is.

## Reporting a vulnerability

**Please do not open a public issue for a vulnerability.** Report it privately
to **ben.coeppicus@it-scholar.com** instead.

Include, if you can:

- what the problem is, and what an attacker could do with it;
- the version, the commit or the tag you tested;
- the steps to reproduce it, or a proof of concept;
- what you think the fix should be.

You will get an acknowledgement within a few days, and an assessment of the
report within two weeks. If the report is accepted, the fix is prepared and a
release is made before the report is published — unless the reporter asks for
the report to be held back, or the fix is deemed too risky to ship on its own.

If a report is declined, you will be told why.

## The SSH server has no authentication

`bubbleflow serve` runs the editor over SSH, and **the server has no
authentication**: anyone who can reach the address can use the editor. It
binds to `localhost` for that reason. If you pass `--addr` to listen
elsewhere, you are running an open editor on that network.

The server creates an Ed25519 host key at `~/.ssh/bubbleflow_ed25519` on
first use. The key is never committed to the repository, and `.gitignore`
keeps private keys out.

## What is in scope

- The library (`model`, `engine`, `render`, `panels`, `tea`).
- The command-line interface (`cmd/bubbleflow`).
- The `bubbleflow serve` server, with the caveat above.

## What is not a vulnerability

- The server having no authentication. That is documented, and it is the
  design.
- A rendering artefact: a glyph that is drawn in the wrong place, a frame
  that is one cell off. These are bugs, and they are welcome as issues.
- Anything that needs a terminal you do not have — a mouse, a true-colour
  terminal, a particular size. The library degrades on purpose, and says so
  in [`docs/design/rendering.md`](docs/design/rendering.md).
