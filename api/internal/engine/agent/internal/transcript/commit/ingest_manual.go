package commit

import (
	"sync"
)

type IngestManual struct {
	mu    sync.Mutex
	Chats map[string]bool
}

func (m *IngestManual) Arm(
	chatID string,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Chats[chatID] = true
}

func (m *IngestManual) Consume(
	chatID string,
) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	armed := m.Chats[chatID]
	delete(m.Chats, chatID)
	return armed
}
