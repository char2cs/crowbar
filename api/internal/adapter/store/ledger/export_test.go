package ledger

const (
	DeadLetterRetention = deadLetterRetention
	DeadLetterCountSQL  = deadLetterCountSQL
)

func (s *Store) WriterIdle(chatID string) bool {
	w := s.writer(chatID)
	if !w.mu.TryLock() {
		return false
	}
	w.mu.Unlock()
	return true
}

func (s *Store) HoldsState(chatID string) bool {
	return s.writer(chatID).state != nil
}
