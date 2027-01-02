package reading_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/listing"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/reading"
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	domaintree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/operation/fact"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const (
	spaceID    = "s1"
	gitOwner   = domainextension.ID("git")
	otherOwner = domainextension.ID("other")
	lockReason = "Read-only: this branch is locked"
	folderRev  = 7
	folderSeq  = 11
	threadSeq  = 5
)

var errBoom = errors.New("boom")

type fakeFolders struct {
	snapshot folder.Snapshot
	err      error
}

func (f fakeFolders) Tree(
	context.Context,
	string,
) (
	folder.Snapshot,
	error,
) {
	return f.snapshot, f.err
}

func (f fakeFolders) Above(
	context.Context,
	string,
	string,
) (
	domaintree.Tree,
	error,
) {
	return f.snapshot.Tree, f.err
}

type fakeThreads struct {
	ids    []string
	offset int64
	err    error
}

func (f fakeThreads) Snapshot(
	context.Context,
	string,
) (
	ids []string,
	offset int64,
	err error,
) {
	return f.ids, f.offset, f.err
}

type fakeExtensions struct {
	asked *[]domainextension.ID
	on    []domainextension.ID
	rules map[string][]shape.ConstraintRule
	err   error
}

func (f fakeExtensions) On(
	id domainextension.ID,
) bool {
	return slices.Contains(f.on, id)
}

func (f fakeExtensions) ConstraintsByFolder(
	_ context.Context,
	owner domainextension.ID,
) (
	rules map[string][]shape.ConstraintRule,
	err error,
) {
	if f.asked != nil {
		*f.asked = append(*f.asked, owner)
	}
	return f.rules, f.err
}

type fakeOperations struct {
	targets []fact.Subject
	err     error
}

func (f fakeOperations) HiddenTargets(
	context.Context,
) (
	[]fact.Subject,
	error,
) {
	return f.targets, f.err
}

type world struct {
	folders    fakeFolders
	threads    fakeThreads
	extensions fakeExtensions
	operations fakeOperations
}

func (w world) tree(
	t *testing.T,
) (
	listing.Snapshot,
	error,
) {
	t.Helper()
	return reading.New(w.folders, w.threads, w.extensions, w.extensions, w.operations).Tree(context.Background(), spaceID)
}

func ownedFixture(
	id string,
	parent string,
) domainfolder.Folder {
	return domainfolder.Restore(
		domainfolder.Folder{ID: id, Space: spaceID, Parent: parent},
		domainfolder.ExtensionOwner(gitOwner),
		"",
	)
}

func detached(
	id string,
) domainfolder.Folder {
	gone := ownedFixture(id, "")
	gone.Detached = true
	return gone
}

func user(
	id string,
	parent string,
) domainfolder.Folder {
	return domainfolder.Restore(
		domainfolder.Folder{ID: id, Space: spaceID, Parent: parent},
		domainfolder.UserOwner(),
		"",
	)
}

func newWorld(
	folders []domainfolder.Folder,
	placements map[domainthread.ID]domainfolder.Placement,
	ids ...string,
) world {
	return world{
		folders: fakeFolders{snapshot: folder.Snapshot{
			Tree:   domaintree.Load(spaceID, folders, placements),
			Rev:    folderRev,
			Offset: folderSeq,
		}},
		threads: fakeThreads{ids: ids, offset: threadSeq},
		extensions: fakeExtensions{
			on:    []domainextension.ID{gitOwner},
			rules: map[string][]shape.ConstraintRule{},
		},
	}
}

func folderIDs(
	snapshot listing.Snapshot,
) (
	ids []string,
) {
	for _, shown := range snapshot.Folders {
		ids = append(ids, shown.ID)
	}
	return ids
}

func threadIDs(
	snapshot listing.Snapshot,
) (
	ids []string,
) {
	for _, shown := range snapshot.Threads {
		ids = append(ids, shown.ID)
	}
	return ids
}

