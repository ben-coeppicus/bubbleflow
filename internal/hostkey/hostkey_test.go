package hostkey_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ben-coeppicus/bubbleflow/internal/hostkey"
)

func TestPEMCreatesAKeyInTheSSHDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	pem, err := hostkey.PEM()
	if err != nil {
		t.Fatalf("PEM: %v", err)
	}
	if len(pem) == 0 {
		t.Fatal("the host key is empty")
	}

	path := filepath.Join(home, ".ssh", hostkey.Name)
	if _, err := os.Stat(path); err != nil {
		t.Errorf("the host key was not written to %s: %v", path, err)
	}
}

func TestPEMReusesTheKey(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	first, err := hostkey.PEM()
	if err != nil {
		t.Fatalf("PEM: %v", err)
	}

	second, err := hostkey.PEM()
	if err != nil {
		t.Fatalf("PEM: %v", err)
	}

	if string(first) != string(second) {
		t.Error("the host key changed between calls: a client's known host would break")
	}
}

func TestPEMDoesNotWriteToTheWorkingDirectory(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir := t.TempDir()
	t.Chdir(dir)

	if _, err := hostkey.PEM(); err != nil {
		t.Fatalf("PEM: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("the working directory has %d files in it, want none", len(entries))
	}
}
