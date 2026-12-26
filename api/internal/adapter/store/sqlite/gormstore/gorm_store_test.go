package gormstore_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite/gormstore"
)

type project struct {
	ID   string `gorm:"primaryKey"`
	Name string
}

func openStore[T any, K comparable](
	path string,
) (
	store.ScopedStore[T, K],
	error,
) {
	db, err := sqlite.OpenDB(path)
	if err != nil {
		return nil, err
	}
	return gormstore.NewFromDB[T, K](db)
}

func newProjectStore(
	t *testing.T,
) (
	context.Context,
	store.Store[project, string],
) {
	t.Helper()
	s, err := openStore[project, string](":memory:")
	require.NoError(t, err)
	return context.Background(), s
}

type noPrimaryKey struct {
	Name string
}

type badSchemaField struct {
	F func()
}

type scopedFixture struct {
	ID        string `gorm:"primaryKey" json:"id"`
	RepoID    string `json:"repoId"`
	ProjectID string `json:"projectId"`
	ParentID  string `json:"parentId,omitempty"`
	Name      string `json:"name"`
	Order     int    `json:"order"`
}

func newScopedFixtureStore(
	t *testing.T,
) (
	context.Context,
	store.ScopedStore[scopedFixture, string],
) {
	t.Helper()
	s, err := openStore[scopedFixture, string](":memory:")
	require.NoError(t, err)
	return context.Background(), s
}

func TestGormStore_SaveAndFindByKey(t *testing.T) {
	ctx, s := newProjectStore(t)
	require.NoError(t, s.Save(ctx, project{ID: "p1", Name: "Alpha"}))
	got, err := s.FindByKey(ctx, "p1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Alpha", got.Name)
}

func TestGormStore_FindByKey_NotFound_ReturnsNil(t *testing.T) {
	ctx, s := newProjectStore(t)
	got, err := s.FindByKey(ctx, "missing")
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestGormStore_FindAll(t *testing.T) {
	ctx, s := newProjectStore(t)
	require.NoError(t, s.Save(ctx, project{ID: "p1"}))
	require.NoError(t, s.Save(ctx, project{ID: "p2"}))
	all, err := s.FindAll(ctx)
	require.NoError(t, err)
	assert.Len(t, all, 2)
}

func TestGormStore_Delete(t *testing.T) {
	ctx, s := newProjectStore(t)
	require.NoError(t, s.Save(ctx, project{ID: "p1"}))
	require.NoError(t, s.Delete(ctx, "p1"))
	got, err := s.FindByKey(ctx, "p1")
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestNew_InvalidPath_ReturnsError(t *testing.T) {
	_, err := openStore[project, string]("/nonexistent-dir-crowbar/x.db")
	assert.Error(t, err)
}

func TestGormStore_FindAll_Empty(t *testing.T) {
	ctx, s := newProjectStore(t)
	all, err := s.FindAll(ctx)
	require.NoError(t, err)
	assert.Empty(t, all)
}

func TestGormStore_FindAll_ContextCancelled(t *testing.T) {
	_, s := newProjectStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := s.FindAll(ctx)
	assert.Error(t, err)
}

func TestGormStore_FindByKey_ContextCancelled(t *testing.T) {
	_, s := newProjectStore(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := s.FindByKey(ctx, "p1")
	assert.Error(t, err)
}

func TestNew_NoPrimaryKeyField_ReturnsError(t *testing.T) {
	_, err := openStore[noPrimaryKey, string](":memory:")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no primary key field found")
}

func TestNewFromDB_AutoMigrateError(t *testing.T) {
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)

	_, err = gormstore.NewFromDB[badSchemaField, string](db)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "sqlite: migrate:")
}

func TestGormStore_FindWhere_NarrowsToTheMatchingRows(t *testing.T) {
	ctx, s := newScopedFixtureStore(t)
	require.NoError(t, s.Save(ctx, scopedFixture{ID: "f1", ProjectID: "p1", RepoID: "r1", Name: "a"}))
	require.NoError(t, s.Save(ctx, scopedFixture{ID: "f2", ProjectID: "p1", RepoID: "r2", Name: "b"}))
	require.NoError(t, s.Save(ctx, scopedFixture{ID: "f3", ProjectID: "p2", RepoID: "r1", Name: "c"}))

	got, err := s.FindWhere(ctx, scopedFixture{ProjectID: "p1", RepoID: "r1"})
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "f1", got[0].ID)
}

func TestGormStore_FindWhere_IgnoresZeroFields(t *testing.T) {
	ctx, s := newScopedFixtureStore(t)
	require.NoError(t, s.Save(ctx, scopedFixture{ID: "f1", ProjectID: "p1", RepoID: "r1", ParentID: "w1"}))
	require.NoError(t, s.Save(ctx, scopedFixture{ID: "f2", ProjectID: "p1", RepoID: "r1"}))

	got, err := s.FindWhere(ctx, scopedFixture{ProjectID: "p1", RepoID: "r1"})
	require.NoError(t, err)
	assert.Len(t, got, 2, "an empty ParentID in the prototype filters nothing")
}

func TestGormStore_FindWhere_NoMatchReturnsEmpty(t *testing.T) {
	ctx, s := newScopedFixtureStore(t)
	require.NoError(t, s.Save(ctx, scopedFixture{ID: "f1", ProjectID: "p1", RepoID: "r1"}))

	got, err := s.FindWhere(ctx, scopedFixture{ProjectID: "p9", RepoID: "r9"})
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestGormStore_OrderColumnRoundTrips(t *testing.T) {
	ctx, s := newScopedFixtureStore(t)
	require.NoError(t, s.Save(ctx, scopedFixture{ID: "f1", ProjectID: "p1", RepoID: "r1", Order: 7}))

	got, err := s.FindByKey(ctx, "f1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, 7, got.Order)
}

func TestGormStore_FindWhere_ClosedDB_ReturnsError(t *testing.T) {
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	s, err := gormstore.NewFromDB[scopedFixture, string](db)
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())

	_, err = s.FindWhere(context.Background(), scopedFixture{ProjectID: "p1"})
	assert.Error(t, err)
}

func TestGormStore_FindAny_ReturnsTheRowsOfEveryMatch(t *testing.T) {
	ctx, s := newScopedFixtureStore(t)
	require.NoError(t, s.Save(ctx, scopedFixture{ID: "f1", ProjectID: "p1", RepoID: "r1"}))
	require.NoError(t, s.Save(ctx, scopedFixture{ID: "f2", ProjectID: "p2", RepoID: "r2"}))
	require.NoError(t, s.Save(ctx, scopedFixture{ID: "f3", ProjectID: "p1", RepoID: "r2"}))

	got, err := s.FindAny(ctx, []scopedFixture{{ProjectID: "p1", RepoID: "r1"}, {ProjectID: "p2"}})
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.ElementsMatch(t, []string{"f1", "f2"}, []string{got[0].ID, got[1].ID})

	none, err := s.FindAny(ctx, nil)
	require.NoError(t, err)
	assert.Empty(t, none)
}

func TestGormStore_FindAny_ClosedDB_ReturnsError(t *testing.T) {
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	s, err := gormstore.NewFromDB[scopedFixture, string](db)
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())

	_, err = s.FindAny(context.Background(), []scopedFixture{{ProjectID: "p1"}})
	assert.Error(t, err)
}
