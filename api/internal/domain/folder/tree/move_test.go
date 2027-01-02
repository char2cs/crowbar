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

func TestMoveFolder_RenumbersBothLevelsDensely(t *testing.T) {
	current := fixture(t)

	got, err := current.MoveFolder("u-deep", noParent, 1, workingSet{})

	require.NoError(t, err)
	assert.Equal(t, []string{"u-ideas", "u-deep", "repo", "repo2", "t-notes"}, ids(got.Children(noParent)))
	assert.Equal(t, []string{"t-ideas"}, ids(got.Children("u-ideas")))
	requireDense(t, got, noParent)
	left, _ := got.Placement("t-ideas")
	assert.Equal(t, 1, left.Order, "the level a row leaves keeps its numbers")
}

func TestMoveFolder_WithinOneLevelReorders(t *testing.T) {
	tests := []struct {
		name  string
		index int
		want  []string
	}{
		{"first", 0, []string{"u-in", "wt-a", "wt-b"}},
		{"middle", 1, []string{"wt-a", "u-in", "wt-b"}},
		{"past the end appends", 99, []string{"wt-a", "wt-b", "u-in"}},
		{"negative goes first", -3, []string{"u-in", "wt-a", "wt-b"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fixture(t).MoveFolder("u-in", "repo", tc.index, workingSet{})

			require.NoError(t, err)
			assert.Equal(t, tc.want, ids(got.Children("repo")))
		})
	}
}

func TestMoveFolder_RaisesTheMovedFoldersRevisionOnce(t *testing.T) {
	current := fixture(t)
	before, _ := current.Folder("u-deep")
	bystander, _ := current.Folder("repo2")

	got, err := current.MoveFolder("u-deep", noParent, 0, workingSet{})

	require.NoError(t, err)
	moved, _ := got.Folder("u-deep")
	same, _ := got.Folder("repo2")
	assert.Equal(t, before.Rev+1, moved.Rev)
	assert.Equal(t, bystander.Rev+1, same.Rev, "a shifted sibling is a write too")
	assert.Empty(t, moved.Parent)
}

func TestMoveFolder_NeverChangesTheReceiver(t *testing.T) {
	current := fixture(t)
	before := current.Folders()

	_, err := current.MoveFolder("u-deep", noParent, 0, workingSet{})

	require.NoError(t, err)
	assert.Equal(t, before, current.Folders())
}

func TestMoveFolder_Refused(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		parent  string
		working workingSet
		wantErr problem.Code
	}{
		{"unknown folder", "nowhere", noParent, workingSet{}, problem.NotFound},
		{"unknown parent", "u-deep", "nowhere", workingSet{}, problem.NotFound},
		{"under itself", "u-ideas", "u-ideas", workingSet{}, problem.TreeCycle},
		{"under its own descendant", "u-ideas", "u-deep", workingSet{}, problem.TreeCycle},
		{"under a thread", "u-deep", "t-notes", workingSet{}, problem.TreeNotAContainer},
		{"a working thread inside", "wt-a", "repo", workingSet{"t-a-sub": true}, problem.TreeSubtreeWorking},
		{"a working thread deeper", "repo", noParent, workingSet{"t-a-sub": true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).MoveFolder(tc.id, tc.parent, 0, tc.working)

			requireCode(t, tc.wantErr, err)
		})
	}
}

func TestMoveFolder_AWorkingThreadElsewhereDoesNotBlock(t *testing.T) {
	_, err := fixture(t).MoveFolder("u-deep", noParent, 0, workingSet{"t-a": true})

	require.NoError(t, err)
}

