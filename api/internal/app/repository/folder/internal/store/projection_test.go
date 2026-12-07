package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
)

var errAbort = errors.New("abort")

type nativeless struct {
	models.Tx
}

func (nativeless) Native() any {
	return nil
}

func TestProject_RollbackRemovesRowsAndFacts(t *testing.T) {
	f := open(t)
	ctx := context.Background()
	after := aggregateOf(t, userFolder(t, "first"))

	err := f.events.Atomically(ctx, func(tx models.Tx) error {
		require.NoError(t, store.Project(ctx, tx, models.Event[store.Aggregate]{
			Version:           1,
			Aggregate:         after,
			PreviousAggregate: store.NewAggregate(testSpace),
		}))
		return errAbort
	})

	require.ErrorIs(t, err, errAbort)
	assert.Empty(t, f.facts(t))
	snapshot, err := f.store.Get(ctx, testSpace)
	require.NoError(t, err)
	assert.Empty(t, snapshot.Tree.Folders())
	assert.Zero(t, snapshot.Rev)
}

func TestProject_RefusesATransactionWithoutASQLHandle(t *testing.T) {
	err := store.Project(context.Background(), nativeless{}, models.Event[store.Aggregate]{})

	assert.ErrorIs(t, err, store.ErrNativeTx)
}
