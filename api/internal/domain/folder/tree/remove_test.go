package tree_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestRemoveFolder_PromotesChildrenIntoItsSlot(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		wantParent string
		want       []string
	}{
		{"a user folder in an owned folder", "u-in", "repo", []string{"wt-a", "wt-b", "t-in"}},
		{"a user folder at space level", "u-ideas", noParent, []string{"u-deep", "t-ideas", "repo", "repo2", "t-notes"}},
		{"an owned folder's threads", "wt-a", "repo", []string{"t-a", "wt-b", "u-in"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fixture(t).RemoveFolder(tc.id, workingSet{})

			require.NoError(t, err)
			_, stillThere := got.Folder(tc.id)
			assert.False(t, stillThere)
			assert.Equal(t, tc.want, ids(got.Children(tc.wantParent)))
			requireDense(t, got, tc.wantParent)
		})
	}
}

func TestRemoveFolder_ChildrenFollowTheirNewParent(t *testing.T) {
	got, err := fixture(t).RemoveFolder("wt-a", workingSet{})

	require.NoError(t, err)
	promoted, _ := got.Placement("t-a")
	nested, _ := got.Placement("t-a-sub")
	assert.Equal(t, "repo", promoted.Folder)
	assert.Equal(t, "repo", nested.Folder)
	assert.Equal(t, []string{"t-a-sub"}, ids(got.Children("t-a")))
}

func TestRemoveFolder_ReparentsChildFolders(t *testing.T) {
	got, err := fixture(t).RemoveFolder("u-ideas", workingSet{})

	require.NoError(t, err)
	child, _ := got.Folder("u-deep")
	assert.Empty(t, child.Parent)
}

func TestRemoveFolder_Refused(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		working workingSet
		wantErr problem.Code
	}{
		{"unknown folder", "nowhere", workingSet{}, problem.NotFound},
		{"a working thread inside", "wt-a", workingSet{"t-a-sub": true}, problem.TreeSubtreeWorking},
		{"a working thread deeper", "repo", workingSet{"t-a": true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).RemoveFolder(tc.id, tc.working)

			requireCode(t, tc.wantErr, err)
		})
	}
}

func TestRemoveThread_LiftsItsSubThreads(t *testing.T) {
	got, err := fixture(t).RemoveThread("t-a", workingSet{})

	require.NoError(t, err)
	assert.Equal(t, []string{"t-a-sub"}, ids(got.Children("wt-a")))
	lifted, _ := got.Placement("t-a-sub")
	assert.Equal(t, folder.Placement{Folder: "wt-a"}, lifted)
}

func TestRemoveThread_RenumbersItsLevel(t *testing.T) {
	got, err := fixture(t).RemoveThread("t-ideas", workingSet{})

	require.NoError(t, err)
	assert.Equal(t, []string{"u-deep"}, ids(got.Children("u-ideas")))
	assert.Equal(t, []int{0}, ordersOf(got.Children("u-ideas")))
}

func TestRemoveThread_Refused(t *testing.T) {
	tests := []struct {
		name    string
		id      thread.ID
		working workingSet
		wantErr problem.Code
	}{
		{"unknown thread", "nowhere", workingSet{}, problem.NotFound},
		{"itself working", "t-a", workingSet{"t-a": true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).RemoveThread(tc.id, tc.working)

			requireCode(t, tc.wantErr, err)
		})
	}
}

func TestDetach(t *testing.T) {
	current := fixture(t)
	before, _ := current.Folder("wt-a")

	got, err := current.Detach("wt-a")

	require.NoError(t, err)
	stored, _ := got.Folder("wt-a")
	assert.True(t, stored.Detached)
	assert.Equal(t, before.Rev+1, stored.Rev)
	assert.Equal(t, before.Parent, stored.Parent, "parent ids stay")
	placed, _ := got.Placement("t-a")
	assert.Equal(t, "wt-a", placed.Folder, "children stay where they are")
	assert.False(t, before.Detached, "the receiver is not changed")
}

func TestDetach_TwiceChangesNothingMore(t *testing.T) {
	once, err := fixture(t).Detach("wt-a")
	require.NoError(t, err)

	twice, err := once.Detach("wt-a")

	require.NoError(t, err)
	first, _ := once.Folder("wt-a")
	second, _ := twice.Folder("wt-a")
	assert.Equal(t, first.Rev, second.Rev)
}

func TestDetach_Refused(t *testing.T) {
	busy := applied(t, fixture(t), "wt-a", func(u *tree.Update) { u.State = folder.Busy("op-1") })
	failed := applied(t, fixture(t), "wt-a", func(u *tree.Update) { u.State = folder.Failed("no git") })
	tests := []struct {
		name    string
		current tree.Tree
		id      string
		wantErr problem.Code
	}{
		{"a busy folder", busy, "wt-a", problem.Conflict},
		{"a failed folder", failed, "wt-a", problem.Conflict},
		{"an unknown folder", fixture(t), "nowhere", problem.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.current.Detach(tc.id)

			requireCode(t, tc.wantErr, err)
		})
	}
}

func TestDetachOwnedBy_DetachesEveryStateOfOneOwner(t *testing.T) {
	current := applied(t, fixture(t), "wt-a", func(u *tree.Update) { u.State = folder.Failed("no git") })

	got, err := current.DetachOwnedBy(owner(t, gitOwner))

	require.NoError(t, err)
	for id, want := range map[string]bool{"repo": true, "wt-a": true, "wt-b": true, "repo2": false, "run-1": false, "u-in": false} {
		stored, _ := got.Folder(id)
		assert.Equal(t, want, stored.Detached, id)
	}
}

func TestDetachOwnedBy_RefusesTheUser(t *testing.T) {
	_, err := fixture(t).DetachOwnedBy(folder.UserOwner())

	requireCode(t, problem.Forbidden, err)
}

func TestRegression_RemovingAWorktreeLiftsWhatWasUnderItsRow(t *testing.T) {
	got, err := branches(t).RemoveFolder("wt-git", workingSet{})

	require.NoError(t, err)
	assert.Equal(t, []string{"git", "guest"}, ids(got.Children("talk")))
	assert.Equal(t, []string{"helper"}, ids(got.Children("git")))
	own, _ := got.Placement("git")
	assert.Equal(t, "dev", own.Folder)
}

func TestRegression_RemovingAThreadLiftsTheWorktreesUnderIt(t *testing.T) {
	tests := []struct {
		name       string
		remove     thread.ID
		level      string
		want       []string
		wantParent string
	}{
		{"into the branch", "talk", "dev", []string{"wt-git", "aside", "drawer", "bare", "wt-lone"}, "dev"},
		{"into the user folder it was filed in", "drawn", "drawer", []string{"wt-git"}, "drawer"},
		{"out of the worktree that stays", "lone", "wt-lone", []string{"wt-git"}, "wt-lone"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current, err := branches(t).MoveFolder("wt-git", tc.remove.String(), 0, workingSet{})
			require.NoError(t, err)

			got, err := current.RemoveThread(tc.remove, workingSet{"helper": true})

			require.NoError(t, err)
			assert.Equal(t, tc.want, ids(got.Children(tc.level)))
			stored, _ := got.Folder("wt-git")
			assert.Equal(t, tc.wantParent, stored.Parent)
			assert.Equal(t, []string{"guest", "helper"}, ids(got.Children("git")))
		})
	}
}
