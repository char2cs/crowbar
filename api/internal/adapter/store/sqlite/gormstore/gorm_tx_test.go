package gormstore_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/char2cs/crowbar/api/internal/adapter/store"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite/gormstore"
)

type outboxRow struct {
	ID   uint `gorm:"primaryKey;autoIncrement"`
	Kind string
}

var errAbort = errors.New("abort")

func newAtomicStore(
	t *testing.T,
) store.Store[project, string] {
	t.Helper()
	db, err := sqlite.OpenDB(":memory:")
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&outboxRow{}))
	s, err := gormstore.NewFromDB[project, string](db)
	require.NoError(t, err)
	return s
}

func appendOutbox(
	tx store.Tx[project, string],
	kind string,
) error {
	native, ok := tx.Native().(*gorm.DB)
	if !ok {
		return errAbort
	}
	return native.Create(&outboxRow{Kind: kind}).Error
}

func countOutbox(
	t *testing.T,
	s store.Store[project, string],
) (
	n int,
) {
	t.Helper()
	err := s.Atomically(context.Background(), func(tx store.Tx[project, string]) error {
		native, ok := tx.Native().(*gorm.DB)
		require.True(t, ok)
		var total int64
		if err := native.Model(&outboxRow{}).Count(&total).Error; err != nil {
			return err
		}
		n = int(total)
		return nil
	})
	require.NoError(t, err)
	return n
}

func TestAtomically_CommitsRowAndOutboxTogether(t *testing.T) {
	s := newAtomicStore(t)
	ctx := context.Background()

	err := s.Atomically(ctx, func(tx store.Tx[project, string]) error {
		if err := tx.Save(ctx, project{ID: "p1", Name: "Alpha"}); err != nil {
			return err
		}
		return appendOutbox(tx, "project.created")
	})

	require.NoError(t, err)
	got, err := s.FindByKey(ctx, "p1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, 1, countOutbox(t, s))
}

func TestAtomically_FailingFnLeavesNoRowAndNoOutbox(t *testing.T) {
	s := newAtomicStore(t)
	ctx := context.Background()

	err := s.Atomically(ctx, func(tx store.Tx[project, string]) error {
		if err := tx.Save(ctx, project{ID: "p1", Name: "Alpha"}); err != nil {
			return err
		}
		if err := appendOutbox(tx, "project.created"); err != nil {
			return err
		}
		return errAbort
	})

	require.ErrorIs(t, err, errAbort)
	got, err := s.FindByKey(ctx, "p1")
	require.NoError(t, err)
	assert.Nil(t, got)
	assert.Zero(t, countOutbox(t, s))
}

func TestAtomically_TxReadsItsOwnWrites(t *testing.T) {
	s := newAtomicStore(t)
	ctx := context.Background()

	err := s.Atomically(ctx, func(tx store.Tx[project, string]) error {
		if err := tx.Save(ctx, project{ID: "p1", Name: "Alpha"}); err != nil {
			return err
		}
		got, err := tx.FindByKey(ctx, "p1")
		require.NoError(t, err)
		require.NotNil(t, got)
		all, err := tx.FindAll(ctx)
		require.NoError(t, err)
		assert.Len(t, all, 1)
		return tx.Delete(ctx, "p1")
	})

	require.NoError(t, err)
	all, err := s.FindAll(ctx)
	require.NoError(t, err)
	assert.Empty(t, all)
}

func TestAtomically_ConcurrentReadThenWriteAllCommitOnPool(t *testing.T) {
	const writers = 16
	db, err := sqlite.OpenReadPoolDB(filepath.Join(t.TempDir(), "pool.db"))
	require.NoError(t, err)
	s, err := gormstore.NewFromDB[project, string](db)
	require.NoError(t, err)
	ctx := context.Background()
	require.NoError(t, s.Save(ctx, project{ID: "seed", Name: "0"}))

	errs := make([]error, writers)
	var wg sync.WaitGroup
	for i := range writers {
		wg.Go(func() { errs[i] = saveAfterReading(ctx, s, i) })
	}
	wg.Wait()

	for i, err := range errs {
		require.NoError(t, err, "writer %d", i)
	}
	all, err := s.FindAll(ctx)
	require.NoError(t, err)
	assert.Len(t, all, writers+1)
}

func saveAfterReading(
	ctx context.Context,
	s store.ScopedStore[project, string],
	i int,
) error {
	return s.Atomically(ctx, func(tx store.Tx[project, string]) error {
		if _, err := tx.FindByKey(ctx, "seed"); err != nil {
			return err
		}
		return tx.Save(ctx, project{ID: fmt.Sprintf("p%d", i), Name: "n"})
	})
}
