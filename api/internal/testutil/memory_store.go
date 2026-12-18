package testutil

import "context"

type MemoryStore[T any] struct {
	Rows    map[string]T
	KeyOf   func(T) string
	Failing error
}

func NewMemoryStore[T any](
	keyOf func(T) string,
) *MemoryStore[T] {
	return &MemoryStore[T]{Rows: map[string]T{}, KeyOf: keyOf}
}

func (m *MemoryStore[T]) FindByKey(
	_ context.Context,
	id string,
) (
	found *T,
	err error,
) {
	row, ok := m.Rows[id]
	if ok {
		found = &row
	}
	return found, m.Failing
}

func (m *MemoryStore[T]) Save(
	_ context.Context,
	item T,
) error {
	m.Rows[m.KeyOf(item)] = item
	return m.Failing
}

func (m *MemoryStore[T]) Delete(
	_ context.Context,
	id string,
) error {
	delete(m.Rows, id)
	return m.Failing
}

func (m *MemoryStore[T]) FindAll(
	_ context.Context,
) (
	all []T,
	err error,
) {
	for _, row := range m.Rows {
		all = append(all, row)
	}
	return all, m.Failing
}
