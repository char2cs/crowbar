package space_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	repo "github.com/char2cs/crowbar/api/internal/app/repository/space"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

func open(
	t *testing.T,
	path string,
) (
	db *gorm.DB,
	r *repo.Repository,
) {
	t.Helper()
	db, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		_ = sqlDB.Close()
	})
	r, err = repo.New(context.Background(), db)
	require.NoError(t, err)
	return db, r
}

func facts(
	t *testing.T,
	db *gorm.DB,
) (
	facts []event.Fact,
) {
	t.Helper()
	box, err := outbox.New(context.Background(), db)
	require.NoError(t, err)
	entries, err := box.ReadFrom(context.Background(), 0, 100)
	require.NoError(t, err)
	for _, e := range entries {
		var fact event.Fact
		require.NoError(t, json.Unmarshal(e.Fact, &fact))
		facts = append(facts, fact)
	}
	return facts
}

func TestRepository_CommandsPersistAndWriteTheirFacts(t *testing.T) {
	ctx := context.Background()
	db, r := open(t, filepath.Join(t.TempDir(), "space.db"))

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
	assert.Len(t, facts(t, db), 5)
}

func TestRepository_ReorderKeepsOrderGapFree(t *testing.T) {
	ctx := context.Background()
	_, r := open(t, filepath.Join(t.TempDir(), "space.db"))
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
	_, r := open(t, filepath.Join(t.TempDir(), "space.db"))
	_, getErr := r.Get(ctx, "nope")
	_, renameErr := r.Rename(ctx, "nope", "x")
	_, reorderErr := r.Reorder(ctx, "nope", 0)

	for _, err := range []error{getErr, renameErr, reorderErr} {
		require.ErrorIs(t, err, problem.ErrNotFound)
	}
}

func TestRepository_SurvivesReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "space.db")
	_, first := open(t, path)
	_, err := first.Create(ctx, "s1", "Work", "/work")
	require.NoError(t, err)

	_, reopened := open(t, path)

	got, err := reopened.Get(ctx, "s1")
	require.NoError(t, err)
	assert.Equal(t, space.Space{ID: "s1", Name: "Work", Root: "/work"}, got)
}
