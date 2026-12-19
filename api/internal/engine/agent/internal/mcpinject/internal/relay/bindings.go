package relay

import (
	"context"
	"slices"
	"sync"
)

type Bindings struct {
	mu    sync.Mutex
	names map[string][]string
}

func NewBindings() *Bindings {
	return &Bindings{names: map[string][]string{}}
}

func (b *Bindings) Servers(
	_ context.Context,
	relayID string,
) (
	[]string,
	error,
) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.names[relayID]), nil
}

func (b *Bindings) Bind(
	_ context.Context,
	relayID string,
	names []string,
) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.names[relayID] = slices.Clone(names)
	return nil
}
