package commit

import (
	"sync"
)

type armedChats struct {
	mu    sync.Mutex
	chats map[string]bool
}

func NewIngestManual() IngestManual {
	return &armedChats{chats: map[string]bool{}}
}

func (m *armedChats) Arm(
	chatID string,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.chats[chatID] = true
}

func (m *armedChats) Consume(
	chatID string,
) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	armed := m.chats[chatID]
	delete(m.chats, chatID)
	return armed
}
