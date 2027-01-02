package tree_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestInsertFolder_AtAnIndexShiftsLaterSiblings(t *testing.T) {
	tests := []struct {
		name  string
		index int
		want  []string
	}{
		{"first", 0, []string{"new", "wt-a", "wt-b", "u-in"}},
		{"middle", 1, []string{"wt-a", "new", "wt-b", "u-in"}},
		{"past the end appends", 99, []string{"wt-a", "wt-b", "u-in", "new"}},
		{"negative goes first", -3, []string{"new", "wt-a", "wt-b", "u-in"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := fixture(t)

			got, err := current.InsertFolder(newFolder(t, "new", "repo", gitOwner), tc.index)

			require.NoError(t, err)
			assert.Equal(t, tc.want, ids(got.Children("repo")))
		})
	}
}

func TestInsertFolder_StampsRevisions(t *testing.T) {
	current := fixture(t)
	before, _ := current.Folder("wt-b")

	got, err := current.InsertFolder(newFolder(t, "new", "repo", gitOwner), 1)

	require.NoError(t, err)
	created, _ := got.Folder("new")
	shifted, _ := got.Folder("wt-b")
	untouched, _ := got.Folder("repo2")
	original, _ := current.Folder("repo2")
	assert.Equal(t, uint64(1), created.Rev)
	assert.Equal(t, before.Rev+1, shifted.Rev)
	assert.Equal(t, original.Rev, untouched.Rev)
}

func TestInsertFolder_TrimsAUserFoldersLabel(t *testing.T) {
	created := newFolder(t, "spikes", noParent, userOwner)
	created.Style.Label = "  Spikes "

	got, err := fixture(t).InsertFolder(created, 0)

	require.NoError(t, err)
	stored, _ := got.Folder("spikes")
	assert.Equal(t, "Spikes", stored.Style.Label)
}

func TestInsertFolder_NeverChangesTheReceiver(t *testing.T) {
	current := fixture(t)
	before := current.Folders()

	_, err := current.InsertFolder(newFolder(t, "new", "repo", gitOwner), 0)

	require.NoError(t, err)
	assert.Equal(t, before, current.Folders())
}

func TestInsertFolder_SameKeyUnderAnotherOwnerIsAnotherFolder(t *testing.T) {
	other := newFolder(t, "mirror", noParent, flowOwner)
	other.OwnerKey = "key:repo"

	_, err := fixture(t).InsertFolder(other, 0)

	require.NoError(t, err)
}

func TestInsertFolder_Refused(t *testing.T) {
	blank := newFolder(t, "blank", noParent, userOwner)
	blank.Style.Label = "  "
	foreignSpace := newFolder(t, "away", noParent, userOwner)
	foreignSpace.Space = "space-2"
	twin := newFolder(t, "twin", noParent, gitOwner)
	twin.OwnerKey = "key:repo"
	badFont := newFolder(t, "mono", noParent, userOwner)
	badFont.Style.Font = "serif"
	tests := []struct {
		name    string
		folder  folder.Folder
		wantErr problem.Code
	}{
		{"no id", folder.Folder{Space: testSpace}, problem.InvalidArgument},
		{"another space", foreignSpace, problem.InvalidArgument},
		{"existing folder id", newFolder(t, "repo", noParent, gitOwner), problem.IDConflict},
		{"existing thread id", newFolder(t, "t-notes", noParent, userOwner), problem.IDConflict},
		{"same owner and key", twin, problem.IDConflict},
		{"user folder without a name", blank, problem.InvalidArgument},
		{"unknown style font", badFont, problem.InvalidArgument},
		{"unknown parent", newFolder(t, "x", "nowhere", userOwner), problem.NotFound},
		{"under a thread", newFolder(t, "x", "t-notes", userOwner), problem.TreeNotAContainer},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).InsertFolder(tc.folder, 0)

			requireCode(t, tc.wantErr, err)
		})
	}
}

func TestInsertThread_AtAnIndexShiftsLaterSiblings(t *testing.T) {
	tests := []struct {
		name string
		at   folder.Placement
		want []string
	}{
		{"in a folder", folder.Placement{Folder: "u-ideas"}, []string{"u-deep", "new", "t-ideas"}},
		{"under a thread", folder.Placement{Folder: "wt-a", ParentThread: "t-a"}, []string{"t-a-sub", "new"}},
		{"at space level", folder.Placement{}, []string{"u-ideas", "new", "repo", "repo2", "t-notes"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fixture(t).InsertThread("new", tc.at, 1)

			require.NoError(t, err)
			placed, _ := got.Placement("new")
			assert.Equal(t, tc.want, ids(got.Children(tc.at.Parent())))
			assert.Equal(t, tc.at.Folder, placed.Folder)
			requireDense(t, got, tc.at.Parent())
		})
	}
}

func TestInsertThread_Refused(t *testing.T) {
	tests := []struct {
		name    string
		id      thread.ID
		at      folder.Placement
		wantErr problem.Code
	}{
		{"no id", "", folder.Placement{}, problem.InvalidArgument},
		{"existing thread id", "t-a", folder.Placement{}, problem.IDConflict},
		{"existing folder id", "repo", folder.Placement{}, problem.IDConflict},
		{"unknown folder", "x", folder.Placement{Folder: "nowhere"}, problem.NotFound},
		{"a thread named as folder", "x", folder.Placement{Folder: "t-a"}, problem.TreeNotAContainer},
		{"unknown parent thread", "x", folder.Placement{ParentThread: "nowhere"}, problem.NotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := fixture(t).InsertThread(tc.id, tc.at, 0)

			requireCode(t, tc.wantErr, err)
		})
	}
}

