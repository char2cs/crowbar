package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/readonce"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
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
	assert.Equal(t, folder.Empty("nobody"), snapshot.Tree)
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
