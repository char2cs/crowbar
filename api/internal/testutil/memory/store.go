package memory

import "context"

type Store[T any] struct {
	Rows    map[string]T
	KeyOf   func(T) string
	Failing error
}

func NewStore[T any](
	keyOf func(T) string,
) *Store[T] {
	return &Store[T]{Rows: map[string]T{}, KeyOf: keyOf}
}

func (m *Store[T]) FindByKey(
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

func (m *Store[T]) Save(
	_ context.Context,
	item T,
) error {
	m.Rows[m.KeyOf(item)] = item
	return m.Failing
}

func (m *Store[T]) Delete(
	_ context.Context,
	id string,
) error {
	delete(m.Rows, id)
	return m.Failing
}

func (m *Store[T]) FindAll(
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
