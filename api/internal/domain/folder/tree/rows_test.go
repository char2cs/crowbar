package tree_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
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
	current := fixture(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ids(current.Children(tc.parent)))
		})
	}
}

func TestTree_ChildrenAreDensePerLevel(t *testing.T) {
	current := fixture(t)

	for _, parent := range []string{noParent, "u-ideas", "repo", "wt-a", "repo2"} {
		requireDense(t, current, parent)
	}
}

func TestTree_ChildrenBreakOrderTiesByID(t *testing.T) {
	current := tree.Load(
		testSpace,
		[]folder.Folder{{ID: "b", Space: testSpace}, {ID: "a", Space: testSpace}},
		map[thread.ID]folder.Placement{"c": {}},
	)

	assert.Equal(t, []string{"a", "b", "c"}, ids(current.Children(noParent)))
	assert.Equal(t, row.Folder, current.Children(noParent)[0].Kind)
	assert.Equal(t, row.Thread, current.Children(noParent)[2].Kind)
}

func TestTree_OwnedBy(t *testing.T) {
	tests := []struct {
		name  string
		owner string
		want  []string
	}{
		{"an extension's folders", gitOwner, []string{"repo", "wt-a", "wt-b"}},
		{"another extension's folders", flowOwner, []string{"repo2", "run-1"}},
		{"the user's folders", userOwner, []string{"u-deep", "u-ideas", "u-in"}},
		{"an extension with none", "ghost", nil},
	}
	current := fixture(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, folderIDs(current.OwnedBy(owner(t, tc.owner))))
		})
	}
}

func folderIDs(
	folders []folder.Folder,
) (
	got []string,
) {
	for _, stored := range folders {
		got = append(got, stored.ID)
	}
	return got
}

func TestTree_Owned(t *testing.T) {
	tests := []struct {
		name  string
		owner string
		key   folder.Key
		want  string
	}{
		{"a key of the owner", gitOwner, "key:wt-a", "wt-a"},
		{"a key of another owner", flowOwner, "key:wt-a", ""},
		{"an unknown key", gitOwner, "key:none", ""},
	}
	current := fixture(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, found := current.Owned(owner(t, tc.owner), tc.key)

			assert.Equal(t, tc.want != "", found)
			assert.Equal(t, tc.want, got.ID)
		})
	}
}

func TestTree_ThreadSubtree(t *testing.T) {
	tests := []struct {
		name   string
		thread thread.ID
		want   []thread.ID
	}{
		{"a thread with a sub-thread", "t-a", []thread.ID{"t-a", "t-a-sub"}},
		{"a leaf thread", "t-a-sub", []thread.ID{"t-a-sub"}},
		{"a thread nobody placed", "ghost", []thread.ID{"ghost"}},
	}
	current := fixture(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, current.ThreadSubtree(tc.thread))
		})
	}
}

func TestTree_ThreadAncestors(t *testing.T) {
	current := tree.Load(testSpace, nil, map[thread.ID]folder.Placement{
		"root":   {},
		"child":  {ParentThread: "root"},
		"leaf":   {ParentThread: "child"},
		"orphan": {ParentThread: "gone"},
		"x":      {ParentThread: "y"},
		"y":      {ParentThread: "x"},
	})
	tests := []struct {
		name   string
		thread thread.ID
		want   []thread.ID
	}{
		{"nearest first", "leaf", []thread.ID{"child", "root"}},
		{"one level", "child", []thread.ID{"root"}},
		{"a top-level thread", "root", nil},
		{"a thread nobody placed", "ghost", nil},
		{"a parent that is not placed", "orphan", []thread.ID{"gone"}},
		{"a parent cycle", "x", []thread.ID{"y"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, current.ThreadAncestors(tc.thread))
		})
	}
}