func levelOf(
	t *testing.T,
	orders ...int,
) tree.Tree {
	t.Helper()
	placed := map[thread.ID]folder.Placement{}
	for at, order := range orders {
		placed[thread.ID(string(rune('a'+at)))] = folder.Placement{Order: order}
	}
	return tree.Load(testSpace, nil, placed)
}

func orderByID(
	current tree.Tree,
) (
	orders map[string]int,
) {
	orders = map[string]int{}
	for _, listed := range current.Children(noParent) {
		orders[listed.ID] = listed.Order
	}
	return orders
}

func TestInsert_ANewRowRenumbersNoSibling(t *testing.T) {
	tests := []struct {
		name  string
		level []int
		index int
		want  map[string]int
	}{
		{"an empty level", nil, 0, map[string]int{"new": 0}},
		{"at the front", []int{0, 1, 2}, 0, map[string]int{"new": -1, "a": 0, "b": 1, "c": 2}},
		{"at the front again", []int{-4, 1}, 0, map[string]int{"new": -5, "a": -4, "b": 1}},
		{"at the end", []int{0, 1, 2}, 3, map[string]int{"a": 0, "b": 1, "c": 2, "new": 3}},
		{"past the end of a gapped level", []int{-2, 7}, 99, map[string]int{"a": -2, "b": 7, "new": 8}},
		{"into a gap", []int{0, 2, 3}, 1, map[string]int{"a": 0, "new": 1, "b": 2, "c": 3}},
		{"into a wide gap", []int{-3, 5}, 1, map[string]int{"a": -3, "new": -2, "b": 5}},
		{"between neighbours numbers the level", []int{4, 5, 9}, 1, map[string]int{"a": 0, "new": 1, "b": 2, "c": 3}},
		{"between equal orders numbers the level", []int{2, 2}, 1, map[string]int{"a": 0, "new": 1, "b": 2}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			placed, err := levelOf(t, tc.level...).InsertThread("new", folder.Placement{}, tc.index)
			require.NoError(t, err)
			folded, err := levelOf(t, tc.level...).InsertFolder(newFolder(t, "new", noParent, userOwner), tc.index)
			require.NoError(t, err)

			assert.Equal(t, tc.want, orderByID(placed))
			assert.Equal(t, tc.want, orderByID(folded))
		})
	}
}

func TestInsert_AfterARemovalTheGapIsLeft(t *testing.T) {
	tests := []struct {
		name  string
		index int
		want  map[string]int
	}{
		{"in the gap", 1, map[string]int{"a": 0, "new": 1, "c": 2}},
		{"at the front", 0, map[string]int{"new": -1, "a": 0, "c": 2}},
		{"at the end", 2, map[string]int{"a": 0, "c": 2, "new": 3}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			removed, err := levelOf(t, 0, 1, 2).RemoveThread("b", workingSet{})
			require.NoError(t, err)

			got, err := removed.InsertThread("new", folder.Placement{}, tc.index)

			require.NoError(t, err)
			assert.Equal(t, tc.want, orderByID(got))
		})
	}
}

func TestRegression_AWorktreeTakesTheSeatOfItsThread(t *testing.T) {
	current := withThread(t, branches(t), "first", folder.Placement{Folder: "dev", ParentThread: "talk"})
	current = withThread(t, current, "last", folder.Placement{Folder: "dev", ParentThread: "talk"})
	tests := []struct {
		name       string
		owns       thread.ID
		parent     string
		wantParent string
		level      string
		want       []string
	}{
		{"under its parent thread", "first", "dev", "dev", "talk", []string{"wt-git", "new", "last"}},
		{"between the threads of its branch", "aside", "dev", "dev", "dev", []string{"talk", "new", "drawer", "bare", "wt-lone"}},
		{"in the user folder it was filed in", "drawn", "dev", "drawer", "drawer", []string{"new"}},
		{"where the extension said when the branch differs", "drawn", "bare", "bare", "bare", []string{"new"}},
		{"a thread nobody placed", "nobody", "drawer", "drawer", "drawer", []string{"drawn", "new"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := current.InsertFolder(forThread(t, "new", tc.parent, tc.owns), endOfLevel)

			require.NoError(t, err)
			assert.Equal(t, tc.want, ids(got.Children(tc.level)))
			stored, _ := got.Folder("new")
			assert.Equal(t, tc.wantParent, stored.Parent)
		})
	}
}

func TestRegression_AThreadJoinsTheWorktreeThatWaitsForIt(t *testing.T) {
	tests := []struct {
		name  string
		above thread.ID
		level string
		want  []string
	}{
		{"where the worktree stands", "", "dev", []string{"talk", "aside", "drawer", "bare", "wt-lone", "waits"}},
		{"under its parent thread", "talk", "talk", []string{"waits", "wt-git"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			waiting, err := branches(t).InsertFolder(forThread(t, "waits", "dev", "late"), endOfLevel)
			require.NoError(t, err)

			got, err := waiting.InsertThread("late", folder.Placement{Folder: "waits", ParentThread: tc.above}, 0)

			require.NoError(t, err)
			assert.Equal(t, tc.want, ids(got.Children(tc.level)))
		})
	}
}
