package gate

import (
	"sync"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Gate interface {
	Write(
		id extension.ID,
		write func() error,
	) error

	Clear(
		cleanup func() error,
	) error
}

type gate struct {
	mu      sync.RWMutex
	on      func(id extension.ID) bool
	refusal func(id extension.ID) error
}

func New(
	on func(id extension.ID) bool,
	refusal func(id extension.ID) error,
) Gate {
	return &gate{on: on, refusal: refusal}
}

func (g *gate) Write(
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

func (g *gate) Clear(
	cleanup func() error,
) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	return cleanup()
}