func TestTree_OneOffsetPerSourceDatabase(t *testing.T) {
	w := newWorld([]domainfolder.Folder{user("u", "")}, nil)

	got, err := w.tree(t)

	require.NoError(t, err)
	assert.Equal(t, listing.Offsets{Folders: folderSeq, Threads: threadSeq}, got.Offsets)
	assert.Equal(t, int64(folderRev), got.Rev)
	assert.Equal(t, spaceID, got.Space)
}

func TestTree_ThreadsComeWithTheirPlacement(t *testing.T) {
	placement := domainfolder.Placement{Folder: "u", Order: 2}
	w := newWorld(
		[]domainfolder.Folder{user("u", "")},
		map[domainthread.ID]domainfolder.Placement{"t1": placement},
		"t1",
		"unplaced",
	)

	got, err := w.tree(t)

	require.NoError(t, err)
	require.Len(t, got.Threads, 1)
	assert.Equal(t, "t1", got.Threads[0].ID)
	assert.Equal(t, placement, got.Threads[0].Placement)
}

func TestTree_OwnerEnabledComesFromTheExtensionHost(t *testing.T) {
	tests := []struct {
		name string
		on   []domainextension.ID
		want bool
	}{
		{"owner on", []domainextension.ID{gitOwner}, true},
		{"owner off keeps its folders listed", nil, false},
		{"only another owner on keeps its folders listed", []domainextension.ID{otherOwner}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld([]domainfolder.Folder{ownedFixture("repo", ""), user("u", "")}, nil)
			w.extensions.on = tc.on

			got, err := w.tree(t)

			require.NoError(t, err)
			require.Equal(t, []string{"repo", "u"}, folderIDs(got))
			assert.Equal(t, tc.want, got.Folders[0].OwnerEnabled)
			assert.True(t, got.Folders[1].OwnerEnabled)
		})
	}
}

func TestTree_DetachedFoldersAreFlaggedNotDropped(t *testing.T) {
	w := newWorld([]domainfolder.Folder{detached("gone"), ownedFixture("here", "")}, nil)

	got, err := w.tree(t)

	require.NoError(t, err)
	require.Len(t, got.Folders, 2)
	assert.True(t, got.Folders[0].Detached)
	assert.False(t, got.Folders[1].Detached)
}

func TestTree_FileWriteDenyWithReason(t *testing.T) {
	tests := []struct {
		name   string
		rules  []shape.ConstraintRule
		denied bool
		reason string
	}{
		{"no rules", nil, false, ""},
		{"move rule is not a write deny", []shape.ConstraintRule{{On: "move", Effect: "run"}}, false, ""},
		{"file-write deny", []shape.ConstraintRule{{On: "file-write", Effect: "deny", Reason: lockReason}}, true, lockReason},
		{
			"deny found beside other rules",
			[]shape.ConstraintRule{{On: "move", Effect: "run"}, {On: "file-write", Effect: "deny", Reason: lockReason}},
			true,
			lockReason,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld([]domainfolder.Folder{ownedFixture("wt", "")}, nil)
			w.extensions.rules["wt"] = tc.rules

			got, err := w.tree(t)

			require.NoError(t, err)
			assert.Equal(t, listing.FileWrite{Denied: tc.denied, Reason: tc.reason}, got.Folders[0].FileWrite)
		})
	}
}

func TestTree_ReadsTheConstraintsOfAnOwnerOnce(t *testing.T) {
	w := newWorld([]domainfolder.Folder{ownedFixture("one", ""), ownedFixture("two", ""), ownedFixture("three", "")}, nil)
	asked := &[]domainextension.ID{}
	w.extensions.asked = asked

	_, err := w.tree(t)

	require.NoError(t, err)
	assert.Equal(t, []domainextension.ID{gitOwner}, *asked)
}

