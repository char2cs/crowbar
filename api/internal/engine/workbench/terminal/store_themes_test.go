package terminal_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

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
