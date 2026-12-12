package space_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	repo "github.com/char2cs/crowbar/api/internal/app/repository/space"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

var _ structure.SpaceRecords = repo.Remover(nil)

type handle struct {
	repo.Remover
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
	reader, creator, editor, icons, remover, _, err := repo.New(context.Background(), db)
	require.NoError(t, err)
	return handle{Remover: remover, Reader: reader, Creator: creator, Editor: editor, Icons: icons}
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

func TestRepository_Delete(t *testing.T) {
	tests := []struct {
		name string
		id   string
		code problem.Code
	}{
		{"a space is removed", "s1", ""},
		{"an unknown space is not found", "ghost", problem.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			h := open(t, filepath.Join(t.TempDir(), "space.db"))
			_, err := h.Create(ctx, "s1", "Work", "/work")
			require.NoError(t, err)

			err = h.Delete(ctx, tc.id)

			assert.Equal(t, tc.code, codeOf(err))
			_, getErr := h.Get(ctx, "s1")
			assert.Equal(t, tc.id != "s1", getErr == nil)
		})
	}
}

func codeOf(
	err error,
) problem.Code {
	if err == nil {
		return ""
	}
	return problem.CodeOf(err)
}