func TestTree_UserFolderInsideLockedFolderInheritsTheDeny(t *testing.T) {
	w := newWorld([]domainfolder.Folder{
		ownedFixture("wt", ""),
		user("inside", "wt"),
		user("outside", ""),
	}, nil)
	w.extensions.rules["wt"] = []shape.ConstraintRule{{On: "file-write", Effect: "deny", Reason: lockReason}}

	got, err := w.tree(t)

	require.NoError(t, err)
	byID := map[string]listing.FileWrite{}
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
		targets     []fact.Subject
		wantFolders []string
		wantThreads []string
	}{
		{"nothing deleting", nil, []string{"repo", "u", "wt"}, []string{"t-root", "t-wt", "t-sub"}},
		{
			"folder named by an operation takes everything under it",
			[]fact.Subject{{Space: spaceID, Folder: "repo"}},
			[]string{"u"},
			[]string{"t-root"},
		},
		{
			"space named by an operation hides the whole tree",
			[]fact.Subject{{Space: spaceID}},
			nil,
			nil,
		},
		{
			"another space's delete does not touch this one",
			[]fact.Subject{{Space: "other"}, {Space: "other", Folder: "repo"}},
			[]string{"repo", "u", "wt"},
			[]string{"t-root", "t-wt", "t-sub"},
		},
		{
			"an operation naming only a thread hides nothing",
			[]fact.Subject{{Space: spaceID, Thread: "t-wt"}},
			[]string{"repo", "u", "wt"},
			[]string{"t-root", "t-wt", "t-sub"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(
				[]domainfolder.Folder{ownedFixture("repo", ""), user("u", ""), ownedFixture("wt", "repo")},
				map[domainthread.ID]domainfolder.Placement{
					"t-root": {Folder: ""},
					"t-wt":   {Folder: "wt"},
					"t-sub":  {ParentThread: "t-wt"},
				},
				"t-root", "t-wt", "t-sub",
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
	w.operations.targets = []fact.Subject{{Space: spaceID}}

	got, err := w.tree(t)

	require.NoError(t, err)
	assert.Equal(t, listing.Offsets{Folders: folderSeq, Threads: threadSeq}, got.Offsets)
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
			w := newWorld([]domainfolder.Folder{ownedFixture("wt", "")}, nil)
			tc.breakIt(&w)

			_, err := w.tree(t)

			require.ErrorIs(t, err, errBoom)
		})
	}
}

func TestShown_OneRowReadsLikeTheWholeTree(t *testing.T) {
	folders := []domainfolder.Folder{
		ownedFixture("repo", ""),
		user("group", "repo"),
		ownedFixture("wt", "group"),
		user("u", ""),
	}
	placements := map[domainthread.ID]domainfolder.Placement{
		"t-root": {Folder: ""},
		"t-wt":   {Folder: "wt"},
		"t-sub":  {ParentThread: "t-wt"},
		"t-u":    {Folder: "u"},
	}
	tests := []struct {
		name    string
		targets []fact.Subject
		rules   map[string][]shape.ConstraintRule
	}{
		{name: "nothing hidden or locked"},
		{name: "a lock is inherited through user folders", rules: map[string][]shape.ConstraintRule{"repo": {{On: "file-write", Effect: "deny", Reason: lockReason}}}},
		{name: "a deleting folder hides what is under it", targets: []fact.Subject{{Space: spaceID, Folder: "group"}}},
		{name: "a deleting space hides every row", targets: []fact.Subject{{Space: spaceID}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld(folders, placements, "t-root", "t-wt", "t-sub", "t-u")
			w.operations.targets = tc.targets
			w.rule(tc.rules)
			whole, err := w.tree(t)
			require.NoError(t, err)
			read := reading.New(w.folders, w.threads, w.extensions, w.extensions, w.operations)

			assert.ElementsMatch(t, whole.Folders, shownAmong(t, read.ShownFolder, "repo", "group", "wt", "u", "missing"))
			assert.ElementsMatch(t, whole.Threads, shownAmong(t, read.ShownThread, "t-root", "t-wt", "t-sub", "t-u", "t-gone"))
		})
	}
}

