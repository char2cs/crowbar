package command_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestReorderFolder_MovesWithinItsParent(t *testing.T) {
	cases := []struct {
		name   string
		id     string
		index  int
		parent string
		want   []string
	}{
		{"to the front", "repo", 0, noParent, []string{"repo", "u-a", "u-b"}},
		{"to the middle", "u-a", 1, noParent, []string{"u-b", "u-a", "repo"}},
		{"past the end clamps", "u-a", 99, noParent, []string{"u-b", "repo", "u-a"}},
		{"negative clamps", "u-b", -4, noParent, []string{"u-b", "u-a", "repo"}},
		{"inside a user folder", "u-deep2", 0, "u-a", []string{"u-deep2", "u-deep", "t-a"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := seededTree(t)

			tree, err := send(t, ax, command.ReorderFolder(testSpace, tc.id, tc.index, workingSet{}))

			require.NoError(t, err)
			assert.Equal(t, tc.want, orders(tree, tc.parent))
			gapFree(t, tree)
		})
	}
}

func TestReorderFolder_Refusals(t *testing.T) {
	cases := []struct {
		name    string
		id      string
		working workingSet
		code    problem.Code
	}{
		{"unknown folder", "nowhere", workingSet{}, problem.NotFound},
		{"working subtree", "u-a", workingSet{thread.ID("t-a"): true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := seededTree(t)

			_, err := send(t, ax, command.ReorderFolder(testSpace, tc.id, 0, tc.working))

			assert.Equal(t, tc.code, problem.CodeOf(err))
		})
	}
}