func TestMoveThread_Moves(t *testing.T) {
	tests := []struct {
		name       string
		id         thread.ID
		to         folder.Placement
		index      int
		wantParent string
		want       []string
	}{
		{"into another folder", "t-a", folder.Placement{Folder: "wt-b"}, 0, "wt-b", []string{"t-a"}},
		{"under another thread", "t-notes", folder.Placement{Folder: "u-ideas", ParentThread: "t-ideas"}, 0, "t-ideas", []string{"t-notes"}},
		{"to space level at an index", "t-ideas", folder.Placement{}, 1, "", []string{"u-ideas", "t-ideas", "repo", "repo2", "t-notes"}},
		{"within its level", "t-ideas", folder.Placement{Folder: "u-ideas"}, 0, "u-ideas", []string{"t-ideas", "u-deep"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fixture(t).MoveThread(tc.id, tc.to, tc.index, workingSet{})

			require.NoError(t, err)
			assert.Equal(t, tc.want, ids(got.Children(tc.wantParent)))
			requireDense(t, got, tc.wantParent)
		})
	}
}

func TestMoveThread_WithNoPositionGoesFirstAndLeavesTheOthersAlone(t *testing.T) {
	current := fixture(t)

	got, err := current.MoveThread("t-ideas", folder.Placement{}, folder.NoPosition, workingSet{})

	require.NoError(t, err)
	assert.Equal(t, []string{"t-ideas", "u-ideas", "repo", "repo2", "t-notes"}, ids(got.Children(noParent)))
	assert.Equal(t, []int{-1, 0, 1, 2, 3}, ordersOf(got.Children(noParent)))
	before, _ := current.Folder("repo")
	after, _ := got.Folder("repo")
	assert.Equal(t, before.Rev, after.Rev)
}

func TestMoveThread_TakesItsSubThreadsAlong(t *testing.T) {
	got, err := fixture(t).MoveThread("t-a", folder.Placement{Folder: "wt-b"}, 0, workingSet{})

	require.NoError(t, err)
	assert.Equal(t, []string{"t-a-sub"}, ids(got.Children("t-a")))
	assert.Empty(t, got.Children("wt-a"))
}

func TestMoveThread_Refused(t *testing.T) {
	tests := []struct {
		name    string
		id      thread.ID
		to      folder.Placement
		working workingSet
		wantErr problem.Code
	}{
		{"unknown thread", "nowhere", folder.Placement{}, workingSet{}, problem.NotFound},
		{"unknown folder", "t-a", folder.Placement{Folder: "nowhere"}, workingSet{}, problem.NotFound},
		{"a thread named as folder", "t-a", folder.Placement{Folder: "t-notes"}, workingSet{}, problem.TreeNotAContainer},
		{"unknown parent thread", "t-a", folder.Placement{ParentThread: "nowhere"}, workingSet{}, problem.NotFound},
		{"under itself", "t-a", folder.Placement{Folder: "wt-a", ParentThread: "t-a"}, workingSet{}, problem.TreeCycle},
		{"under its own sub-thread", "t-a", folder.Placement{Folder: "wt-a", ParentThread: "t-a-sub"}, workingSet{}, problem.TreeCycle},
		{"itself working", "t-a-sub", folder.Placement{}, workingSet{"t-a-sub": true}, problem.TreeSubtreeWorking},
		{"a sub-thread working", "t-a", folder.Placement{}, workingSet{"t-a-sub": true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).MoveThread(tc.id, tc.to, 0, tc.working)

			requireCode(t, tc.wantErr, err)
		})
	}
}

func TestDrag_Allowed(t *testing.T) {
	tests := []struct {
		name   string
		id     string
		parent string
	}{
		{"user folder to space level, nothing owned around it", "u-deep", noParent},
		{"user folder reordered in its own owned folder", "u-in", "repo"},
		{"owned root to space level", "repo", noParent},
		{"owned root into a user folder outside any owned folder", "repo", "u-ideas"},
		{"owned non-root into a sibling of its owner", "wt-a", "wt-b"},
		{"owned non-root into a user folder inside its root", "wt-a", "u-in"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).MoveFolder(tc.id, tc.parent, 0, workingSet{})

			require.NoError(t, err)
		})
	}
}