func TestTree_PathOf(t *testing.T) {
	current := tree.Load(testSpace, []folder.Folder{
		{ID: "repo", Space: testSpace, Path: "/src/repo"},
		{ID: "wt", Space: testSpace, Parent: "repo", Path: "/src/wt"},
		{ID: "group", Space: testSpace, Parent: "repo"},
		{ID: "bare", Space: testSpace},
		{ID: "a", Space: testSpace, Parent: "b"},
		{ID: "b", Space: testSpace, Parent: "a"},
	}, nil)
	tests := []struct {
		name string
		id   string
		want string
	}{
		{"its own path", "wt", "/src/wt"},
		{"the nearest ancestor's path", "group", "/src/repo"},
		{"no path anywhere above", "bare", ""},
		{"an unknown folder", "ghost", ""},
		{"a parent cycle", "a", ""},
		{"no folder", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, current.PathOf(tc.id))
		})
	}
}

func TestRegression_AWorktreeAndItsThreadAreOneRow(t *testing.T) {
	tests := []struct {
		name   string
		parent string
		want   []string
	}{
		{"under the thread it hangs from", "talk", []string{"wt-git"}},
		{"not beside the threads of its branch", "dev", []string{"talk", "aside", "drawer", "bare", "wt-lone"}},
		{"its level asked for by folder", "wt-git", []string{"guest", "helper"}},
		{"its level asked for by thread", "git", []string{"guest", "helper"}},
		{"a worktree with only its own thread", "wt-lone", []string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, ids(branches(t).Children(tc.parent)))
		})
	}
}

func TestRegression_ADetachedWorktreeLeavesItsThreadARowOfItsOwn(t *testing.T) {
	detached, err := branches(t).Detach("wt-lone")

	require.NoError(t, err)
	assert.Equal(t, []string{"lone"}, ids(detached.Children("wt-lone")))
}

func TestTree_ThreadsIn(t *testing.T) {
	tests := []struct {
		name string
		root string
		want []thread.ID
	}{
		{"a worktree with its own thread", "wt-git", []thread.ID{"git", "guest", "helper"}},
		{"the same asked for by thread", "git", []thread.ID{"git", "guest", "helper"}},
		{"a thread with a worktree under it", "talk", []thread.ID{"talk", "git", "guest", "helper"}},
		{"a folder without threads", "bare", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, branches(t).ThreadsIn(tc.root))
		})
	}
}

func TestTree_ThreadsAbove(t *testing.T) {
	tests := []struct {
		name string
		from string
		want []thread.ID
	}{
		{"through the worktree that holds it", "guest", []thread.ID{"git", "talk"}},
		{"from the worktree's own thread", "git", []thread.ID{"talk"}},
		{"from the top", "talk", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, branches(t).ThreadsAbove(tc.from))
		})
	}
}

func TestTree_Covers(t *testing.T) {
	tests := []struct {
		name string
		root string
		want []string
	}{
		{"a worktree and its thread", "wt-lone", []string{"wt-lone", "lone"}},
		{"a thread and everything under its row", "talk", []string{"talk", "wt-git", "git", "guest", "helper"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := branches(t).Covers(tc.root)

			assert.Subset(t, tc.want, got)
			assert.Subset(t, got, tc.want)
		})
	}
}

func TestTree_IsVacant(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{"nothing in it", "bare", true},
		{"only its own thread", "wt-lone", false},
		{"rows in it", "dev", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, branches(t).IsVacant(tc.id))
		})
	}
}

func TestTree_ParentThreads(t *testing.T) {
	got := branches(t).ParentThreads()

	assert.Equal(t, thread.ID("talk"), got["wt-git"])
	assert.Empty(t, got["wt-lone"])
}

func TestRegression_ThreadSubtreeStopsAtAWorktree(t *testing.T) {
	assert.Equal(t, []thread.ID{"talk"}, branches(t).ThreadSubtree("talk"))
	assert.Equal(t, []thread.ID{"git", "helper"}, branches(t).ThreadSubtree("git"))
}
