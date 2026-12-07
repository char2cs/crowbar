package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestTree_Children(t *testing.T) {
	tests := []struct {
		name   string
		parent string
		want   []string
	}{
		{"space level mixes folders and threads", noParent, []string{"u-ideas", "repo", "repo2", "t-notes"}},
		{"a folder holds folders and threads", "u-ideas", []string{"u-deep", "t-ideas"}},
		{"owned root", "repo", []string{"wt-a", "wt-b", "u-in"}},
		{"a thread holds its sub-threads", "t-a", []string{"t-a-sub"}},
		{"a folder's thread, not its sub-thread", "wt-a", []string{"t-a"}},
		{"a leaf", "t-notes", []string{}},
		{"an unknown row", "nowhere", []string{}},
	}
	tree := fixture(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ids(tree.Children(tc.parent)))
		})
	}
}

func TestTree_ChildrenAreDensePerLevel(t *testing.T) {
	tree := fixture(t)

	for _, parent := range []string{noParent, "u-ideas", "repo", "wt-a", "repo2"} {
		requireDense(t, tree, parent)
	}
}

func TestTree_ChildrenBreakOrderTiesByID(t *testing.T) {
	tree := folder.Load(
		testSpace,
		[]folder.Folder{{ID: "b", Space: testSpace}, {ID: "a", Space: testSpace}},
		map[domain.ThreadID]folder.Placement{"c": {}},
	)

	assert.Equal(t, []string{"a", "b", "c"}, ids(tree.Children(noParent)))
	assert.Equal(t, folder.RowFolder, tree.Children(noParent)[0].Kind)
	assert.Equal(t, folder.RowThread, tree.Children(noParent)[2].Kind)
}