func TestDrag_Refused(t *testing.T) {
	tests := []struct {
		name   string
		id     string
		parent string
	}{
		{"user folder into an owned folder", "u-ideas", "wt-a"},
		{"user folder out of an owned folder", "u-in", noParent},
		{"user folder from one owned folder to another", "u-in", "wt-a"},
		{"user folder into another owner's folder", "u-in", "repo2"},
		{"owned root into another owner's folder", "repo", "repo2"},
		{"owned root into another owner's child", "repo", "run-1"},
		{"owned root into a user folder inside an owned folder", "repo2", "u-in"},
		{"owned non-root to space level", "wt-a", noParent},
		{"owned non-root into another owner's folder", "wt-a", "repo2"},
		{"owned non-root into a user folder outside its root", "wt-a", "u-ideas"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).MoveFolder(tc.id, tc.parent, 0, workingSet{})

			requireCode(t, problem.TreeCrossContext, err)
		})
	}
}

func TestDrag_AnOwnedFolderMayEnterAnotherRootOfItsOwner(t *testing.T) {
	current := withFolder(t, fixture(t), "repo3", noParent, gitOwner)

	_, err := current.MoveFolder("wt-a", "repo3", 0, workingSet{})

	require.NoError(t, err)
}

func TestDrag_AUserFolderMovesBetweenUserFolders(t *testing.T) {
	current := withFolder(t, fixture(t), "u-top", noParent, userOwner)

	_, err := current.MoveFolder("u-deep", "u-top", 0, workingSet{})

	require.NoError(t, err)
}

type repoMove struct {
	name  string
	holds thread.ID
	id    thread.ID
	to    folder.Placement
}

func (m repoMove) run(
	t *testing.T,
) error {
	t.Helper()
	_, err := withCheckoutFor(t, fixture(t), m.holds).MoveThread(m.id, m.to, 0, workingSet{})
	return err
}

func TestMoveThread_AThreadHoldingNoWorktreeLeavesItsRepo(t *testing.T) {
	tests := []repoMove{
		{"out to space level", "", "t-a", folder.Placement{}},
		{"into another repo", "", "t-a", folder.Placement{Folder: "repo2"}},
		{"from space level in", "", "t-notes", folder.Placement{Folder: "repo"}},
		{"a worktree thread within its repo", "t-a", "t-a", folder.Placement{Folder: "wt-b"}},
		{"beside a worktree thread", "t-a", "t-a-sub", folder.Placement{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, tc.run(t))
		})
	}
}

func TestMoveThread_AThreadHoldingAWorktreeStaysInItsRepo(t *testing.T) {
	tests := []repoMove{
		{"its own worktree", "t-a", "t-a", folder.Placement{}},
		{"a sub-thread's worktree", "t-a-sub", "t-a", folder.Placement{Folder: "repo2"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requireCode(t, problem.TreeCrossContext, tc.run(t))
		})
	}
}

func withCheckoutFor(
	t *testing.T,
	current tree.Tree,
	holder thread.ID,
) tree.Tree {
	t.Helper()
	if holder == "" {
		return current
	}
	stored, found := current.Folder("wt-a")
	require.True(t, found)
	held, err := current.Update("wt-a", tree.Update{
		Rev:       stored.Rev,
		Parent:    stored.Parent,
		Path:      stored.Path,
		Style:     stored.Style,
		State:     stored.State,
		ForThread: holder,
	})
	require.NoError(t, err)
	return held
}

func TestRegression_ARowNeverEntersItsOwnSubtree(t *testing.T) {
	tests := []struct {
		name string
		move func(current tree.Tree) error
	}{
		{"a thread into the worktree under it, by folder", func(current tree.Tree) error {
			_, err := current.MoveThread("talk", folder.Placement{Folder: "wt-git"}, 0, workingSet{})
			return err
		}},
		{"a thread into the worktree under it, by thread", func(current tree.Tree) error {
			_, err := current.MoveThread("talk", folder.Placement{Folder: "wt-git", ParentThread: "git"}, 0, workingSet{})
			return err
		}},
		{"a worktree onto its own thread", func(current tree.Tree) error {
			_, err := current.MoveFolder("wt-git", "git", 0, workingSet{})
			return err
		}},
		{"a worktree onto a thread in it", func(current tree.Tree) error {
			_, err := current.MoveFolder("wt-git", "guest", 0, workingSet{})
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			requireCode(t, problem.TreeCycle, tc.move(branches(t)))
		})
	}
}

