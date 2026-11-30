package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The CLI is a thin wrapper, but it is the one part of the project a user
// touches first, so its file format and its output are worth a test.

func TestRenderCommandRendersAFlowFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "flow.json")

	const src = `{
  "nodes": [
    {"id": "build", "label": "Build", "position": {"x": 0, "y": 0}},
    {"id": "deploy", "label": "Deploy", "position": {"x": 30, "y": 0}}
  ],
  "edges": [
    {"id": "build-deploy", "source": "build", "target": "deploy"}
  ]
}`

	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatalf("write flow file: %v", err)
	}

	out := captureStdout(t, func() {
		cmd := renderCommand()
		cmd.SetArgs([]string{path, "--cols", "80", "--rows", "20"})
		cmd.SetOut(new(bytes.Buffer))
		cmd.SetErr(new(bytes.Buffer))

		if err := cmd.Execute(); err != nil {
			t.Fatalf("render: %v", err)
		}
	})

	if !strings.Contains(out, "Build") {
		t.Errorf("the output does not contain the first node:\n%s", out)
	}
	if !strings.Contains(out, "Deploy") {
		t.Errorf("the output does not contain the second node:\n%s", out)
	}
}

func TestRenderCommandRejectsAMissingFile(t *testing.T) {
	cmd := renderCommand()
	cmd.SetArgs([]string{filepath.Join(t.TempDir(), "nope.json")})
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))

	if err := cmd.Execute(); err == nil {
		t.Error("rendering a missing file should fail")
	}
}

func TestThemeFor(t *testing.T) {
	// A theme is a struct of styles, so it cannot be compared; compare the
	// rendered result instead.
	dark := themeFor("dark").Node.Render("x")
	light := themeFor("light").Node.Render("x")
	unknown := themeFor("nonsense").Node.Render("x")

	if unknown != dark {
		t.Error("an unknown theme should fall back to the dark one")
	}
	if dark == light {
		t.Error("the light theme should differ from the dark one")
	}
}

// captureStdout runs fn with the standard output redirected, and returns what
// was written to it.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}

	original := os.Stdout
	os.Stdout = w

	done := make(chan string, 1)
	go func() {
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r)
		done <- buf.String()
	}()

	fn()

	os.Stdout = original
	_ = w.Close()

	out := <-done
	_ = r.Close()

	return out
}
