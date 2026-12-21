package tree_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	commandtree "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestDeleteFolder_PromotesChildrenInPlaceOfTheFolder(t *testing.T) {
	ax := SeededTree(t)

	tree, err := Send(t, ax, commandtree.DeleteFolder(TestSpace, "u-a", WorkingSet{}))

	require.NoError(t, err)
	assert.Equal(t, []string{"u-deep", "u-deep2", "t-a", "u-b", "repo"}, Orders(tree, NoParent))
	_, found := tree.Folder("u-a")
	assert.False(t, found)
	GapFree(t, tree)
}

func TestDeleteFolder_InsideAnOwnedFolderPromotesToItsParent(t *testing.T) {
	ax := SeededTree(t)
	_, err := Send(t, ax, commandtree.CreateFolder(TestSpace, "u-sub", "u-in", "Sub", 0))
	require.NoError(t, err)

	tree, err := Send(t, ax, commandtree.DeleteFolder(TestSpace, "u-in", WorkingSet{}))

	require.NoError(t, err)
	assert.Equal(t, []string{"u-sub"}, Orders(tree, "repo"))
}

func TestDeleteFolder_RefusesAnOwnedFolderWithItsSentinel(t *testing.T) {
	ax := SeededTree(t)

	_, err := Send(t, ax, commandtree.DeleteFolder(TestSpace, "repo", WorkingSet{}))

	assert.ErrorIs(t, err, commandtree.ErrOwnedFolder)
}

func TestDeleteFolder_Refusals(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		working WorkingSet
		code    problem.Code
	}{
		{"unknown folder", "nowhere", WorkingSet{}, problem.NotFound},
		{"owned folder", "repo", WorkingSet{}, problem.Forbidden},
		{"working subtree", "u-a", WorkingSet{thread.ID("t-a"): true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := SeededTree(t)

			_, err := Send(t, ax, commandtree.DeleteFolder(TestSpace, tc.id, tc.working))

			assert.Equal(t, tc.code, problem.CodeOf(err))
		})
	}
}
