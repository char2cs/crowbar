package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
)

var errAbort = errors.New("abort")

type nativeless struct {
	models.Tx
}

func (nativeless) Native() any {
	return nil
}

func TestProject_RollbackRemovesRowsAndFacts(t *testing.T) {
	f := spy.Open(t)
	ctx := context.Background()
	after := spy.AggregateOf(t, spy.UserFolder(t, "first"))

	err := f.Events.Atomically(ctx, func(tx models.Tx) error {
		require.NoError(t, store.Project(ctx, tx, models.Event[ledger.Aggregate]{
			Version:           1,
			Aggregate:         after,
			PreviousAggregate: ledger.NewAggregate(spy.TestSpace),
		}))
		return errAbort
	})

	require.ErrorIs(t, err, errAbort)
	assert.Empty(t, f.Facts(t))
	snapshot, err := f.Store.Get(ctx, spy.TestSpace)
	require.NoError(t, err)
	assert.Empty(t, snapshot.Tree.Folders())
	assert.Zero(t, snapshot.Rev)
}

func TestProject_RefusesATransactionWithoutASQLHandle(t *testing.T) {
	err := store.Project(context.Background(), nativeless{}, models.Event[ledger.Aggregate]{})

	assert.ErrorIs(t, err, store.ErrNativeTx)
}
