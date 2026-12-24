package relay

import (
	"context"
	"slices"
	"sync"
)

type bindings struct {
	mu    sync.Mutex
	names map[string][]string
}

func NewBindings() Servers {
	return &bindings{names: map[string][]string{}}
}

func (b *bindings) Servers(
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

func (b *bindings) Unbind(
	relayID string,
) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.names, relayID)
}

func (b *bindings) Bind(
	_ context.Context,
	relayID string,
	names []string,
) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.names[relayID] = slices.Clone(names)
	return nil
}
