package tree_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/internal/spy"
	commandtree "github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/command/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestCreateFolder_PlacesAUserFolderAtTheDropIndex(t *testing.T) {
	cases := []struct {
		name   string
		parent string
		index  int
		want   []string
	}{
		{"first at the top", spy.NoParent, 0, []string{"new", "u-a", "u-b", "repo"}},
		{"middle at the top", spy.NoParent, 2, []string{"u-a", "u-b", "new", "repo"}},
		{"past the end clamps", spy.NoParent, 99, []string{"u-a", "u-b", "repo", "new"}},
		{"inside a user folder", "u-a", 1, []string{"u-deep", "new", "u-deep2", "t-a"}},
		{"inside an owned folder", "repo", 0, []string{"new", "u-in"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := spy.SeededTree(t)

			tree, err := spy.Send(t, ax, commandtree.CreateFolder(spy.TestSpace, "new", tc.parent, " Fresh ", tc.index))

			require.NoError(t, err)
			assert.Equal(t, tc.want, spy.Orders(tree, tc.parent))
			spy.GapFree(t, tree)
			created, _ := tree.Folder("new")
			assert.True(t, created.Owner().IsUser())
			assert.Equal(t, "Fresh", created.Style.Label)
			assert.Empty(t, created.Path)
		})
	}
}

func TestCreateFolder_Refusals(t *testing.T) {
	cases := []struct {
		name   string
		id     string
		parent string
		label  string
		code   problem.Code
	}{
		{"no name", "new", "", "  ", problem.InvalidArgument},
		{"no id", "", "", "x", problem.InvalidArgument},
		{"id taken", "u-a", "", "x", problem.IDConflict},
		{"unknown parent", "new", "nowhere", "x", problem.NotFound},
		{"under a thread", "new", "t-a", "x", problem.TreeNotAContainer},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ax := spy.SeededTree(t)

			_, err := spy.Send(t, ax, commandtree.CreateFolder(spy.TestSpace, tc.id, tc.parent, tc.label, 0))

			assert.Equal(t, tc.code, problem.CodeOf(err))
		})
	}
}
