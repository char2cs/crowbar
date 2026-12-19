package tree_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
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
		{"to the top", "u-deep", "", 1, spy.NoParent, []string{"u-a", "u-deep", "u-b", "repo"}, "u-a", []string{"u-deep2", "t-a"}},
		{"into a sibling", "u-b", "u-a", 0, "u-a", []string{"u-b", "u-deep", "u-deep2", "t-a"}, spy.NoParent, []string{"u-a", "repo"}},
		{"owned root into a user folder", "repo", "u-b", 0, "u-b", []string{"repo"}, spy.NoParent, []string{"u-a", "u-b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := spy.SeededTree(t)

			tree, err := spy.Send(t, ax, commandtree.MoveFolder(spy.TestSpace, tc.id, tc.parent, tc.index, spy.WorkingSet{}))

			require.NoError(t, err)
			assert.Equal(t, tc.want, spy.Orders(tree, tc.level))
			assert.Equal(t, tc.left, spy.Orders(tree, tc.source))
			spy.GapFree(t, tree)
		})
	}
}

func TestMoveFolder_Refusals(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		parent  string
		working spy.WorkingSet
		code    problem.Code
	}{
		{"unknown folder", "nowhere", "", spy.WorkingSet{}, problem.NotFound},
		{"unknown parent", "u-b", "nowhere", spy.WorkingSet{}, problem.NotFound},
		{"inside itself", "u-a", "u-a", spy.WorkingSet{}, problem.TreeCycle},
		{"inside a descendant", "u-a", "u-deep", spy.WorkingSet{}, problem.TreeCycle},
		{"under a thread", "u-b", "t-a", spy.WorkingSet{}, problem.TreeNotAContainer},
		{"working subtree", "u-a", "u-b", spy.WorkingSet{domainthread.ID("t-a"): true}, problem.TreeSubtreeWorking},
		{"user folder into an owned folder", "u-b", "repo", spy.WorkingSet{}, problem.TreeCrossContext},
		{"user folder out of an owned folder", "u-in", "", spy.WorkingSet{}, problem.TreeCrossContext},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := spy.SeededTree(t)

			_, err := spy.Send(t, ax, commandtree.MoveFolder(spy.TestSpace, tc.id, tc.parent, 0, tc.working))

			assert.Equal(t, tc.code, problem.CodeOf(err))
		})
	}
}

func TestMoveFolder_RefusalLeavesTheTreeUnchanged(t *testing.T) {
	ax := spy.SeededTree(t)

	_, err := spy.Send(t, ax, commandtree.MoveFolder(spy.TestSpace, "u-a", "u-deep", 0, spy.WorkingSet{}))
	require.Error(t, err)

	tree, err := spy.Send(t, ax, commandtree.RenameFolder(spy.TestSpace, "u-b", "Same"))
	require.NoError(t, err)
	assert.Equal(t, []string{"u-a", "u-b", "repo"}, spy.Orders(tree, spy.NoParent))
}
