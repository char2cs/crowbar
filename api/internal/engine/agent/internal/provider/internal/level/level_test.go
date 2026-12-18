package level_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/level"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func newLevelStore() *memoryStore[domain.AgentPermissionDefault] {
	return newMemoryStore(func(p domain.AgentPermissionDefault) string { return p.ID })
}

func TestLevelGet_DefaultsToFullAuto(t *testing.T) {
	got, err := level.NewLevel(newLevelStore()).Get(t.Context())

	require.NoError(t, err)
	require.Equal(t, "full-auto", got)
}

func TestLevelSet(t *testing.T) {
	tests := []struct {
		name     string
		level    string
		wantCode problem.Code
		want     string
	}{
		{name: "guarded", level: "guarded", want: "guarded"},
		{name: "trusted", level: "trusted", want: "trusted"},
		{name: "full-auto", level: "full-auto", want: "full-auto"},
		{name: "unknown", level: "reckless", wantCode: problem.InvalidArgument, want: "full-auto"},
		{name: "empty", wantCode: problem.InvalidArgument, want: "full-auto"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level := level.NewLevel(newLevelStore())

			err := level.Set(t.Context(), tt.level)

			require.Equal(t, tt.wantCode, codeOf(err))
			got, getErr := level.Get(t.Context())
			require.NoError(t, getErr)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestLevel_StoreFailuresAreWrapped(t *testing.T) {
	boom := errors.New("boom")
	store := newLevelStore()
	store.failing = boom
	level := level.NewLevel(store)

	_, getErr := level.Get(t.Context())
	setErr := level.Set(t.Context(), "guarded")

	require.ErrorIs(t, getErr, boom)
	require.ErrorIs(t, setErr, boom)
}

type memoryStore[T any] struct {
	rows    map[string]T
	keyOf   func(T) string
	failing error
}

func (m *memoryStore[T]) FindByKey(
	_ context.Context,
	id string,
) (
	found *T,
	err error,
) {
	row, ok := m.rows[id]
	if ok {
		found = &row
	}
	return found, m.failing
}

func (m *memoryStore[T]) Save(
	_ context.Context,
	item T,
) error {
	m.rows[m.keyOf(item)] = item
	return m.failing
}

func (m *memoryStore[T]) Delete(
	_ context.Context,
	id string,
) error {
	delete(m.rows, id)
	return m.failing
}

func (m *memoryStore[T]) FindAll(
	_ context.Context,
) (
	all []T,
	err error,
) {
	for _, row := range m.rows {
		all = append(all, row)
	}
	return all, m.failing
}

func newMemoryStore[T any](
	keyOf func(T) string,
) *memoryStore[T] {
	return &memoryStore[T]{rows: map[string]T{}, keyOf: keyOf}
}

func codeOf(err error) problem.Code {
	if err == nil {
		return ""
	}
	return problem.CodeOf(err)
}