func TestRegression_AThreadEntersTheWorktreeThatLeftIt(t *testing.T) {
	dragged, err := branches(t).MoveFolder("wt-git", "dev", 0, workingSet{})
	require.NoError(t, err)

	got, err := dragged.MoveThread("talk", folder.Placement{Folder: "wt-git", ParentThread: "git"}, 0, workingSet{})

	require.NoError(t, err)
	assert.Equal(t, []string{"talk", "guest", "helper"}, ids(got.Children("wt-git")))
}

func TestRegression_AWorktreeMovesUnderAThread(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		parent     string
		wantParent string
		wantAbove  thread.ID
	}{
		{"onto a thread of its branch", "wt-lone", "aside", "dev", "aside"},
		{"onto a thread filed in a user folder", "wt-lone", "drawn", "dev", "drawn"},
		{"onto a thread with its own worktree", "wt-lone", "git", "wt-git", "git"},
		{"onto that worktree's folder", "wt-lone", "wt-git", "wt-git", ""},
		{"onto a thread working in another worktree", "wt-lone", "guest", "dev", "guest"},
		{"out to its branch again", "wt-git", "dev", "dev", ""},
		{"out to a user folder", "wt-git", "drawer", "drawer", ""},
		{"within its level", "wt-git", "talk", "dev", "talk"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := branches(t)
			before, _ := current.Folder(tc.id)

			got, err := current.MoveFolder(tc.id, tc.parent, 0, workingSet{})

			require.NoError(t, err)
			moved, _ := got.Folder(tc.id)
			assert.Equal(t, tc.wantParent, moved.Parent)
			assert.Equal(t, tc.wantAbove, got.ParentThread(tc.id))
			assert.Greater(t, moved.Rev, before.Rev)
			assert.Contains(t, ids(got.Children(tc.parent)), tc.id)
		})
	}
}

func TestRegression_AReorderKeepsTheParentOfTheRow(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		index      int
		wantFolder string
		wantAbove  thread.ID
		wantLevel  []string
	}{
		{"a worktree up below a plain thread", "wt-git", 0, "dev", "talk", []string{"wt-git", "note", "twin"}},
		{"a worktree down below a plain thread", "wt-git", 2, "dev", "talk", []string{"note", "twin", "wt-git"}},
		{"a worktree below a worktree thread", "wt-lone", 0, "wt-git", "git", []string{"wt-lone", "guest", "helper", "pile"}},
		{"a user folder below a worktree thread", "pile", 1, "wt-git", "", []string{"guest", "pile", "helper", "wt-lone"}},
		{"a worktree in its branch", "bare", 0, "dev", "", []string{"bare", "talk", "aside", "drawer"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := besideGit(t)
			level := rowAbove(tc.wantFolder, tc.wantAbove)

			got, err := current.ReorderFolder(tc.id, tc.index, workingSet{})

			require.NoError(t, err)
			moved, _ := got.Folder(tc.id)
			assert.Equal(t, tc.wantFolder, moved.Parent)
			assert.Equal(t, tc.wantAbove, got.ParentThread(tc.id))
			assert.Equal(t, tc.wantLevel, ids(got.Children(level)))
		})
	}
}

func TestReorderFolder_RefusesAnUnknownRow(t *testing.T) {
	_, err := branches(t).ReorderFolder("nowhere", 0, workingSet{})

	requireCode(t, problem.NotFound, err)
}

func rowAbove(
	folderID string,
	above thread.ID,
) string {
	if above != "" {
		return above.String()
	}
	return folderID
}

func besideGit(
	t *testing.T,
) tree.Tree {
	t.Helper()
	current := withFolder(t, branches(t), "pile", "wt-git", userOwner)
	for _, id := range []thread.ID{"note", "twin"} {
		grown, err := current.InsertThread(id, folder.Placement{Folder: "dev", ParentThread: "talk"}, endOfLevel)
		require.NoError(t, err)
		current = grown
	}
	current, err := current.MoveFolder("wt-lone", "git", endOfLevel, workingSet{})
	require.NoError(t, err)
	return current
}

