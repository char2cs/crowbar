package tree_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	commandtree "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestReorderFolder_StaysInItsLevel(t *testing.T) {
	cases := []struct {
		name  string
		id    string
		index int
		level string
		want  []string
	}{
		{"at the top", "u-b", 0, NoParent, []string{"u-b", "u-a", "repo"}},
		{"in a folder", "u-deep2", 0, "u-a", []string{"u-deep2", "u-deep", "t-a"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := SeededTree(t)

			tree, err := Send(t, ax, commandtree.ReorderFolder(TestSpace, tc.id, tc.index, WorkingSet{}))

			require.NoError(t, err)
			assert.Equal(t, tc.want, Orders(tree, tc.level))
			Numbered(t, tree, tc.level)
		})
	}
}

func TestReorderFolder_RefusesAnUnknownFolder(t *testing.T) {
	_, err := Send(t, SeededTree(t), commandtree.ReorderFolder(TestSpace, "nowhere", 0, WorkingSet{}))

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}
