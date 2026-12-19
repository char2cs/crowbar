package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/core/readonce"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func TestGet_ReturnsTheSpaceRevAndTheOutboxOffsetItReflects(t *testing.T) {
	f := open(t)
	ctx := context.Background()
	first := aggregateOf(t, userFolder(t, "first"))
	both := aggregateOf(t, userFolder(t, "first"), userFolder(t, "second"))
	require.NoError(t, f.project(t, aggregateOf(t), first, 1))
	require.NoError(t, f.project(t, first, both, 2))

	snapshot, err := f.store.Get(ctx, testSpace)

	require.NoError(t, err)
	assert.EqualValues(t, 2, snapshot.Rev)
	assert.Len(t, f.facts(t), int(snapshot.Offset))
	assert.Len(t, snapshot.Tree.Folders(), 2)
	assert.Equal(t, testSpace, snapshot.Tree.Space())
}

func TestGet_UnknownSpaceIsEmpty(t *testing.T) {
	f := open(t)

	snapshot, err := f.store.Get(context.Background(), "nobody")

	require.NoError(t, err)
	assert.Equal(t, tree.Empty("nobody"), snapshot.Tree)
	assert.Zero(t, snapshot.Rev)
	assert.Zero(t, snapshot.Offset)
}

func TestGet_ReadsOncePerReadSession(t *testing.T) {
	f := open(t)
	ctx, end := readonce.Begin(context.Background())
	defer end()
	first := aggregateOf(t, userFolder(t, "first"))
	require.NoError(t, f.project(t, aggregateOf(t), first, 1))
	seen, err := f.store.Get(ctx, testSpace)
	require.NoError(t, err)
	both := aggregateOf(t, userFolder(t, "first"), userFolder(t, "second"))
	require.NoError(t, f.project(t, first, both, 2))

	again, err := f.store.Get(ctx, testSpace)
	fresh, freshErr := f.store.Get(context.Background(), testSpace)

	require.NoError(t, err)
	require.NoError(t, freshErr)
	assert.Equal(t, seen, again)
	assert.Len(t, fresh.Tree.Folders(), 2)
}

func TestGet_ReadsWhileAWriterHoldsTheDatabase(t *testing.T) {
	f := open(t)
	ctx, cancel := context.WithTimeout(context.Background(), readWindow)
	defer cancel()
	var snapshot store.Snapshot
	var readErr error

	writeErr := f.events.Atomically(context.Background(), func(models.Tx) error {
		snapshot, readErr = f.store.Get(ctx, testSpace)
		return nil
	})

	require.NoError(t, writeErr)
	require.NoError(t, readErr)
	assert.Equal(t, tree.Empty(testSpace), snapshot.Tree)
}

const readWindow = 2 * time.Second
