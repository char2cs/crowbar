package write_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/internal/spy"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type quiet struct{}

func (quiet) IsWorking(
	thread.ID,
) bool {
	return false
}

func TestProject_MirrorsThreadPlacements(t *testing.T) {
	f := spy.Open(t)
	ctx := context.Background()
	tree, err := domaintree.Empty(spy.TestSpace).InsertFolder(spy.UserFolder(t, "holder"), 0)
	require.NoError(t, err)
	tree, err = tree.InsertThread(thread.ID("t1"), folder.Placement{Folder: "holder"}, 0)
	require.NoError(t, err)
	placed := ledger.NewAggregate(spy.TestSpace).WithTree(tree)
	require.NoError(t, f.Project(t, ledger.NewAggregate(spy.TestSpace), placed, 1))

	snapshot, err := f.Store.Get(ctx, spy.TestSpace)

	require.NoError(t, err)
	got, found := snapshot.Tree.Placement("t1")
	require.True(t, found)
	assert.Equal(t, folder.Placement{Folder: "holder"}, got)

	removed, _, err := tree.RemoveThread(thread.ID("t1"), quiet{})
	require.NoError(t, err)
	require.NoError(t, f.Project(t, placed, placed.WithTree(removed), 2))
	after, err := f.Store.Get(ctx, spy.TestSpace)
	require.NoError(t, err)
	assert.Empty(t, after.Tree.Placements())
}
