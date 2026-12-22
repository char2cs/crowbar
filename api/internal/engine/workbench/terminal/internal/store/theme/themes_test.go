package theme

import (
	"context"
	"errors"
	"maps"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite/gormstore"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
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

func themeKey(
	t Row,
) string {
	return t.ID
}

func setAll(
	ctx context.Context,
	t *testing.T,
	s *Themes,
	themes []Row,
) {
	t.Helper()
	for _, theme := range themes {
		require.NoError(t, s.Set(ctx, theme))
	}
}

func TestStoreThemes_GetBeforeSet(t *testing.T) {
	s := NewThemes(newMemRows(themeKey))

	_, ok, err := s.Get(context.Background())

	require.NoError(t, err)
	assert.False(t, ok)
}

func TestStoreThemes_SetReplacesPrevious(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		sets []Row
		want Row
	}{
		{
			name: "single",
			sets: []Row{{Background: "#000", Foreground: "#fff"}},
			want: Row{ID: "host", Background: "#000", Foreground: "#fff"},
		},
		{
			name: "second wins",
			sets: []Row{
				{Background: "#000", Foreground: "#fff"},
				{Background: "#111", Foreground: "#eee"},
			},
			want: Row{ID: "host", Background: "#111", Foreground: "#eee"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows := newMemRows(themeKey)
			s := NewThemes(rows)

			setAll(ctx, t, s, tt.sets)

			got, ok, err := s.Get(ctx)
			require.NoError(t, err)
			require.True(t, ok)
			assert.Equal(t, tt.want, got)
			assert.Len(t, rows.rows, 1)
		})
	}
}

func TestStoreThemes_WrapsStoreFailures(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		call func(s *Themes) error
	}{
		{name: "get", call: func(s *Themes) error {
			_, _, err := s.Get(ctx)
			return err
		}},
		{name: "set", call: func(s *Themes) error {
			return s.Set(ctx, Row{})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows := newMemRows(themeKey)
			rows.fail()

			assert.ErrorIs(t, tt.call(NewThemes(rows)), errStoreDown)
		})
	}
}

func TestStoreThemes_PersistAcrossReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "terminal.db")
	open := func() *Themes {
		db, err := sqlite.OpenDB(path)
		require.NoError(t, err)
		t.Cleanup(func() {
			sqlDB, err := db.DB()
			require.NoError(t, err)
			_ = sqlDB.Close()
		})
		rows, err := gormstore.NewFromDB[Row, string](db)
		require.NoError(t, err)
		return NewThemes(rows)
	}
	require.NoError(t, open().Set(ctx, Row{Background: "#101010", Foreground: "#f0f0f0"}))

	got, ok, err := open().Get(ctx)

	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, Row{ID: "host", Background: "#101010", Foreground: "#f0f0f0"}, got)
}
