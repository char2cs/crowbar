package dispatch

import (
	"context"
	"errors"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/fake/codex/turn"
)

var ErrShutdown = errors.New("codex: connection closed")

type Turns struct {
	mu      sync.Mutex
	running map[string]context.CancelCauseFunc
}

func NewTurns() *Turns {
	return &Turns{running: map[string]context.CancelCauseFunc{}}
}

func (t *Turns) Add(
	id string,
	cancel context.CancelCauseFunc,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.running[id] = cancel
}

func (t *Turns) Remove(
	id string,
) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.running, id)
}

func (t *Turns) Interrupt(
	id string,
) {
	t.mu.Lock()
	cancel := t.running[id]
	t.mu.Unlock()
	if cancel != nil {
		cancel(turn.ErrInterrupted)
	}
}