func shownAmong[T any](
	t *testing.T,
	read func(context.Context, string, string) (T, bool, error),
	ids ...string,
) (shown []T) {
	t.Helper()
	for _, id := range ids {
		one, found, err := read(t.Context(), spaceID, id)
		require.NoError(t, err)
		if found {
			shown = append(shown, one)
		}
	}
	return shown
}

func TestShown_SourceErrorsSurface(t *testing.T) {
	tests := []struct {
		name    string
		breakIt func(*world)
	}{
		{"folders", func(w *world) { w.folders.err = errBoom }},
		{"operations", func(w *world) { w.operations.err = errBoom }},
		{"constraints", func(w *world) { w.extensions.err = errBoom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := newWorld([]domainfolder.Folder{ownedFixture("wt", "")}, nil)
			tc.breakIt(&w)

			_, _, err := reading.New(w.folders, w.threads, w.extensions, w.extensions, w.operations).ShownFolder(t.Context(), spaceID, "wt")

			require.ErrorIs(t, err, errBoom)
		})
	}
}

func (w *world) rule(rules map[string][]shape.ConstraintRule) {
	if rules != nil {
		w.extensions.rules = rules
	}
}

func TestRegression_AWorktreeIsReportedUnderTheThreadItHangsFrom(t *testing.T) {
	w := worktreeWorld()
	whole, err := w.tree(t)
	require.NoError(t, err)

	one, found, err := reading.New(w.folders, w.threads, w.extensions, w.extensions, w.operations).ShownFolder(t.Context(), spaceID, "wt")

	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, domainthread.ID("talk"), one.ParentThread)
	assert.Contains(t, whole.Folders, one)
}

func TestRegression_HiddenRowsFollowTheRowTheyHangFrom(t *testing.T) {
	w := worktreeWorld()
	w.operations.targets = []fact.Subject{{Space: spaceID, Folder: "above"}}

	got, err := w.tree(t)

	require.NoError(t, err)
	assert.Equal(t, []string{"repo"}, folderIDs(got))
	assert.Empty(t, threadIDs(got))
	read := reading.New(w.folders, w.threads, w.extensions, w.extensions, w.operations)
	assert.Empty(t, shownAmong(t, read.ShownFolder, "above", "wt"))
	assert.Empty(t, shownAmong(t, read.ShownThread, "talk", "git"))
}

func worktreeWorld() world {
	wt := ownedFixture("wt", "repo")
	return newWorld(
		[]domainfolder.Folder{ownedFixture("repo", ""), user("above", "repo"), domainfolder.Restore(wt, wt.Owner(), "git")},
		map[domainthread.ID]domainfolder.Placement{
			"talk": {Folder: "above"},
			"git":  {Folder: "wt", ParentThread: "talk"},
		},
		"talk", "git",
	)
}

func TestRegression_Tree_AStoredLoopNamesTheSameParentOnBothRecords(t *testing.T) {
	wt := domainfolder.Restore(ownedFixture("wt", "repo"), domainfolder.ExtensionOwner(gitOwner), "git")
	placements := map[domainthread.ID]domainfolder.Placement{
		"git":  {Folder: "wt", ParentThread: "talk"},
		"talk": {Folder: "wt"},
	}
	w := newWorld([]domainfolder.Folder{ownedFixture("repo", ""), wt}, placements, "git", "talk")

	snapshot, err := w.tree(t)

	require.NoError(t, err)
	assert.Equal(t, []string{"repo", "wt"}, folderIDs(snapshot))
	assert.Empty(t, snapshot.Folders[1].ParentThread)
	assert.Equal(t, []string{"git", "talk"}, threadIDs(snapshot))
	assert.Empty(t, snapshot.Threads[0].Placement.ParentThread)
}
