// Package hostkey finds or creates the SSH host key the server uses.
//
// Wish generates a host key in the **current directory** when it is not given
// one, which drops two files into whatever directory the server happened to
// be started from. A host key belongs in the user's SSH directory, where
// every other tool keeps it.
//
// The key is an Ed25519 key, created on first use and reused afterwards, so
// that the server's identity does not change between runs — a host key that
// changes every time is a host key that clients cannot verify.
package hostkey

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/ssh"
)

// Name is the file name of the host key, inside the user's SSH directory.
const Name = "bubbleflow_ed25519"

// PEM returns the server's host key, in PEM form.
//
// The key is read from the user's SSH directory. If it is not there, it is
// created there.
func PEM() ([]byte, error) {
	dir, err := sshDir()
	if err != nil {
		return nil, err
	}

	path := filepath.Join(dir, Name)

	if existing, err := os.ReadFile(path); err == nil {
		return existing, nil
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	return create(path)
}

// create generates a new host key and writes it to path.
func create(path string) ([]byte, error) {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate host key: %w", err)
	}

	block, err := ssh.MarshalPrivateKey(private, "bubbleflow")
	if err != nil {
		return nil, fmt.Errorf("marshal host key: %w", err)
	}

	encoded := pem.EncodeToMemory(block)

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}

	if err := os.WriteFile(path, encoded, 0o600); err != nil {
		return nil, fmt.Errorf("write %s: %w", path, err)
	}

	return encoded, nil
}

// sshDir returns the user's SSH directory.
func sshDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("home directory: %w", err)
	}

	return filepath.Join(home, ".ssh"), nil
}
