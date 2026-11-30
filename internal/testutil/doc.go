// Package testutil provides the shared test harness for bubbleflow.
//
// It wraps the two third-party libraries the project depends on, so that the
// rest of the test suite does not have to know about them:
//
//   - [RequireGolden] and [RequireGoldenJSON] compare a value against a
//     committed golden file under testdata/. Regenerate them with
//     `task test-update` (equivalently, `go test ./... -update`).
//   - [Screen] runs a program under test inside a real pseudo-terminal with a
//     VT emulator behind it, so assertions can be made on the *cell grid*
//     rather than on the bytes the program happened to write.
//
// The screen harness is tier 2 of the three testing tiers described in
// [docs/requirements/11-recording-and-visual-testing.md]; the golden files are
// tier 1; the VHS tapes are tier 3.
package testutil
