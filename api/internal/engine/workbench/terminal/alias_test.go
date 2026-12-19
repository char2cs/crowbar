package terminal_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultLimits(t *testing.T) {
	assert.Equal(t, terminal.Limits{
		SoftPerOwner:    10,
		MaxSessions:     100,
		MaxModelBytes:   256 << 20,
		MaintenanceTick: 10 * time.Second,
	}, terminal.DefaultLimits())
}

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

func themeKey(
	t terminal.StoreTheme,
) string {
	return t.ID
}

func setAll(
	ctx context.Context,
	t *testing.T,
	s *terminal.StoreThemes,
	themes []terminal.StoreTheme,
) {
	t.Helper()
	for _, theme := range themes {
		require.NoError(t, s.Set(ctx, theme))
	}
}

func TestStoreThemes_GetBeforeSet(t *testing.T) {
	s := terminal.NewStoreThemes(newMemRows(themeKey))

	_, ok, err := s.Get(context.Background())

	require.NoError(t, err)
	assert.False(t, ok)
}

func TestStoreThemes_SetReplacesPrevious(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		sets []terminal.StoreTheme
		want terminal.StoreTheme
	}{
		{
			name: "single",
			sets: []terminal.StoreTheme{{Background: "#000", Foreground: "#fff"}},
			want: terminal.StoreTheme{ID: "host", Background: "#000", Foreground: "#fff"},
		},
		{
			name: "second wins",
			sets: []terminal.StoreTheme{
				{Background: "#000", Foreground: "#fff"},
				{Background: "#111", Foreground: "#eee"},
			},
			want: terminal.StoreTheme{ID: "host", Background: "#111", Foreground: "#eee"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows := newMemRows(themeKey)
			s := terminal.NewStoreThemes(rows)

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
		call func(s *terminal.StoreThemes) error
	}{
		{name: "get", call: func(s *terminal.StoreThemes) error {
			_, _, err := s.Get(ctx)
			return err
		}},
		{name: "set", call: func(s *terminal.StoreThemes) error {
			return s.Set(ctx, terminal.StoreTheme{})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows := newMemRows(themeKey)
			rows.fail()

			assert.ErrorIs(t, tt.call(terminal.NewStoreThemes(rows)), errStoreDown)
		})
	}
}

func TestStoreThemes_PersistAcrossReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "terminal.db")
	open := func() *terminal.StoreThemes {
		db, err := sqlite.OpenDB(path)
		require.NoError(t, err)
		t.Cleanup(func() {
			sqlDB, err := db.DB()
			require.NoError(t, err)
			_ = sqlDB.Close()
		})
		rows, err := sqlite.NewFromDB[terminal.StoreTheme, string](db)
		require.NoError(t, err)
		return terminal.NewStoreThemes(rows)
	}
	require.NoError(t, open().Set(ctx, terminal.StoreTheme{Background: "#101010", Foreground: "#f0f0f0"}))

	got, ok, err := open().Get(ctx)

	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, terminal.StoreTheme{ID: "host", Background: "#101010", Foreground: "#f0f0f0"}, got)
}

type steppingClock struct {
	now time.Time
}

func (c *steppingClock) tick() time.Time {
	c.now = c.now.Add(time.Hour)
	return c.now
}

func sessionKey(
	s terminal.StoreSession,
) string {
	return s.ID
}

func newSessions() (
	sessions *terminal.StoreSessions,
	rows *memRows[terminal.StoreSession],
	clock *steppingClock,
) {
	clock = &steppingClock{now: time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)}
	rows = newMemRows(sessionKey)
	return terminal.NewStoreSessions(rows, clock.tick), rows, clock
}

func TestStoreSessions_SaveKeepsCreatedAt(t *testing.T) {
	ctx := context.Background()
	s, _, clock := newSessions()
	first := terminal.StoreSession{ID: "s1", ThreadID: "t1", State: "running", LastActiveAt: clock.now}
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
		session terminal.StoreSession
	}{
		{
			name: "thread session",
			session: terminal.StoreSession{
				ID: "a", ThreadID: "t", SpaceID: "sp", CWD: "/x", Shell: "sh", ProfileID: "p", State: "running",
			},
		},
		{
			name:    "space session",
			session: terminal.StoreSession{ID: "b", SpaceID: "sp", CWD: "/", State: "exited"},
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
	require.NoError(t, s.Save(ctx, terminal.StoreSession{ID: "keep"}))
	require.NoError(t, s.Save(ctx, terminal.StoreSession{ID: "drop"}))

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
		call func(s *terminal.StoreSessions) error
	}{
		{name: "save", call: func(s *terminal.StoreSessions) error {
			return s.Save(ctx, terminal.StoreSession{ID: "x"})
		}},
		{name: "delete", call: func(s *terminal.StoreSessions) error {
			return s.Delete(ctx, "x")
		}},
		{name: "list", call: func(s *terminal.StoreSessions) error {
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