func TestRegression_ANewParentThreadAloneRaisesTheRevision(t *testing.T) {
	current, err := branches(t).MoveFolder("wt-git", "aside", 0, workingSet{})
	require.NoError(t, err)
	before, _ := current.Folder("wt-git")

	got, err := current.MoveFolder("wt-git", "drawn", 0, workingSet{})

	require.NoError(t, err)
	moved, _ := got.Folder("wt-git")
	assert.Equal(t, before.Order, moved.Order)
	assert.Equal(t, before.Parent, moved.Parent)
	assert.Equal(t, before.Rev+1, moved.Rev)
}

func TestRegression_AWorktreeUnderAThreadRefused(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		parent  string
		working workingSet
		wantErr problem.Code
	}{
		{"a folder without a thread of its own", "bare", "aside", workingSet{}, problem.TreeNotAContainer},
		{"a user folder", "drawer", "aside", workingSet{}, problem.TreeNotAContainer},
		{"a thread of another repository", "wt-lone", "far", workingSet{}, problem.TreeCrossContext},
		{"its own thread working", "wt-lone", "aside", workingSet{"lone": true}, problem.TreeSubtreeWorking},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := branches(t).MoveFolder(tc.id, tc.parent, 0, tc.working)

			requireCode(t, tc.wantErr, err)
		})
	}
}

func TestRegression_AThreadEntersTheWorktreeMadeForItFromOutside(t *testing.T) {
	current := branches(t)
	outside, err := current.MoveThread("aside", folder.Placement{Folder: "away"}, 0, workingSet{})
	require.NoError(t, err)
	made, err := outside.InsertFolder(forThread(t, "wt-aside", "dev", "aside"), endOfLevel)
	require.NoError(t, err)

	got, err := made.MoveThread("aside", folder.Placement{Folder: "wt-aside"}, 0, workingSet{})

	require.NoError(t, err)
	placed, _ := got.Placement("aside")
	assert.Equal(t, "wt-aside", placed.Folder)
}

func TestRegression_RowsInAWorktreeAreNumberedWithTheThreadsUnderIt(t *testing.T) {
	got, err := branches(t).MoveThread("aside", folder.Placement{Folder: "wt-git"}, 1, workingSet{})

	require.NoError(t, err)
	assert.Equal(t, []string{"guest", "aside", "helper"}, ids(got.Children("git")))
	requireDense(t, got, "wt-git")
}

func TestTree_CompanionsLeaveOutWorktrees(t *testing.T) {
	current := withThread(t, branches(t), "beside", folder.Placement{Folder: "dev", ParentThread: "talk"})

	assert.Equal(t, []thread.ID{"beside"}, current.Companions("talk"))
}

func TestRegression_MoveThread_IntoItsOwnGitThreadIsACircleByEitherID(t *testing.T) {
	tests := []struct {
		name string
		id   thread.ID
		to   folder.Placement
	}{
		{"the folder's id", "talk", folder.Placement{Folder: "wt-git"}},
		{"the thread's id", "talk", folder.Placement{Folder: "wt-git", ParentThread: "git"}},
		{"a row inside", "talk", folder.Placement{Folder: "wt-git", ParentThread: "helper"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := branches(t).MoveThread(tc.id, tc.to, 0, workingSet{})

			requireCode(t, problem.TreeCycle, err)
		})
	}
}

func TestRegression_MoveThread_AStoredLoopCanBeTakenApart(t *testing.T) {
	loop := storedLoops(t)[0].load()

	_, err := loop.MoveFolder("wt", "talk", 0, workingSet{})
	requireCode(t, problem.TreeCycle, err)
	_, err = loop.MoveThread("git", folder.Placement{Folder: "wt", ParentThread: "talk"}, 0, workingSet{})
	requireCode(t, problem.TreeCycle, err)
	apart, err := loop.MoveThread("talk", folder.Placement{Folder: "repo"}, 0, workingSet{})

	require.NoError(t, err)
	assert.Equal(t, []string{"talk"}, ids(apart.Children("repo")))
	assert.Equal(t, thread.ID("talk"), apart.ParentThread("wt"))
}
