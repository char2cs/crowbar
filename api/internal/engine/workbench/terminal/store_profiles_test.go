package terminal_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

func profileKey(
	p terminal.StoreProfile,
) string {
	return p.ID
}

func newProfiles() (
	*terminal.StoreProfiles,
	*memRows[terminal.StoreProfile],
) {
	rows := newMemRows(profileKey)
	return terminal.NewStoreProfiles(rows), rows
}

func TestStoreProfiles_Create(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name  string
		input terminal.StoreProfile
	}{
		{
			name: "every field",
			input: terminal.StoreProfile{
				Name:             "Build",
				Shell:            "/bin/zsh",
				StartupDirectory: "/work",
				StartupCommands:  terminal.StoreCommands{"make", "ls"},
				Icon:             "hammer",
				Color:            "red",
			},
		},
		{name: "name only", input: terminal.StoreProfile{Name: "Bare"}},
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

	first, err := s.Create(ctx, terminal.StoreProfile{Name: "a"})
	require.NoError(t, err)
	second, err := s.Create(ctx, terminal.StoreProfile{Name: "b"})
	require.NoError(t, err)

	assert.NotEqual(t, first.ID, second.ID)
	list, err := s.List(ctx)
	require.NoError(t, err)
	assert.Len(t, list, 2)
}

func TestStoreProfiles_Update(t *testing.T) {
	ctx := context.Background()
	s, _ := newProfiles()
	created, err := s.Create(ctx, terminal.StoreProfile{Name: "old", StartupCommands: terminal.StoreCommands{"a"}})
	require.NoError(t, err)

	created.Name = "new"
	created.StartupCommands = terminal.StoreCommands{"b", "c"}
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

	_, err := s.Update(context.Background(), terminal.StoreProfile{Name: "x"})

	require.ErrorIs(t, err, terminal.ErrProfileIDMissing)
	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
}

func TestStoreProfiles_Delete(t *testing.T) {
	ctx := context.Background()
	s, _ := newProfiles()
	kept, err := s.Create(ctx, terminal.StoreProfile{Name: "kept"})
	require.NoError(t, err)
	gone, err := s.Create(ctx, terminal.StoreProfile{Name: "gone"})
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
		call func(s *terminal.StoreProfiles) error
	}{
		{name: "list", call: func(s *terminal.StoreProfiles) error {
			_, err := s.List(ctx)
			return err
		}},
		{name: "get", call: func(s *terminal.StoreProfiles) error {
			_, _, err := s.Get(ctx, "x")
			return err
		}},
		{name: "create", call: func(s *terminal.StoreProfiles) error {
			_, err := s.Create(ctx, terminal.StoreProfile{})
			return err
		}},
		{name: "update", call: func(s *terminal.StoreProfiles) error {
			_, err := s.Update(ctx, terminal.StoreProfile{ID: "x"})
			return err
		}},
		{name: "delete", call: func(s *terminal.StoreProfiles) error {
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
	rows, err := sqlite.NewFromDB[terminal.StoreProfile, string](db)
	require.NoError(t, err)
	s := terminal.NewStoreProfiles(rows)

	created, err := s.Create(ctx, terminal.StoreProfile{
		Name:            "Build",
		StartupCommands: terminal.StoreCommands{"make", "test"},
	})
	require.NoError(t, err)

	got, ok, err := s.Get(ctx, created.ID)
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, created, got)
}
