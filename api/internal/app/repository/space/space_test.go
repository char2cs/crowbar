package space_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	repo "github.com/char2cs/crowbar/api/internal/app/repository/space"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	reader, creator, editor, icons, remover, err := repo.New(db)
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

func TestRepository_CommandsPersist(t *testing.T) {
	ctx := context.Background()
	r := open(t, filepath.Join(t.TempDir(), "space.db"))

	created, err := r.Create(ctx, "s1", "Work", "/work")
	require.NoError(t, err)
	again, err := r.Create(ctx, "s1", "Other", "/other")
	require.NoError(t, err)
	renamed, err := r.Rename(ctx, "s1", " Home ")
	require.NoError(t, err)
	iconed, err := r.SetEmoji(ctx, "s1", "R")
	require.NoError(t, err)
	imaged, err := r.SetImage(ctx, "s1")
	require.NoError(t, err)
	cleared, err := r.ClearIcon(ctx, "s1")
	require.NoError(t, err)

	assert.Equal(t, created, again)
	assert.Equal(t, "Home", renamed.Name)
	assert.Equal(t, space.Icon{Emoji: "R"}, iconed.Icon)
	assert.Equal(t, space.Icon{HasImage: true, ImageVersion: 1}, imaged.Icon)
	assert.Equal(t, space.Icon{ImageVersion: 1}, cleared.Icon)
	stored, err := r.Get(ctx, "s1")
	require.NoError(t, err)
	assert.Equal(t, cleared, stored)
}

func TestRepository_ReorderKeepsOrderGapFree(t *testing.T) {
	ctx := context.Background()
	r := open(t, filepath.Join(t.TempDir(), "space.db"))
	for _, id := range []string{"a", "b", "c"} {
		_, err := r.Create(ctx, id, id, "/"+id)
		require.NoError(t, err)
	}

	moved, err := r.Reorder(ctx, "c", 0)

	require.NoError(t, err)
	assert.Equal(t, 0, moved.Order)
	listed, err := r.List(ctx)
	require.NoError(t, err)
	got := map[string]int{}
	for _, s := range listed {
		got[s.ID] = s.Order
	}
	assert.Equal(t, map[string]int{"a": 1, "b": 2, "c": 0}, got)
}

func TestRepository_UnknownIDIsNotFound(t *testing.T) {
	ctx := context.Background()
	r := open(t, filepath.Join(t.TempDir(), "space.db"))
	_, getErr := r.Get(ctx, "nope")
	_, renameErr := r.Rename(ctx, "nope", "x")
	_, reorderErr := r.Reorder(ctx, "nope", 0)

	for _, err := range []error{getErr, renameErr, reorderErr} {
		require.ErrorIs(t, err, problem.ErrNotFound)
	}
}
