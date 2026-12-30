package tree_test

import (
	"slices"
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

func TestRemoveThread_TakesItsSubThreads(t *testing.T) {
	got, gone, err := fixture(t).RemoveThread("t-a", workingSet{})

	require.NoError(t, err)
	assert.Equal(t, []thread.ID{"t-a", "t-a-sub"}, gone)
	assert.Empty(t, got.Children("wt-a"))
	_, stillThere := got.Placement("t-a-sub")
	assert.False(t, stillThere)
}

func TestRemoveThread_RenumbersItsLevel(t *testing.T) {
	got, gone, err := fixture(t).RemoveThread("t-ideas", workingSet{})

	require.NoError(t, err)
	assert.Equal(t, []thread.ID{"t-ideas"}, gone)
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
		{"a sub-thread working", "t-a", workingSet{"t-a-sub": true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := fixture(t).RemoveThread(tc.id, tc.working)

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

func TestMarkRemoving_MarksTheRowAndEveryRowBelow(t *testing.T) {
	got, err := fixture(t).MarkRemoving("u-ideas")

	require.NoError(t, err)
	for id, want := range map[string]bool{"u-ideas": true, "u-deep": true, "repo": false} {
		stored, _ := got.Folder(id)
		assert.Equal(t, want, stored.Removing, id)
	}
}

func TestMarkRemoving_AnUnknownRowIsRefused(t *testing.T) {
	_, err := fixture(t).MarkRemoving("nowhere")

	requireCode(t, problem.NotFound, err)
}

func TestRemoveFolder_ARowBeingRemovedIsRefused(t *testing.T) {
	current, err := fixture(t).MarkRemoving("u-ideas")
	require.NoError(t, err)

	_, err = current.RemoveFolder("u-ideas", workingSet{})

	requireCode(t, problem.Conflict, err)
}

func TestThreadsUnder_ListsEveryChatInTheOrderItIsDrawn(t *testing.T) {
	assert.Equal(t, []thread.ID{"one", "sub", "two", "deep"}, subtree(t).ThreadsUnder("top"))
}

func TestLift_MovesTheKeptChatsToTheTopOfTheSpace(t *testing.T) {
	tests := []struct {
		name    string
		keep    []thread.ID
		top     []string
		parents map[thread.ID]string
	}{
		{"in the order they had", []thread.ID{"deep", "one"}, []string{"one", "deep", "outside", "top"}, nil},
		{"a kept sub-thread stays under its kept chat", []thread.ID{"one", "sub"}, []string{"one", "outside", "top"}, map[thread.ID]string{"sub": "one"}},
		{"a kept sub-thread of a chat that goes rises to the top", []thread.ID{"sub"}, []string{"sub", "outside", "top"}, nil},
		{"nothing kept", nil, []string{"outside", "top"}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := subtree(t).Lift("top", tc.keep, subtree(t))

			require.NoError(t, err)
			assert.Equal(t, tc.top, ids(got.Children(noParent)))
			assertPlacedUnder(t, got, tc.keep, tc.parents)
			assert.ElementsMatch(t, without(subtree(t).ThreadsUnder("top"), tc.keep), got.ThreadsUnder("top"))
		})
	}
}

func TestLift_CrossesAnOwnedRowWithACheckout(t *testing.T) {
	current := fixture(t)

	got, err := current.Lift("repo", []thread.ID{"t-a"}, current)

	require.NoError(t, err)
	placed, _ := got.Placement("t-a")
	assert.Equal(t, noParent, placed.Parent())
}

func TestLift_AnUnknownRowIsRefused(t *testing.T) {
	_, err := subtree(t).Lift("nowhere", nil, subtree(t))

	requireCode(t, problem.NotFound, err)
}

func TestRemoveSubtree_TakesTheRowsAndTheirChats(t *testing.T) {
	got, err := subtree(t).RemoveSubtree("top", []thread.ID{"one", "sub", "two", "deep", "long gone"})

	require.NoError(t, err)
	assert.Equal(t, []string{"outside"}, ids(got.Children(noParent)))
	assert.Empty(t, got.Folders())
	assert.Len(t, got.Placements(), 1)
}

func TestRemoveSubtree_Refused(t *testing.T) {
	tests := []struct {
		name   string
		id     string
		doomed []thread.ID
		want   problem.Code
	}{
		{"an unknown row", "nowhere", nil, problem.NotFound},
		{"a chat nobody said goes", "top", []thread.ID{"one", "sub", "two"}, problem.Conflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := subtree(t).RemoveSubtree(tc.id, tc.doomed)

			requireCode(t, tc.want, err)
		})
	}
}

func assertPlacedUnder(
	t *testing.T,
	current tree.Tree,
	lifted []thread.ID,
	parents map[thread.ID]string,
) {
	t.Helper()
	for _, id := range lifted {
		placed, _ := current.Placement(id)
		assert.Equal(t, parents[id], placed.Parent(), id)
		assert.Empty(t, placed.Folder, id)
	}
}

func without(
	all []thread.ID,
	taken []thread.ID,
) []thread.ID {
	return slices.DeleteFunc(all, func(id thread.ID) bool { return slices.Contains(taken, id) })
}

func subtree(
	t *testing.T,
) tree.Tree {
	t.Helper()
	current := withFolder(t, tree.Empty(testSpace), "top", noParent, flowOwner)
	current = withThread(t, current, "outside", folder.Placement{})
	current, err := current.MoveFolder("top", noParent, 1, workingSet{})
	require.NoError(t, err)
	current = withThread(t, current, "one", folder.Placement{Folder: "top"})
	current = withThread(t, current, "sub", folder.Placement{Folder: "top", ParentThread: "one"})
	current = withThread(t, current, "two", folder.Placement{Folder: "top"})
	current = withFolder(t, current, "below", "top", userOwner)
	return withThread(t, current, "deep", folder.Placement{Folder: "below"})
}

func TestLift_AKeptChatBelowOneThatGoesMovesUnderTheKeptOneAbove(t *testing.T) {
	current := withFolder(t, tree.Empty(testSpace), "top", noParent, flowOwner)
	current = withThread(t, current, "mine", folder.Placement{Folder: "top"})
	current = withThread(t, current, "helper", folder.Placement{Folder: "top", ParentThread: "mine"})
	current = withThread(t, current, "mine-too", folder.Placement{Folder: "top", ParentThread: "helper"})

	got, err := current.Lift("top", []thread.ID{"mine", "mine-too"}, current)

	require.NoError(t, err)
	assertPlacedUnder(t, got, []thread.ID{"mine", "mine-too"}, map[thread.ID]string{"mine-too": "mine"})
	assert.Equal(t, []thread.ID{"helper"}, got.ThreadsUnder("top"))
}

func TestUnmarkRemoving_LeavesTheRowsUsableAgain(t *testing.T) {
	marked, err := fixture(t).MarkRemoving("u-ideas")
	require.NoError(t, err)

	got, err := marked.UnmarkRemoving("u-ideas")

	require.NoError(t, err)
	assert.Equal(t, fixture(t).Folders(), got.Folders())
}

func TestUnmarkRemoving_AnUnknownRowIsRefused(t *testing.T) {
	_, err := fixture(t).UnmarkRemoving("nowhere")

	requireCode(t, problem.NotFound, err)
}

func TestLift_AChatKeptLaterTakesTheSamePlaceAsIfItHadBeenKeptAtOnce(t *testing.T) {
	tests := []struct {
		name  string
		first []thread.ID
		later thread.ID
	}{
		{"between two that already moved", []thread.ID{"one", "deep"}, "two"},
		{"above the ones that already moved", []thread.ID{"two", "deep"}, "one"},
		{"below them", []thread.ID{"one", "two"}, "deep"},
		{"under its kept parent", []thread.ID{"one", "two"}, "sub"},
		{"over its sub-thread that already moved", []thread.ID{"sub", "two"}, "one"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			was := subtree(t)
			all := append(slices.Clone(tc.first), tc.later)
			atOnce, err := was.Lift("top", all, was)
			require.NoError(t, err)
			first, err := was.Lift("top", tc.first, was)
			require.NoError(t, err)

			got, err := first.Lift("top", all, was)

			require.NoError(t, err)
			assert.Equal(t, ids(atOnce.Children(noParent)), ids(got.Children(noParent)))
			assert.Equal(t, ids(atOnce.Children("one")), ids(got.Children("one")))
		})
	}
}
