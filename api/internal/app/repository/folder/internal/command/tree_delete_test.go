package command_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestDeleteFolder_PromotesChildrenInPlaceOfTheFolder(t *testing.T) {
	ax := seededTree(t)

	tree, err := send(t, ax, command.DeleteFolder(testSpace, "u-a", workingSet{}))

	require.NoError(t, err)
	assert.Equal(t, []string{"u-deep", "u-deep2", "t-a", "u-b", "repo"}, orders(tree, noParent))
	_, found := tree.Folder("u-a")
	assert.False(t, found)
	gapFree(t, tree)
}

func TestDeleteFolder_InsideAnOwnedFolderPromotesToItsParent(t *testing.T) {
	ax := seededTree(t)
	_, err := send(t, ax, command.CreateFolder(testSpace, "u-sub", "u-in", "Sub", 0))
	require.NoError(t, err)

	tree, err := send(t, ax, command.DeleteFolder(testSpace, "u-in", workingSet{}))

	require.NoError(t, err)
	assert.Equal(t, []string{"u-sub"}, orders(tree, "repo"))
}

func TestDeleteFolder_RefusesAnOwnedFolderWithItsSentinel(t *testing.T) {
	ax := seededTree(t)

	_, err := send(t, ax, command.DeleteFolder(testSpace, "repo", workingSet{}))

	assert.ErrorIs(t, err, command.ErrOwnedFolder)
}

func TestDeleteFolder_Refusals(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		working workingSet
		code    problem.Code
	}{
		{"unknown folder", "nowhere", workingSet{}, problem.NotFound},
		{"owned folder", "repo", workingSet{}, problem.Forbidden},
		{"working subtree", "u-a", workingSet{thread.ID("t-a"): true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := seededTree(t)

			_, err := send(t, ax, command.DeleteFolder(testSpace, tc.id, tc.working))

			assert.Equal(t, tc.code, problem.CodeOf(err))
		})
	}
}
