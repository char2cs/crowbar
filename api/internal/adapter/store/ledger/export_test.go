package ledger

func (s *Store) WriterIdle(chatID string) bool {
	w := s.acquire(chatID)
	defer s.release(w)
	if !w.mu.TryLock() {
		return false
	}
	w.mu.Unlock()
	return true
}

func (s *Store) HoldsState(chatID string) bool {
	w := s.acquire(chatID)
	defer s.release(w)
	return w.state != nil
}

func RefStatements() []string { return []string{heldRefs, tornCalls} }
