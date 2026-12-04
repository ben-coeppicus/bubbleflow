package engine

// quit.go — the quit request.
//
// The key map binds a key to "quit", and the engine records that the user
// asked for it. The engine has no idea what a program is, so it does not end
// anything: it says that the request was made, and the host decides what to
// do with it (REQ-KEYS-014).
//
// The adapter is what ends the program: it watches the store and returns
// Bubble Tea's quit command.

// handleQuitLocked records that the user asked the program to end.
//
// The request is recorded rather than acted on, because the engine has no
// program to end. The caller holds the lock.
func (s *Store) handleQuitLocked() bool {
	s.quitRequested = true
	return true
}

// QuitRequested reports whether the user asked the program to end.
//
// The request is sticky: it stays until the program ends. A host that wants
// to keep the key for itself disables the binding instead
// (REQ-KEYS-014).
func (s *Store) QuitRequested() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.quitRequested
}
