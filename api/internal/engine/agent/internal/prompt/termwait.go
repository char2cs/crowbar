package prompt

import (
	"cmp"
	"maps"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

const termwaitInterval = 2 * time.Second

type Termwait struct {
	deps  TermwaitDeps
	mu    sync.RWMutex
	state map[string]termwaitState
	wake  chan struct{}
}

func NewTermwait(
	deps TermwaitDeps,
) *Termwait {
	return &Termwait{deps: deps, state: map[string]termwaitState{}, wake: make(chan struct{}, 1)}
}

func (w *Termwait) Wait(
	threadID string,
) transcript.AliasAgentTerminalWait {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.state[threadID].published
}

func (w *Termwait) interval() time.Duration {
	return cmp.Or(w.deps.Interval, termwaitInterval)
}

func (w *Termwait) snapshot() map[string]termwaitState {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return maps.Clone(w.state)
}

func (w *Termwait) replace(
	next map[string]termwaitState,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.state = next
}
