<!--
The template for a pull request. Keep it short: the reviewer reads the
description, not the form.

The two things a reviewer cannot see from the diff are the requirement the
change implements and the decision behind it. Say both.
-->

## What this changes

<!-- One or two sentences. A pull request that fixes three things is three
     pull requests. -->

## The requirement

<!-- The id of the requirement this implements, e.g. REQ-VIEW-010.

     If the behaviour changed on purpose, the requirement changed with it —
     say which one and what it says now. If the change is not about any
     requirement, say so, and say why. -->

## Why

<!-- The decision, the trade-off, or the thing that was tried and rejected.
     This is the part the diff cannot show. -->

## How it was tested

<!-- The test that covers it. If the change is visual, say which tape or
     golden file shows it. -->

## Checklist

- [ ] `gofmt -l .` prints nothing
- [ ] `go vet ./...` is clean
- [ ] `go test ./...` passes
- [ ] `go run ./internal/apidiff --check` passes, or the baseline was accepted on purpose
- [ ] `go run ./internal/reqmap --write` was run, and `docs/requirements/map.md` is committed
- [ ] Every exported identifier has a doc comment, and every requirement the code implements is cited
- [ ] The commit messages follow Conventional Commits
