package mcpinject

import (
	"context"
	"slices"
	"sync"
)

type RelayBindings struct {
	mu    sync.Mutex
	names map[string][]string
}

func NewRelayBindings() *RelayBindings {
	return &RelayBindings{names: map[string][]string{}}
}

func (b *RelayBindings) Servers(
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

func (b *RelayBindings) Bind(
	_ context.Context,
	relayID string,
	names []string,
) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.names[relayID] = slices.Clone(names)
	return nil
}
