package tree_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/option"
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
			removed, _, err := levelOf(t, 0, 1, 2).RemoveThread("b", workingSet{})
			require.NoError(t, err)

			got, err := removed.InsertThread("new", folder.Placement{}, tc.index)

			require.NoError(t, err)
			assert.Equal(t, tc.want, orderByID(got))
		})
	}
}

func TestNewRowIndex_PlacesANewRow(t *testing.T) {
	tests := []struct {
		name     string
		options  option.Set
		children []string
		threads  []thread.ID
		want     []string
	}{
		{"last without options", option.Set{}, []string{"old", "older"}, []thread.ID{"chat"}, []string{"chat", "old", "older", "new"}},
		{"above the rows and after the chats", option.Set{NewestFirst: true}, []string{"old", "older"}, []thread.ID{"chat"}, []string{"chat", "new", "old", "older"}},
		{"on top with no chat", option.Set{NewestFirst: true}, []string{"old"}, nil, []string{"new", "old"}},
		{"after the chats when there is no row", option.Set{NewestFirst: true}, nil, []thread.ID{"chat"}, []string{"chat", "new"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := rowsUnder(t, tc.options, tc.threads, tc.children)

			got, err := current.InsertFolder(newFolder(t, "new", "parent", flowOwner), current.NewRowIndex("parent"))

			require.NoError(t, err)
			assert.Equal(t, tc.want, ids(got.Children("parent")))
		})
	}
}

func TestNewRowIndex_OfTheSpaceItselfIsTheEnd(t *testing.T) {
	current := fixture(t)

	assert.Equal(t, len(current.Children(noParent)), current.NewRowIndex(noParent))
}

func TestInsert_RefusedInARowBeingRemoved(t *testing.T) {
	tests := []struct {
		name   string
		insert func(current tree.Tree) error
	}{
		{"a row", func(current tree.Tree) error {
			_, err := current.InsertFolder(newFolder(t, "new", "u-deep", userOwner), 0)
			return err
		}},
		{"a chat", func(current tree.Tree) error {
			_, err := current.InsertThread("new", folder.Placement{Folder: "u-ideas"}, 0)
			return err
		}},
		{"a sub-thread of a chat in it", func(current tree.Tree) error {
			_, err := current.InsertThread("new", folder.Placement{ParentThread: "t-ideas"}, 0)
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			removing, err := fixture(t).MarkRemoving("u-ideas")
			require.NoError(t, err)

			err = tc.insert(removing)

			requireCode(t, problem.Conflict, err)
		})
	}
}

func rowsUnder(
	t *testing.T,
	options option.Set,
	chats []thread.ID,
	children []string,
) tree.Tree {
	t.Helper()
	current := withFolder(t, tree.Empty(testSpace), "parent", noParent, flowOwner)
	current, err := current.SetOptions("parent", options)
	require.NoError(t, err)
	for _, chat := range chats {
		current = withThread(t, current, chat.String(), folder.Placement{Folder: "parent"})
	}
	for _, child := range children {
		current = withFolder(t, current, child, "parent", flowOwner)
	}
	return current
}

func TestNewRowIndex_AfterARowWasDraggedAboveTheChatsStandsBehindTheLastChat(t *testing.T) {
	current := rowsUnder(t, option.Set{NewestFirst: true}, []thread.ID{"first", "second"}, []string{"dragged", "old"})
	current, err := current.MoveFolder("dragged", "parent", 0, workingSet{})
	require.NoError(t, err)
	require.Equal(t, []string{"dragged", "first", "second", "old"}, ids(current.Children("parent")))

	got, err := current.InsertFolder(newFolder(t, "new", "parent", flowOwner), current.NewRowIndex("parent"))

	require.NoError(t, err)
	assert.Equal(t, []string{"dragged", "first", "second", "new", "old"}, ids(got.Children("parent")))
}
