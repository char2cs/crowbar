package transcript

import "sync"

type ingestManual struct {
	mu    sync.Mutex
	chats map[string]bool
}

func (m *ingestManual) arm(
	chatID string,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.chats[chatID] = true
}

func (m *ingestManual) consume(
	chatID string,
) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	armed := m.chats[chatID]
	delete(m.chats, chatID)
	return armed
}
