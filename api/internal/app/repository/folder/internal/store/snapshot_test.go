package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/core/readonce"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

func TestGet_ReturnsTheSpaceRevAndTheOutboxOffsetItReflects(t *testing.T) {
	f := Open(t)
	ctx := context.Background()
	first := AggregateOf(t, UserFolder(t, "first"))
	both := AggregateOf(t, UserFolder(t, "first"), UserFolder(t, "second"))
	require.NoError(t, f.Project(t, AggregateOf(t), first, 1))
	require.NoError(t, f.Project(t, first, both, 2))

	snapshot, err := f.Store.Get(ctx, TestSpace)

	require.NoError(t, err)
	assert.EqualValues(t, 2, snapshot.Rev)
	assert.Len(t, f.Facts(t), int(snapshot.Offset))
	assert.Len(t, snapshot.Tree.Folders(), 2)
	assert.Equal(t, TestSpace, snapshot.Tree.Space())
}

func TestGet_UnknownSpaceIsEmpty(t *testing.T) {
	f := Open(t)

	snapshot, err := f.Store.Get(context.Background(), "nobody")

	require.NoError(t, err)
	assert.Equal(t, tree.Empty("nobody"), snapshot.Tree)
	assert.Zero(t, snapshot.Rev)
	assert.Zero(t, snapshot.Offset)
}

func TestGet_ReadsOncePerReadSession(t *testing.T) {
	f := Open(t)
	ctx, end := readonce.Begin(context.Background())
	defer end()
	first := AggregateOf(t, UserFolder(t, "first"))
	require.NoError(t, f.Project(t, AggregateOf(t), first, 1))
	seen, err := f.Store.Get(ctx, TestSpace)
	require.NoError(t, err)
	both := AggregateOf(t, UserFolder(t, "first"), UserFolder(t, "second"))
	require.NoError(t, f.Project(t, first, both, 2))

	again, err := f.Store.Get(ctx, TestSpace)
	fresh, freshErr := f.Store.Get(context.Background(), TestSpace)

	require.NoError(t, err)
	require.NoError(t, freshErr)
	assert.Equal(t, seen, again)
	assert.Len(t, fresh.Tree.Folders(), 2)
}

func TestGet_ReadsWhileAWriterHoldsTheDatabase(t *testing.T) {
	f := Open(t)
	ctx, cancel := context.WithTimeout(context.Background(), readWindow)
	defer cancel()
	var snapshot store.Snapshot
	var readErr error

	writeErr := f.Events.Atomically(context.Background(), func(models.Tx) error {
		snapshot, readErr = f.Store.Get(ctx, TestSpace)
		return nil
	})

	require.NoError(t, writeErr)
	require.NoError(t, readErr)
	assert.Equal(t, tree.Empty(TestSpace), snapshot.Tree)
}

const readWindow = 2 * time.Second

func TestStore_FolderTreeHoldsTheFoldersWithoutTheThreads(t *testing.T) {
	f := placedFixture(t)

	folders, err := f.Store.FolderTree(context.Background(), TestSpace)

	require.NoError(t, err)
	require.Len(t, folders.Folders(), 1)
	assert.Equal(t, "holder", folders.Folders()[0].ID)
	assert.Empty(t, folders.Placements())
}

func TestStore_OwnedFolderFindsOnlyTheOwnersKey(t *testing.T) {
	f := Open(t)
	owned, err := folder.New("w1", TestSpace, folder.ExtensionOwner("git"), "key-1")
	require.NoError(t, err)
	require.NoError(t, f.Project(t, ledger.NewAggregate(TestSpace), AggregateOf(t, owned, UserFolder(t, "u1")), 1))
	tests := []struct {
		name  string
		owner extension.ID
		key   folder.Key
		found bool
		want  string
	}{
		{name: "its key", owner: "git", key: "key-1", found: true, want: "w1"},
		{name: "another owner", owner: "flow", key: "key-1"},
		{name: "an unknown key", owner: "git", key: "key-2"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, found, err := f.Store.OwnedFolder(context.Background(), TestSpace, folder.ExtensionOwner(tc.owner), tc.key)

			require.NoError(t, err)
			require.Equal(t, tc.found, found)
			assert.Equal(t, tc.want, got.ID)
		})
	}
}

func TestGet_ReadsAPlacementWithoutReflectingOnIt(t *testing.T) {
	const rows = 2000
	const perRow = 13
	f := Open(t)
	require.NoError(t, f.Project(t, ledger.NewAggregate(TestSpace), CrowdedAggregate(t, rows), 1))

	allocations := testing.AllocsPerRun(3, func() {
		snapshot, err := f.Store.Get(context.Background(), TestSpace)
		require.NoError(t, err)
		require.Len(t, snapshot.Tree.Placements(), rows)
	})

	assert.LessOrEqual(t, allocations, float64(perRow*rows))
}
