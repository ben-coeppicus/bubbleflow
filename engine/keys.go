package engine

// keys.go — the keys the user is holding.
//
// The engine needs to know which modifier and activation keys are held, so
// that a gesture can change its meaning: holding the pan-activation key turns
// a drag into a pan, and holding alt suppresses the snap.
//
// The adapter reports the keys it sees. A host that does not report releases
// simply never holds a key, and the activation keys do nothing.

// SetKeyHeld records that a key is being held, or that it has been released.
//
// The adapter calls it for every key press and release.
func (s *Store) SetKeyHeld(key string, held bool) {
	s.mu.Lock()

	if s.heldKeys == nil {
		s.heldKeys = map[string]bool{}
	}
	if held {
		s.heldKeys[key] = true
	} else {
		delete(s.heldKeys, key)
	}

	s.mu.Unlock()
}

// KeyHeld reports whether a key is being held.
func (s *Store) KeyHeld(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.heldKeys[key]
}

// panActivationHeldLocked reports whether the pan-activation key is held.
//
// The caller holds the lock.
func (s *Store) panActivationHeldLocked() bool {
	for _, key := range s.opts.Interaction.KeyMap.PanActivation {
		if s.heldKeys[key] {
			return true
		}
	}
	return false
}
