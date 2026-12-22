package session

import (
	"context"
	"errors"
	"maps"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/store/row"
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
	all []T,
	err error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failed != nil {
		return nil, m.failed
	}
	return slices.Collect(maps.Values(m.rows)), nil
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
	fn func(tx row.Tx[T]) error,
) error {
	return fn(m)
}

func (m *memRows[T]) Native() any {
	return nil
}

func (m *memRows[T]) fail() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failed = errStoreDown
}

type steppingClock struct {
	now time.Time
}

func (c *steppingClock) tick() time.Time {
	c.now = c.now.Add(time.Hour)
	return c.now
}

func sessionKey(
	s Row,
) string {
	return s.ID
}

func newSessions() (
	sessions *Sessions,
	rows *memRows[Row],
	clock *steppingClock,
) {
	clock = &steppingClock{now: time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)}
	rows = newMemRows(sessionKey)
	return NewSessions(rows, clock.tick), rows, clock
}

func TestStoreSessions_SaveKeepsCreatedAt(t *testing.T) {
	ctx := context.Background()
	s, _, clock := newSessions()
	first := Row{ID: "s1", ThreadID: "t1", State: "running", LastActiveAt: clock.now}
	require.NoError(t, s.Save(ctx, first))

	second := first
	second.State = "idle"
	second.LastActiveAt = clock.now.Add(5 * time.Hour)
	require.NoError(t, s.Save(ctx, second))

	list, err := s.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "idle", list[0].State)
	assert.Equal(t, time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC), list[0].CreatedAt)
	assert.Equal(t, second.LastActiveAt, list[0].LastActiveAt)
}

func TestStoreSessions_SaveRoundTripsFields(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name    string
		session Row
	}{
		{
			name: "thread session",
			session: Row{
				ID: "a", ThreadID: "t", SpaceID: "sp", CWD: "/x", Shell: "sh", ProfileID: "p", State: "running",
			},
		},
		{
			name:    "space session",
			session: Row{ID: "b", SpaceID: "sp", CWD: "/", State: "exited"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _, _ := newSessions()
			require.NoError(t, s.Save(ctx, tt.session))

			list, err := s.List(ctx)
			require.NoError(t, err)
			require.Len(t, list, 1)
			want := tt.session
			want.CreatedAt = list[0].CreatedAt
			assert.Equal(t, want, list[0])
			assert.False(t, list[0].CreatedAt.IsZero())
		})
	}
}

func TestStoreSessions_Delete(t *testing.T) {
	ctx := context.Background()
	s, _, _ := newSessions()
	require.NoError(t, s.Save(ctx, Row{ID: "keep"}))
	require.NoError(t, s.Save(ctx, Row{ID: "drop"}))

	require.NoError(t, s.Delete(ctx, "drop"))

	list, err := s.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "keep", list[0].ID)
}

func TestStoreSessions_DeleteUnknownIsNoOp(t *testing.T) {
	s, _, _ := newSessions()

	assert.NoError(t, s.Delete(context.Background(), "missing"))
}

func TestStoreSessions_ListEmpty(t *testing.T) {
	s, _, _ := newSessions()

	list, err := s.List(context.Background())

	require.NoError(t, err)
	assert.Empty(t, list)
}

func TestStoreSessions_WrapsStoreFailures(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		call func(s *Sessions) error
	}{
		{name: "save", call: func(s *Sessions) error {
			return s.Save(ctx, Row{ID: "x"})
		}},
		{name: "delete", call: func(s *Sessions) error {
			return s.Delete(ctx, "x")
		}},
		{name: "list", call: func(s *Sessions) error {
			_, err := s.List(ctx)
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, rows, _ := newSessions()
			rows.fail()

			assert.ErrorIs(t, tt.call(s), errStoreDown)
		})
	}
}
