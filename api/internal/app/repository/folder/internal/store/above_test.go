package store_test

import (
	"context"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/store/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestStore_AboveReadsTheWayUpFromOneRow(t *testing.T) {
	f := climbFixture(t)
	tests := []struct {
		name        string
		id          string
		wantFolders []string
		wantThreads []thread.ID
	}{
		{"from a worktree", "wt", []string{"base", "wt"}, []thread.ID{"own", "talk"}},
		{"from its thread", "own", []string{"base", "wt"}, []thread.ID{"own", "talk"}},
		{"from a thread in it", "leaf", []string{"base", "wt"}, []thread.ID{"leaf", "own", "talk"}},
		{"from a thread outside its worktree", "away", []string{"base", "beside", "left"}, []thread.ID{"away"}},
		{"from the top", "base", []string{"base"}, nil},
		{"from nowhere", "ghost", nil, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := f.Store.Above(context.Background(), TestSpace, tc.id)

			require.NoError(t, err)
			assert.Equal(t, tc.wantThreads, slices.Sorted(maps.Keys(got.Placements())))
			assert.Equal(t, tc.wantFolders, folderIDs(got.Folders()))
		})
	}
}

func TestStore_AboveKnowsTheParentThreadOfTheWholeTree(t *testing.T) {
	climbed, err := climbFixture(t).Store.Above(context.Background(), TestSpace, "wt")

	require.NoError(t, err)
	assert.Equal(t, thread.ID("talk"), climbed.ParentThread("wt"))
}

func climbFixture(
	t *testing.T,
) Fixture {
	t.Helper()
	f := Open(t)
	owned := folder.Restore(UserFolder(t, "wt"), folder.UserOwner(), "own")
	owned.Parent = "base"
	left := folder.Restore(UserFolder(t, "left"), folder.UserOwner(), "away")
	left.Parent = "beside"
	layout := tree.Load(TestSpace, []folder.Folder{UserFolder(t, "base"), UserFolder(t, "beside"), owned, left}, map[thread.ID]folder.Placement{
		"talk":  {Folder: "base"},
		"aside": {Folder: "base"},
		"away":  {Folder: "base"},
		"own":   {Folder: "wt", ParentThread: "talk"},
		"leaf":  {Folder: "wt", ParentThread: "own"},
	})
	empty := ledger.NewAggregate(TestSpace)
	require.NoError(t, f.Project(t, empty, empty.WithTree(layout), 1))
	return f
}

func folderIDs(
	folders []folder.Folder,
) (
	ids []string,
) {
	for _, stored := range folders {
		ids = append(ids, stored.ID)
	}
	return ids
}
