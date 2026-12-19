package store_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type quiet struct{}

func (quiet) IsWorking(
	thread.ID,
) bool {
	return false
}

func TestProject_MirrorsThreadPlacements(t *testing.T) {
	f := open(t)
	ctx := context.Background()
	tree, err := tree.Empty(testSpace).InsertFolder(userFolder(t, "holder"), 0)
	require.NoError(t, err)
	tree, err = tree.InsertThread(thread.ID("t1"), folder.Placement{Folder: "holder"}, 0)
	require.NoError(t, err)
	placed := store.NewAggregate(testSpace).WithTree(tree)
	require.NoError(t, f.project(t, store.NewAggregate(testSpace), placed, 1))

	snapshot, err := f.store.Get(ctx, testSpace)

	require.NoError(t, err)
	got, found := snapshot.Tree.Placement("t1")
	require.True(t, found)
	assert.Equal(t, folder.Placement{Folder: "holder"}, got)

	removed, _, err := tree.RemoveThread(thread.ID("t1"), quiet{})
	require.NoError(t, err)
	require.NoError(t, f.project(t, placed, placed.WithTree(removed), 2))
	after, err := f.store.Get(ctx, testSpace)
	require.NoError(t, err)
	assert.Empty(t, after.Tree.Placements())
}
