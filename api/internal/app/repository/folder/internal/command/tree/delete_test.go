package tree_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	commandtree "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestDeleteFolder_PromotesChildrenInPlaceOfTheFolder(t *testing.T) {
	ax := spy.SeededTree(t)

	tree, err := spy.Send(t, ax, commandtree.DeleteFolder(spy.TestSpace, "u-a", spy.WorkingSet{}))

	require.NoError(t, err)
	assert.Equal(t, []string{"u-deep", "u-deep2", "t-a", "u-b", "repo"}, spy.Orders(tree, spy.NoParent))
	_, found := tree.Folder("u-a")
	assert.False(t, found)
	spy.GapFree(t, tree)
}

func TestDeleteFolder_InsideAnOwnedFolderPromotesToItsParent(t *testing.T) {
	ax := spy.SeededTree(t)
	_, err := spy.Send(t, ax, commandtree.CreateFolder(spy.TestSpace, "u-sub", "u-in", "Sub", 0))
	require.NoError(t, err)

	tree, err := spy.Send(t, ax, commandtree.DeleteFolder(spy.TestSpace, "u-in", spy.WorkingSet{}))

	require.NoError(t, err)
	assert.Equal(t, []string{"u-sub"}, spy.Orders(tree, "repo"))
}

func TestDeleteFolder_RefusesAnOwnedFolderWithItsSentinel(t *testing.T) {
	ax := spy.SeededTree(t)

	_, err := spy.Send(t, ax, commandtree.DeleteFolder(spy.TestSpace, "repo", spy.WorkingSet{}))

	assert.ErrorIs(t, err, commandtree.ErrOwnedFolder)
}

func TestDeleteFolder_Refusals(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		working spy.WorkingSet
		code    problem.Code
	}{
		{"unknown folder", "nowhere", spy.WorkingSet{}, problem.NotFound},
		{"owned folder", "repo", spy.WorkingSet{}, problem.Forbidden},
		{"working subtree", "u-a", spy.WorkingSet{thread.ID("t-a"): true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := spy.SeededTree(t)

			_, err := spy.Send(t, ax, commandtree.DeleteFolder(spy.TestSpace, tc.id, tc.working))

			assert.Equal(t, tc.code, problem.CodeOf(err))
		})
	}
}
