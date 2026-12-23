package tree_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	commandtree "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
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
		{"to the top", "u-deep", "", 1, NoParent, []string{"u-a", "u-deep", "u-b", "repo"}, "u-a", []string{"u-deep2", "t-a"}},
		{"into a sibling", "u-b", "u-a", 0, "u-a", []string{"u-b", "u-deep", "u-deep2", "t-a"}, NoParent, []string{"u-a", "repo"}},
		{"owned root into a user folder", "repo", "u-b", 0, "u-b", []string{"repo"}, NoParent, []string{"u-a", "u-b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := SeededTree(t)

			tree, err := Send(t, ax, commandtree.MoveFolder(TestSpace, tc.id, tc.parent, tc.index, WorkingSet{}))

			require.NoError(t, err)
			assert.Equal(t, tc.want, Orders(tree, tc.level))
			assert.Equal(t, tc.left, Orders(tree, tc.source))
			Numbered(t, tree, tc.level)
			Ordered(t, tree)
		})
	}
}

func TestMoveFolder_Refusals(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		parent  string
		working WorkingSet
		code    problem.Code
	}{
		{"unknown folder", "nowhere", "", WorkingSet{}, problem.NotFound},
		{"unknown parent", "u-b", "nowhere", WorkingSet{}, problem.NotFound},
		{"inside itself", "u-a", "u-a", WorkingSet{}, problem.TreeCycle},
		{"inside a descendant", "u-a", "u-deep", WorkingSet{}, problem.TreeCycle},
		{"under a thread", "u-b", "t-a", WorkingSet{}, problem.TreeNotAContainer},
		{"working subtree", "u-a", "u-b", WorkingSet{domainthread.ID("t-a"): true}, problem.TreeSubtreeWorking},
		{"user folder into an owned folder", "u-b", "repo", WorkingSet{}, problem.TreeCrossContext},
		{"user folder out of an owned folder", "u-in", "", WorkingSet{}, problem.TreeCrossContext},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := SeededTree(t)

			_, err := Send(t, ax, commandtree.MoveFolder(TestSpace, tc.id, tc.parent, 0, tc.working))

			assert.Equal(t, tc.code, problem.CodeOf(err))
		})
	}
}

func TestMoveFolder_RefusalLeavesTheTreeUnchanged(t *testing.T) {
	ax := SeededTree(t)

	_, err := Send(t, ax, commandtree.MoveFolder(TestSpace, "u-a", "u-deep", 0, WorkingSet{}))
	require.Error(t, err)

	tree, err := Send(t, ax, commandtree.RenameFolder(TestSpace, "u-b", "Same"))
	require.NoError(t, err)
	assert.Equal(t, []string{"u-a", "u-b", "repo"}, Orders(tree, NoParent))
}
