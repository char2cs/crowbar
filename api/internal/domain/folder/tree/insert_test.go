package tree_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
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
			requireDense(t, got, "repo")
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
