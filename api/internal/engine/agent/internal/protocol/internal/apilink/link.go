package apilink

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiwire"
)

type Link struct {
	mu   sync.RWMutex
	conn *apiwire.Wire
}

func New(conn *apiwire.Wire) *Link { return &Link{conn: conn} }

func (l *Link) Current() *apiwire.Wire {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.conn
}

func (l *Link) Swap(
	ctx context.Context,
	conn *apiwire.Wire,
) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if ctx.Err() != nil {
		return false
	}
	l.conn = conn
	return true
}
