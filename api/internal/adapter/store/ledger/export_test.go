package ledger

func (s *Store) WriterIdle(chatID string) bool {
	w := s.chat(chatID)
	if !w.mu.TryLock() {
		return false
	}
	w.mu.Unlock()
	return true
}

func (s *Store) HoldsState(chatID string) bool {
	return s.chat(chatID).state != nil
}
