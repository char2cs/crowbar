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

func TestReorderFolder_MovesWithinItsParent(t *testing.T) {
	cases := []struct {
		name   string
		id     string
		index  int
		parent string
		want   []string
	}{
		{"to the front", "repo", 0, spy.NoParent, []string{"repo", "u-a", "u-b"}},
		{"to the middle", "u-a", 1, spy.NoParent, []string{"u-b", "u-a", "repo"}},
		{"past the end clamps", "u-a", 99, spy.NoParent, []string{"u-b", "repo", "u-a"}},
		{"negative clamps", "u-b", -4, spy.NoParent, []string{"u-b", "u-a", "repo"}},
		{"inside a user folder", "u-deep2", 0, "u-a", []string{"u-deep2", "u-deep", "t-a"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := spy.SeededTree(t)

			tree, err := spy.Send(t, ax, commandtree.ReorderFolder(spy.TestSpace, tc.id, tc.index, spy.WorkingSet{}))

			require.NoError(t, err)
			assert.Equal(t, tc.want, spy.Orders(tree, tc.parent))
			spy.GapFree(t, tree)
		})
	}
}

func TestReorderFolder_Refusals(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		working spy.WorkingSet
		code    problem.Code
	}{
		{"unknown folder", "nowhere", spy.WorkingSet{}, problem.NotFound},
		{"working subtree", "u-a", spy.WorkingSet{thread.ID("t-a"): true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := spy.SeededTree(t)

			_, err := spy.Send(t, ax, commandtree.ReorderFolder(spy.TestSpace, tc.id, 0, tc.working))

			assert.Equal(t, tc.code, problem.CodeOf(err))
		})
	}
}
