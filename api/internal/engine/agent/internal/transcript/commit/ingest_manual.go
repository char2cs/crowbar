package commit

import (
	"sync"
)

type IngestManual interface {
	Arm(
		chatID string,
	)
	Consume(
		chatID string,
	) bool
}

type ingestManual struct {
	mu    sync.Mutex
	chats map[string]bool
}

func NewIngestManual() IngestManual {
	return &ingestManual{chats: map[string]bool{}}
}

func (m *ingestManual) Arm(
	chatID string,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.chats[chatID] = true
}

func (m *ingestManual) Consume(
	chatID string,
) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	armed := m.chats[chatID]
	delete(m.chats, chatID)
	return armed
}
