package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/internal/spy"
	"github.com/char2cs/crowbar/api/internal/core/readonce"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func TestGet_ReturnsTheSpaceRevAndTheOutboxOffsetItReflects(t *testing.T) {
	f := spy.Open(t)
	ctx := context.Background()
	first := spy.AggregateOf(t, spy.UserFolder(t, "first"))
	both := spy.AggregateOf(t, spy.UserFolder(t, "first"), spy.UserFolder(t, "second"))
	require.NoError(t, f.Project(t, spy.AggregateOf(t), first, 1))
	require.NoError(t, f.Project(t, first, both, 2))

	snapshot, err := f.Store.Get(ctx, spy.TestSpace)

	require.NoError(t, err)
	assert.EqualValues(t, 2, snapshot.Rev)
	assert.Len(t, f.Facts(t), int(snapshot.Offset))
	assert.Len(t, snapshot.Tree.Folders(), 2)
	assert.Equal(t, spy.TestSpace, snapshot.Tree.Space())
}

func TestGet_UnknownSpaceIsEmpty(t *testing.T) {
	f := spy.Open(t)

	snapshot, err := f.Store.Get(context.Background(), "nobody")

	require.NoError(t, err)
	assert.Equal(t, tree.Empty("nobody"), snapshot.Tree)
	assert.Zero(t, snapshot.Rev)
	assert.Zero(t, snapshot.Offset)
}

func TestGet_ReadsOncePerReadSession(t *testing.T) {
	f := spy.Open(t)
	ctx, end := readonce.Begin(context.Background())
	defer end()
	first := spy.AggregateOf(t, spy.UserFolder(t, "first"))
	require.NoError(t, f.Project(t, spy.AggregateOf(t), first, 1))
	seen, err := f.Store.Get(ctx, spy.TestSpace)
	require.NoError(t, err)
	both := spy.AggregateOf(t, spy.UserFolder(t, "first"), spy.UserFolder(t, "second"))
	require.NoError(t, f.Project(t, first, both, 2))

	again, err := f.Store.Get(ctx, spy.TestSpace)
	fresh, freshErr := f.Store.Get(context.Background(), spy.TestSpace)

	require.NoError(t, err)
	require.NoError(t, freshErr)
	assert.Equal(t, seen, again)
	assert.Len(t, fresh.Tree.Folders(), 2)
}

func TestGet_ReadsWhileAWriterHoldsTheDatabase(t *testing.T) {
	f := spy.Open(t)
	ctx, cancel := context.WithTimeout(context.Background(), readWindow)
	defer cancel()
	var snapshot store.Snapshot
	var readErr error

	writeErr := f.Events.Atomically(context.Background(), func(models.Tx) error {
		snapshot, readErr = f.Store.Get(ctx, spy.TestSpace)
		return nil
	})

	require.NoError(t, writeErr)
	require.NoError(t, readErr)
	assert.Equal(t, tree.Empty(spy.TestSpace), snapshot.Tree)
}

const readWindow = 2 * time.Second
