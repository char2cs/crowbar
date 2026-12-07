package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/outbox"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/space/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

var errAbort = errors.New("abort")

func open(
	t *testing.T,
) (
	*store.Store,
	*gorm.DB,
) {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		_ = sqlDB.Close()
	})
	s, err := store.New(context.Background(), db)
	require.NoError(t, err)
	return s, db
}

func saveAll(
	t *testing.T,
	s *store.Store,
	spaces ...space.Space,
) {
	t.Helper()
	for _, sp := range spaces {
		err := s.Atomically(context.Background(), func(tx store.Tx) error {
			return tx.Save(context.Background(), sp)
		})
		require.NoError(t, err)
	}
}

func TestStore_RoundTripsEveryField(t *testing.T) {
	ctx := context.Background()
	s, _ := open(t)
	want := space.Space{
		ID:    "s1",
		Name:  "Work",
		Root:  "/work",
		Icon:  space.Icon{Emoji: "R", HasImage: true, ImageVersion: 3},
		Order: 2,
	}
	saveAll(t, s, want)

	got, ok, err := s.Find(ctx, "s1")

	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, want, got)
	listed, err := s.List(ctx)
	require.NoError(t, err)
	assert.Equal(t, []space.Space{want}, listed)
}

func TestStore_FindUnknownReportsNotFound(t *testing.T) {
	s, _ := open(t)

	_, ok, err := s.Find(context.Background(), "nope")

	require.NoError(t, err)
	assert.False(t, ok)
}

func TestStore_ListIsEmptyWithoutRows(t *testing.T) {
	s, _ := open(t)

	listed, err := s.List(context.Background())

	require.NoError(t, err)
	assert.Empty(t, listed)
}

func TestAtomically_FailureRollsBackRowsAndFacts(t *testing.T) {
	ctx := context.Background()
	s, db := open(t)

	err := s.Atomically(ctx, func(tx store.Tx) error {
		if err := tx.Save(ctx, space.Space{ID: "s1"}); err != nil {
			return err
		}
		if err := tx.Append(ctx, []byte("fact")); err != nil {
			return err
		}
		return errAbort
	})

	require.ErrorIs(t, err, errAbort)
	listed, err := s.List(ctx)
	require.NoError(t, err)
	assert.Empty(t, listed)
	box, err := outbox.New(ctx, db)
	require.NoError(t, err)
	entries, err := box.ReadFrom(ctx, 0, 10)
	require.NoError(t, err)
	assert.Empty(t, entries)
}
