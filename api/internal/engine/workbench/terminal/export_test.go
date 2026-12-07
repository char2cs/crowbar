package terminal_test

import (
	"context"
	"errors"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

var errStoreDown = errors.New("store down")

type memRows[T any] struct {
	mu     sync.Mutex
	keyOf  func(T) string
	rows   map[string]T
	failed error
}

func newMemRows[T any](
	keyOf func(T) string,
) *memRows[T] {
	return &memRows[T]{keyOf: keyOf, rows: map[string]T{}}
}

func (m *memRows[T]) FindByKey(
	_ context.Context,
	id string,
) (
	*T,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failed != nil {
		return nil, m.failed
	}
	row, ok := m.rows[id]
	if !ok {
		return nil, nil
	}
	return &row, nil
}

func (m *memRows[T]) FindAll(
	_ context.Context,
) (
	[]T,
	error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failed != nil {
		return nil, m.failed
	}
	all := make([]T, 0, len(m.rows))
	for _, row := range m.rows {
		all = append(all, row)
	}
	return all, nil
}

func (m *memRows[T]) Save(
	_ context.Context,
	item T,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failed != nil {
		return m.failed
	}
	m.rows[m.keyOf(item)] = item
	return nil
}

func (m *memRows[T]) Delete(
	_ context.Context,
	id string,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failed != nil {
		return m.failed
	}
	delete(m.rows, id)
	return nil
}

func (m *memRows[T]) Atomically(
	_ context.Context,
	fn func(tx terminal.StoreTx[T]) error,
) error {
	return fn(m)
}

func (m *memRows[T]) fail() {
	m.failed = errStoreDown
}
