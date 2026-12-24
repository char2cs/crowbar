package ledger

func (s *Store) WriterIdle(chatID string) bool {
	w, release := s.chats.Acquire(chatID)
	defer release()
	if !w.TryLock() {
		return false
	}
	w.Unlock()
	return true
}

func (s *Store) HoldsState(chatID string) bool {
	w, release := s.chats.Acquire(chatID)
	defer release()
	return w.State != nil
}
