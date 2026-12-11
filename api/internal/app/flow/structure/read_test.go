package structure_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestTree_OneOffsetPerSourceDatabase(t *testing.T) {
	w := newWorld([]domainfolder.Folder{user("u", "")}, nil)

	got, err := w.tree(t)

	require.NoError(t, err)
	assert.Equal(t, structure.ReadOffsets{Folders: folderSeq, Threads: threadSeq}, got.Offsets)
	assert.Equal(t, int64(folderRev), got.Rev)
	assert.Equal(t, spaceID, got.Space)
}

func TestTree_ThreadsComeWithTheirPlacement(t *testing.T) {
	placement := domainfolder.Placement{Folder: "u", Order: 2}
	w := newWorld(
		[]domainfolder.Folder{user("u", "")},
		map[domain.ThreadID]domainfolder.Placement{"t1": placement},
		record("t1"),
		record("unplaced"),
	)

	got, err := w.tree(t)

	require.NoError(t, err)
	require.Len(t, got.Threads, 1)
	assert.Equal(t, "t1", got.Threads[0].ID)
	assert.Equal(t, placement, got.Threads[0].Placement)
}

func TestTree_OwnerEnabledComesFromTheCatalogue(t *testing.T) {
	tests := []struct {
		name      string
		catalogue []registry.Provision
		want      bool
	}{
		{"owner on", []registry.Provision{{Provider: gitOwner, Available: true}}, true},
		{"owner off keeps its folders listed", []registry.Provision{{Provider: gitOwner}}, false},
		{"owner missing from the catalogue", nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld([]domainfolder.Folder{owned("repo", ""), user("u", "")}, nil)
			w.extensions.catalogue = registry.Catalogue{Interfaces: tc.catalogue}

			got, err := w.tree(t)

			require.NoError(t, err)
			require.Equal(t, []string{"repo", "u"}, folderIDs(got))
			assert.Equal(t, tc.want, got.Folders[0].OwnerEnabled)
			assert.True(t, got.Folders[1].OwnerEnabled)
		})
	}
}

func TestTree_DetachedFoldersAreFlaggedNotDropped(t *testing.T) {
	w := newWorld([]domainfolder.Folder{detached("gone"), owned("here", "")}, nil)

	got, err := w.tree(t)

	require.NoError(t, err)
	require.Len(t, got.Folders, 2)
	assert.True(t, got.Folders[0].Detached)
	assert.False(t, got.Folders[1].Detached)
}

func TestTree_FileWriteDenyWithReason(t *testing.T) {
	tests := []struct {
		name   string
		rules  []extension.ConstraintRule
		denied bool
		reason string
	}{
		{"no rules", nil, false, ""},
		{"move rule is not a write deny", []extension.ConstraintRule{{On: "move", Effect: "run"}}, false, ""},
		{"file-write deny", []extension.ConstraintRule{{On: "file-write", Effect: "deny", Reason: lockReason}}, true, lockReason},
		{
			"deny found beside other rules",
			[]extension.ConstraintRule{{On: "move", Effect: "run"}, {On: "file-write", Effect: "deny", Reason: lockReason}},
			true,
			lockReason,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld([]domainfolder.Folder{owned("wt", "")}, nil)
			w.extensions.rules["wt"] = tc.rules

			got, err := w.tree(t)

			require.NoError(t, err)
			assert.Equal(t, structure.ReadFileWrite{Denied: tc.denied, Reason: tc.reason}, got.Folders[0].FileWrite)
		})
	}
}

func TestTree_UserFolderInsideLockedFolderInheritsTheDeny(t *testing.T) {
	w := newWorld([]domainfolder.Folder{
		owned("wt", ""),
		user("inside", "wt"),
		user("outside", ""),
	}, nil)
	w.extensions.rules["wt"] = []extension.ConstraintRule{{On: "file-write", Effect: "deny", Reason: lockReason}}

	got, err := w.tree(t)

	require.NoError(t, err)
	byID := map[string]structure.ReadFileWrite{}
	for _, shown := range got.Folders {
		byID[shown.ID] = shown.FileWrite
	}
	assert.True(t, byID["wt"].Denied)
	assert.True(t, byID["inside"].Denied)
	assert.Equal(t, lockReason, byID["inside"].Reason)
	assert.False(t, byID["outside"].Denied)
}

func TestTree_UnfinishedDeleteHidesTheSubtree(t *testing.T) {
	tests := []struct {
		name        string
		targets     []operation.Subject
		wantFolders []string
		wantThreads []string
	}{
		{"nothing deleting", nil, []string{"repo", "u", "wt"}, []string{"t-root", "t-wt", "t-sub"}},
		{
			"folder named by an operation takes everything under it",
			[]operation.Subject{{Space: spaceID, Folder: "repo"}},
			[]string{"u"},
			[]string{"t-root"},
		},
		{
			"space named by an operation hides the whole tree",
			[]operation.Subject{{Space: spaceID}},
			nil,
			nil,
		},
		{
			"another space's delete does not touch this one",
			[]operation.Subject{{Space: "other"}, {Space: "other", Folder: "repo"}},
			[]string{"repo", "u", "wt"},
			[]string{"t-root", "t-wt", "t-sub"},
		},
		{
			"an operation naming only a thread hides nothing",
			[]operation.Subject{{Space: spaceID, Thread: "t-wt"}},
			[]string{"repo", "u", "wt"},
			[]string{"t-root", "t-wt", "t-sub"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(
				[]domainfolder.Folder{owned("repo", ""), user("u", ""), owned("wt", "repo")},
				map[domain.ThreadID]domainfolder.Placement{
					"t-root": {Folder: ""},
					"t-wt":   {Folder: "wt"},
					"t-sub":  {ParentThread: "t-wt"},
				},
				record("t-root"), record("t-wt"), record("t-sub"),
			)
			w.operations.targets = tc.targets

			got, err := w.tree(t)

			require.NoError(t, err)
			assert.ElementsMatch(t, tc.wantFolders, folderIDs(got))
			assert.ElementsMatch(t, tc.wantThreads, threadIDs(got))
		})
	}
}

func TestTree_HiddenSpaceStillReportsOffsets(t *testing.T) {
	w := newWorld([]domainfolder.Folder{user("u", "")}, nil)
	w.operations.targets = []operation.Subject{{Space: spaceID}}

	got, err := w.tree(t)

	require.NoError(t, err)
	assert.Equal(t, structure.ReadOffsets{Folders: folderSeq, Threads: threadSeq}, got.Offsets)
}

func TestTree_SourceErrorsSurface(t *testing.T) {
	tests := []struct {
		name    string
		breakIt func(*world)
	}{
		{"folders", func(w *world) { w.folders.err = errBoom }},
		{"threads", func(w *world) { w.threads.err = errBoom }},
		{"operations", func(w *world) { w.operations.err = errBoom }},
		{"constraints", func(w *world) { w.extensions.err = errBoom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld([]domainfolder.Folder{owned("wt", "")}, nil)
			tc.breakIt(&w)

			_, err := w.tree(t)

			require.ErrorIs(t, err, errBoom)
		})
	}
}
