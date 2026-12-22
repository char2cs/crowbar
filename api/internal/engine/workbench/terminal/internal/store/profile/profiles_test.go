package profile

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
	"github.com/char2cs/crowbar/api/internal/domain/problem"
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

func profileKey(
	p Row,
) string {
	return p.ID
}

func newProfiles() (
	*Profiles,
	*memRows[Row],
) {
	rows := newMemRows(profileKey)
	return NewProfiles(rows), rows
}

func TestStoreProfiles_Create(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name  string
		input Row
	}{
		{
			name: "every field",
			input: Row{
				Name:             "Build",
				Shell:            "/bin/zsh",
				StartupDirectory: "/work",
				StartupCommands:  Commands{"make", "ls"},
				Icon:             "hammer",
				Color:            "red",
			},
		},
		{name: "name only", input: Row{Name: "Bare"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, _ := newProfiles()

			created, err := s.Create(ctx, tt.input)
			require.NoError(t, err)
			assert.NotEmpty(t, created.ID)

			want := tt.input
			want.ID = created.ID
			got, ok, err := s.Get(ctx, created.ID)
			require.NoError(t, err)
			require.True(t, ok)
			assert.Equal(t, want, got)
		})
	}
}

func TestStoreProfiles_CreateAssignsDistinctIDs(t *testing.T) {
	ctx := context.Background()
	s, _ := newProfiles()

	first, err := s.Create(ctx, Row{Name: "a"})
	require.NoError(t, err)
	second, err := s.Create(ctx, Row{Name: "b"})
	require.NoError(t, err)

	assert.NotEqual(t, first.ID, second.ID)
	list, err := s.List(ctx)
	require.NoError(t, err)
	assert.Len(t, list, 2)
}

func TestStoreProfiles_Update(t *testing.T) {
	ctx := context.Background()
	s, _ := newProfiles()
	created, err := s.Create(ctx, Row{Name: "old", StartupCommands: Commands{"a"}})
	require.NoError(t, err)

	created.Name = "new"
	created.StartupCommands = Commands{"b", "c"}
	updated, err := s.Update(ctx, created)
	require.NoError(t, err)
	assert.Equal(t, created, updated)

	got, ok, err := s.Get(ctx, created.ID)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, created, got)
}

func TestStoreProfiles_UpdateRejectsMissingID(t *testing.T) {
	s, _ := newProfiles()

	_, err := s.Update(context.Background(), Row{Name: "x"})

	require.ErrorIs(t, err, ErrIDMissing)
	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
}

func TestStoreProfiles_Delete(t *testing.T) {
	ctx := context.Background()
	s, _ := newProfiles()
	kept, err := s.Create(ctx, Row{Name: "kept"})
	require.NoError(t, err)
	gone, err := s.Create(ctx, Row{Name: "gone"})
	require.NoError(t, err)

	require.NoError(t, s.Delete(ctx, gone.ID))

	_, ok, err := s.Get(ctx, gone.ID)
	require.NoError(t, err)
	assert.False(t, ok)
	list, err := s.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, kept.ID, list[0].ID)
}

func TestStoreProfiles_DeleteUnknownIsNoOp(t *testing.T) {
	s, _ := newProfiles()

	assert.NoError(t, s.Delete(context.Background(), "missing"))
}

func TestStoreProfiles_ListEmpty(t *testing.T) {
	s, _ := newProfiles()

	list, err := s.List(context.Background())

	require.NoError(t, err)
	assert.Empty(t, list)
}

func TestStoreProfiles_GetUnknown(t *testing.T) {
	s, _ := newProfiles()

	_, ok, err := s.Get(context.Background(), "missing")

	require.NoError(t, err)
	assert.False(t, ok)
}

func TestStoreProfiles_WrapsStoreFailures(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		call func(s *Profiles) error
	}{
		{name: "list", call: func(s *Profiles) error {
			_, err := s.List(ctx)
			return err
		}},
		{name: "get", call: func(s *Profiles) error {
			_, _, err := s.Get(ctx, "x")
			return err
		}},
		{name: "create", call: func(s *Profiles) error {
			_, err := s.Create(ctx, Row{})
			return err
		}},
		{name: "update", call: func(s *Profiles) error {
			_, err := s.Update(ctx, Row{ID: "x"})
			return err
		}},
		{name: "delete", call: func(s *Profiles) error {
			return s.Delete(ctx, "x")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, rows := newProfiles()
			rows.fail()

			assert.ErrorIs(t, tt.call(s), errStoreDown)
		})
	}
}

func TestStoreProfiles_PersistInSQLite(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), "terminal.db"))
	require.NoError(t, err)
	rows, err := gormstore.NewFromDB[Row, string](db)
	require.NoError(t, err)
	s := NewProfiles(rows)

	created, err := s.Create(ctx, Row{
		Name:            "Build",
		StartupCommands: Commands{"make", "test"},
	})
	require.NoError(t, err)

	got, ok, err := s.Get(ctx, created.ID)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, created, got)
}
