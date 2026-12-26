package gate

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type writeGate struct {
	mu      sync.RWMutex
	on      func(id extension.ID) bool
	refusal func(id extension.ID) error
}

func New(
	on func(id extension.ID) bool,
	refusal func(id extension.ID) error,
) Gate {
	return &writeGate{on: on, refusal: refusal}
}

func (g *writeGate) Write(
	id extension.ID,
	write func() error,
) error {
	g.mu.RLock()
	defer g.mu.RUnlock()
	if !g.on(id) {
		return g.refusal(id)
	}
	return write()
}

func (g *writeGate) Clear(
	cleanup func() error,
) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	return cleanup()
}
