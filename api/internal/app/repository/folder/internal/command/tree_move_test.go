package command_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestMoveFolder_ReparentsAndRenumbersBothLevels(t *testing.T) {
	cases := []struct {
		name   string
		id     string
		parent string
		index  int
		level  string
		want   []string
		source string
		left   []string
	}{
		{"to the top", "u-deep", "", 1, noParent, []string{"u-a", "u-deep", "u-b", "repo"}, "u-a", []string{"u-deep2", "t-a"}},
		{"into a sibling", "u-b", "u-a", 0, "u-a", []string{"u-b", "u-deep", "u-deep2", "t-a"}, noParent, []string{"u-a", "repo"}},
		{"owned root into a user folder", "repo", "u-b", 0, "u-b", []string{"repo"}, noParent, []string{"u-a", "u-b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := seededTree(t)

			tree, err := send(t, ax, command.MoveFolder(testSpace, tc.id, tc.parent, tc.index, workingSet{}))

			require.NoError(t, err)
			assert.Equal(t, tc.want, orders(tree, tc.level))
			assert.Equal(t, tc.left, orders(tree, tc.source))
			gapFree(t, tree)
		})
	}
}

func TestMoveFolder_Refusals(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		parent  string
		working workingSet
		code    problem.Code
	}{
		{"unknown folder", "nowhere", "", workingSet{}, problem.NotFound},
		{"unknown parent", "u-b", "nowhere", workingSet{}, problem.NotFound},
		{"inside itself", "u-a", "u-a", workingSet{}, problem.TreeCycle},
		{"inside a descendant", "u-a", "u-deep", workingSet{}, problem.TreeCycle},
		{"under a thread", "u-b", "t-a", workingSet{}, problem.TreeNotAContainer},
		{"working subtree", "u-a", "u-b", workingSet{thread.ID("t-a"): true}, problem.TreeSubtreeWorking},
		{"user folder into an owned folder", "u-b", "repo", workingSet{}, problem.TreeCrossContext},
		{"user folder out of an owned folder", "u-in", "", workingSet{}, problem.TreeCrossContext},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := seededTree(t)

			_, err := send(t, ax, command.MoveFolder(testSpace, tc.id, tc.parent, 0, tc.working))

			assert.Equal(t, tc.code, problem.CodeOf(err))
		})
	}
}

func TestMoveFolder_RefusalLeavesTheTreeUnchanged(t *testing.T) {
	ax := seededTree(t)

	_, err := send(t, ax, command.MoveFolder(testSpace, "u-a", "u-deep", 0, workingSet{}))
	require.Error(t, err)

	tree, err := send(t, ax, command.RenameFolder(testSpace, "u-b", "Same"))
	require.NoError(t, err)
	assert.Equal(t, []string{"u-a", "u-b", "repo"}, orders(tree, noParent))
}
