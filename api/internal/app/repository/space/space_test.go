package space_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	repo "github.com/char2cs/crowbar/api/internal/app/repository/space"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type handle struct {
	repo.Reader
	repo.Creator
	repo.Editor
	repo.Icons
}

func open(
	t *testing.T,
	path string,
) handle {
	t.Helper()
	db, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		_ = sqlDB.Close()
	})
	reader, creator, editor, icons, _, err := repo.New(context.Background(), db)
	require.NoError(t, err)
	return handle{Reader: reader, Creator: creator, Editor: editor, Icons: icons}
}

func TestRepository_SurvivesReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "space.db")
	first := open(t, path)
	_, err := first.Create(ctx, "s1", "Work", "/work")
	require.NoError(t, err)

	reopened := open(t, path)

	got, err := reopened.Get(ctx, "s1")
	require.NoError(t, err)
	assert.Equal(t, space.Space{ID: "s1", Name: "Work", Root: "/work"}, got)
}
