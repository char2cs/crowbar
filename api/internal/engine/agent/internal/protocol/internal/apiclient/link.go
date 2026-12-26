package apiclient

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiwire"
)

type link struct {
	mu   sync.RWMutex
	conn *apiwire.Wire
}

func newLink(conn *apiwire.Wire) *link { return &link{conn: conn} }

func (l *link) Current() *apiwire.Wire {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.conn
}

func (l *link) Swap(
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
