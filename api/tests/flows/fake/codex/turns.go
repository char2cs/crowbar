package codex

import (
	"context"
	"errors"
	"sync"
)

var (
	errInterrupted = errors.New("codex: turn interrupted")
	errShutdown    = errors.New("codex: connection closed")
)

type turns struct {
	mu      sync.Mutex
	running map[string]context.CancelCauseFunc
}

func newTurns() *turns {
	return &turns{running: map[string]context.CancelCauseFunc{}}
}

func (t *turns) add(
	id string,
	cancel context.CancelCauseFunc,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.running[id] = cancel
}

func (t *turns) remove(
	id string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.running, id)
}

func (t *turns) interrupt(
	id string,
) {
	t.mu.Lock()
	cancel := t.running[id]
	t.mu.Unlock()
	if cancel != nil {
		cancel(errInterrupted)
	}
}
