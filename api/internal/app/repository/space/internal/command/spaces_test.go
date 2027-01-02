package command_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	repo "github.com/char2cs/crowbar/api/internal/app/repository/space"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestSpaces_ListAndGet(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), "space.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		require.NoError(t, sqlDB.Close())
	})
	roles, err := repo.New(db)
	require.NoError(t, err)
	for _, id := range []string{"a", "b"} {
		_, err := roles.Creator.Create(ctx, id, id, "/"+id, "")
		require.NoError(t, err)
	}

	listed, err := roles.Reader.List(ctx)
	require.NoError(t, err)
	found, err := roles.Reader.Get(ctx, "b")
	require.NoError(t, err)
	_, missing := roles.Reader.Get(ctx, "ghost")

	assert.Len(t, listed, 2)
	assert.Equal(t, "b", found.Name)
	require.ErrorIs(t, missing, problem.ErrNotFound)
}
