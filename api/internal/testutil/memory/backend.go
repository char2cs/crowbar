package memory

import (
	"context"
	"maps"
	"slices"
	"sync"

	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
)

type Backend[T any, K comparable] struct {
	mu    sync.Mutex
	rows  map[K]T
	keyOf func(T) K
}

func NewBackend[T any, K comparable](
	keyOf func(T) K,
) *Backend[T, K] {
	return &Backend[T, K]{rows: map[K]T{}, keyOf: keyOf}
}

func (b *Backend[T, K]) FindByKey(
	_ context.Context,
	id K,
) (
	found *T,
	err error,
) {
	b.mu.Lock()
	defer b.mu.Unlock()
	row, held := b.rows[id]
	if !held {
		return nil, nil
	}
	return &row, nil
}

func (b *Backend[T, K]) FindAll(
	_ context.Context,
) (
	all []T,
	err error,
) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Collect(maps.Values(b.rows)), nil
}

func (b *Backend[T, K]) Save(
	_ context.Context,
	item T,
) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.rows[b.keyOf(item)] = item
	return nil
}

func (b *Backend[T, K]) Delete(
	_ context.Context,
	id K,
) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.rows, id)
	return nil
}

func (b *Backend[T, K]) Atomically(
	_ context.Context,
	run func(tx portstore.Tx[T, K]) error,
) error {
	return run(backendTx[T, K]{b})
}
