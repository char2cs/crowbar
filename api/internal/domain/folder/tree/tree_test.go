package tree_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/row"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

const (
	testSpace   = "space-1"
	endOfLevel  = 1 << 20
	userOwner   = "user"
	gitOwner    = "git"
	flowOwner   = "flow"
	noParent    = ""
	noThreadRow = ""
)

type workingSet map[thread.ID]bool

func (w workingSet) IsWorking(
	threadID thread.ID,
) bool {
	return w[threadID]
}

func owner(
	t *testing.T,
	raw string,
) folder.Owner {
	t.Helper()
	parsed, err := folder.ParseOwner(raw)
	require.NoError(t, err)
	return parsed
}

func newFolder(
	t *testing.T,
	id string,
	parent string,
	ownerName string,
) folder.Folder {
	t.Helper()
	key := ""
	if ownerName != userOwner {
		key = "key:" + id
	}
	created, err := folder.New(id, testSpace, owner(t, ownerName), key)
	require.NoError(t, err)
	created.Parent = parent
	created.Style.Label = id
	return created
}

func withFolder(
	t *testing.T,
	current tree.Tree,
	id string,
	parent string,
	ownerName string,
) tree.Tree {
	t.Helper()
	next, err := current.InsertFolder(newFolder(t, id, parent, ownerName), endOfLevel)
	require.NoError(t, err)
	return next
}

func withThread(
	t *testing.T,
	current tree.Tree,
	id string,
	at folder.Placement,
) tree.Tree {
	t.Helper()
	next, err := current.InsertThread(thread.ID(id), at, endOfLevel)
	require.NoError(t, err)
	return next
}

func fixture(t *testing.T) tree.Tree {
	t.Helper()
	current := tree.Empty(testSpace)
	current = withFolder(t, current, "u-ideas", noParent, userOwner)
	current = withFolder(t, current, "repo", noParent, gitOwner)
	current = withFolder(t, current, "repo2", noParent, flowOwner)
	current = withThread(t, current, "t-notes", folder.Placement{})
	current = withFolder(t, current, "wt-a", "repo", gitOwner)
	current = withFolder(t, current, "wt-b", "repo", gitOwner)
	current = withFolder(t, current, "u-in", "repo", userOwner)
	current = withFolder(t, current, "run-1", "repo2", flowOwner)
	current = withFolder(t, current, "u-deep", "u-ideas", userOwner)
	current = withThread(t, current, "t-a", folder.Placement{Folder: "wt-a"})
	current = withThread(t, current, "t-a-sub", folder.Placement{Folder: "wt-a", ParentThread: "t-a"})
	current = withThread(t, current, "t-ideas", folder.Placement{Folder: "u-ideas"})
	current = withThread(t, current, "t-in", folder.Placement{Folder: "u-in"})
	return current
}

func ids(rows []row.Row) (out []string) {
	out = make([]string, 0, len(rows))
	for _, listed := range rows {
		out = append(out, listed.ID)
	}
	return out
}

func ordersOf(rows []row.Row) (out []int) {
	for _, listed := range rows {
		out = append(out, listed.Order)
	}
	return out
}

func requireDense(
	t *testing.T,
	current tree.Tree,
	parent string,
) {
	t.Helper()
	for want, child := range current.Children(parent) {
		assert.Equal(t, want, child.Order, "%s under %q", child.ID, parent)
	}
}

func requireCode(
	t *testing.T,
	want problem.Code,
	err error,
) {
	t.Helper()
	require.Error(t, err)
	assert.Equal(t, want, problem.CodeOf(err))
}

func TestEmpty(t *testing.T) {
	current := tree.Empty(testSpace)

	assert.Equal(t, testSpace, current.Space())
	assert.Empty(t, current.Folders())
	assert.Empty(t, current.Placements())
	assert.Empty(t, current.Children(noParent))
}

func TestLoad_RoundTripsWhatTheTreeExposes(t *testing.T) {
	built := fixture(t)

	loaded := tree.Load(built.Space(), built.Folders(), built.Placements())

	assert.Equal(t, built.Folders(), loaded.Folders())
	assert.Equal(t, built.Placements(), loaded.Placements())
	assert.Equal(t, ids(built.Children(noParent)), ids(loaded.Children(noParent)))
}

func TestTree_Lookups(t *testing.T) {
	current := fixture(t)

	found, ok := current.Folder("wt-a")
	assert.True(t, ok)
	assert.Equal(t, "repo", found.Parent)
	_, ok = current.Folder("nowhere")
	assert.False(t, ok)
	placed, ok := current.Placement("t-a-sub")
	assert.True(t, ok)
	assert.Equal(t, folder.Placement{Folder: "wt-a", ParentThread: "t-a", Order: 0}, placed)
	_, ok = current.Placement("nowhere")
	assert.False(t, ok)
}

func TestTree_FoldersAreSortedByID(t *testing.T) {
	got := make([]string, 0)
	for _, stored := range fixture(t).Folders() {
		got = append(got, stored.ID)
	}

	assert.Equal(t, []string{"repo", "repo2", "run-1", "u-deep", "u-ideas", "u-in", "wt-a", "wt-b"}, got)
}

func TestTree_PlacementsAreACopy(t *testing.T) {
	current := fixture(t)

	current.Placements()["t-notes"] = folder.Placement{Folder: "repo"}

	placed, _ := current.Placement("t-notes")
	assert.Equal(t, noThreadRow, placed.Folder)
}

func TestRefusals_SayWhatTheUserSees(t *testing.T) {
	current := fixture(t)
	stale := updateOf(t, current, "wt-b")
	stale.Rev = 0
	tests := []struct {
		name string
		run  func() error
		code problem.Code
		said string
	}{
		{"a cycle", func() error { _, err := current.MoveFolder("u-ideas", "u-deep", 0, workingSet{}); return err }, problem.TreeCycle, "A row can't be moved inside itself"},
		{"not a container", func() error { _, err := current.MoveFolder("u-deep", "t-notes", 0, workingSet{}); return err }, problem.TreeNotAContainer, "That row can't hold this one"},
		{"another owner's current", func() error { _, err := current.MoveFolder("repo", "repo2", 0, workingSet{}); return err }, problem.TreeCrossContext, "This row can't be moved there."},
		{"a working thread", func() error { _, err := current.MoveFolder("wt-a", "repo", 0, workingSet{"t-a": true}); return err }, problem.TreeSubtreeWorking, "A chat in here is still working; stop it first"},
		{"a blank name", func() error { _, err := current.Rename("u-ideas", " "); return err }, problem.InvalidArgument, "A folder needs a name"},
		{"a stale write", func() error { _, err := current.Update("wt-b", stale); return err }, problem.InvalidArgument, "stale"},
		{"an existing id", func() error { _, err := current.InsertThread("t-a", folder.Placement{}, 0); return err }, problem.IDConflict, "the row is already placed"},
		{"an unknown row", func() error { _, err := current.Rename("nowhere", "x"); return err }, problem.NotFound, "no such row"},
		{"an owned folder's rename", func() error { _, err := current.Rename("repo", "x"); return err }, problem.Forbidden, "only its owner changes this row"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.run()

			require.Error(t, err)
			assert.Equal(t, tc.code, problem.CodeOf(err))
			assert.Equal(t, tc.said, problem.Of(err).Message)
		})
	}
}

func TestRefusals_NameNoGitConcept(t *testing.T) {
	err := func() error {
		_, err := fixture(t).MoveFolder("repo", "repo2", 0, workingSet{})
		return err
	}()

	assert.NotContains(t, problem.Of(err).Message, "repo")
	assert.NotContains(t, problem.Of(err).Message, "folder")
}

func nestedTree() tree.Tree {
	repo := folder.Restore(folder.Folder{ID: "repo", Space: testSpace, Path: "/r"}, folder.ExtensionOwner(gitOwner), "repo-key")
	lane := folder.Restore(folder.Folder{ID: "lane", Space: testSpace, Parent: "repo"}, folder.ExtensionOwner(flowOwner), "lane-key")
	inside := folder.Restore(folder.Folder{ID: "inside", Space: testSpace, Parent: "lane"}, folder.UserOwner(), "")
	outside := folder.Restore(folder.Folder{ID: "outside", Space: testSpace}, folder.UserOwner(), "")
	return tree.Load(testSpace, []folder.Folder{repo, lane, inside, outside}, nil)
}

func TestOwnedAtOrAboveAndInheritedPath(t *testing.T) {
	tests := []struct {
		name  string
		from  string
		owned string
		byGit string
		path  string
	}{
		{name: "the folder itself", from: "repo", owned: "repo", byGit: "repo", path: "/r"},
		{name: "an ancestor", from: "inside", owned: "lane", byGit: "repo", path: "/r"},
		{name: "nothing above", from: "outside"},
		{name: "unknown folder", from: "gone"},
		{name: "space level", from: noParent},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			nearest, found := nestedTree().NearestOwned(tc.from)
			byGit, gitFound := nestedTree().NearestOwnedBy(folder.ExtensionOwner(gitOwner), tc.from)

			assert.Equal(t, tc.owned != "", found)
			assert.Equal(t, tc.owned, nearest.ID)
			assert.Equal(t, tc.byGit != "", gitFound)
			assert.Equal(t, tc.byGit, byGit.ID)
			assert.Equal(t, tc.path, nestedTree().PathOf(tc.from))
		})
	}
}

func forThread(
	t *testing.T,
	id string,
	parent string,
	owns thread.ID,
) folder.Folder {
	t.Helper()
	made := newFolder(t, id, parent, gitOwner)
	return folder.Restore(made, made.Owner(), owns)
}

func branches(t *testing.T) tree.Tree {
	t.Helper()
	folders := []folder.Folder{
		newFolder(t, "repo", noParent, gitOwner),
		newFolder(t, "away", noParent, gitOwner),
		newFolder(t, "dev", "repo", gitOwner),
		newFolder(t, "drawer", "dev", userOwner),
		newFolder(t, "bare", "dev", gitOwner),
		forThread(t, "wt-git", "dev", "git"),
		forThread(t, "wt-lone", "dev", "lone"),
	}
	for at := range folders {
		folders[at].Rev = folder.FirstRev
		folders[at].Order = at
	}
	return tree.Load(testSpace, folders, map[thread.ID]folder.Placement{
		"talk":   {Folder: "dev", Order: 0},
		"aside":  {Folder: "dev", Order: 1},
		"drawn":  {Folder: "drawer"},
		"far":    {Folder: "away"},
		"git":    {Folder: "wt-git", ParentThread: "talk", Order: 9},
		"guest":  {Folder: "wt-git", Order: 1},
		"helper": {Folder: "wt-git", ParentThread: "git", Order: 2},
		"lone":   {Folder: "wt-lone"},
	})
}

type storedLoop struct {
	name    string
	folders []folder.Folder
	threads map[thread.ID]folder.Placement
	above   map[string]thread.ID
	parents map[string]string
}

func storedLoops(t *testing.T) []storedLoop {
	t.Helper()
	return []storedLoop{
		{
			name:    "a parent filed in its own git thread's folder",
			folders: []folder.Folder{newFolder(t, "repo", noParent, gitOwner), forThread(t, "wt", "repo", "git")},
			threads: map[thread.ID]folder.Placement{
				"git":   {Folder: "wt", ParentThread: "talk"},
				"talk":  {Folder: "wt"},
				"below": {Folder: "wt", ParentThread: "talk"},
			},
			above:   map[string]thread.ID{"wt": "", "git": "", "talk": "", "below": "talk"},
			parents: map[string]string{"wt": "repo", "talk": "wt", "below": "talk"},
		},
		{
			name:    "two git threads under each other",
			folders: []folder.Folder{newFolder(t, "repo", noParent, gitOwner), forThread(t, "one", "repo", "first"), forThread(t, "two", "one", "second")},
			threads: map[thread.ID]folder.Placement{
				"first":  {Folder: "one", ParentThread: "second"},
				"second": {Folder: "two", ParentThread: "first"},
			},
			above:   map[string]thread.ID{"one": "", "two": ""},
			parents: map[string]string{"one": "repo", "two": "one"},
		},
		{
			name:    "falling back to the folder closes a second loop",
			folders: []folder.Folder{newFolder(t, "repo", noParent, gitOwner), forThread(t, "two", "repo", "second"), forThread(t, "one", "two", "first")},
			threads: map[thread.ID]folder.Placement{
				"first":  {Folder: "one", ParentThread: "talk"},
				"talk":   {Folder: "one"},
				"second": {Folder: "two", ParentThread: "aside"},
				"aside":  {Folder: "one"},
			},
			above:   map[string]thread.ID{"one": "", "two": ""},
			parents: map[string]string{"two": "repo", "one": "two", "talk": "one", "aside": "one"},
		},
	}
}

func (l storedLoop) load() tree.Tree {
	return tree.Load(testSpace, l.folders, l.threads)
}

func (l storedLoop) checkParents(
	t *testing.T,
	current tree.Tree,
) {
	t.Helper()
	for id, above := range l.above {
		assert.Equal(t, above, current.ParentThread(id), id)
	}
	for id, parent := range l.parents {
		assert.Contains(t, ids(current.Children(parent)), id)
		assert.True(t, current.Within(parent, id), id)
		assert.True(t, current.Within("repo", id), id)
	}
}

func (l storedLoop) checkWorking(
	t *testing.T,
	current tree.Tree,
) {
	t.Helper()
	for id := range l.threads {
		_, err := current.MoveFolder("repo", noParent, 0, workingSet{id: true})
		requireCode(t, problem.TreeSubtreeWorking, err)
	}
}

func TestRegression_Load_AStoredLoopIsOneTreeForEveryReader(t *testing.T) {
	for _, loop := range storedLoops(t) {
		t.Run(loop.name, func(t *testing.T) {
			current := loop.load()

			loop.checkParents(t, current)
			loop.checkWorking(t, current)
			assert.ElementsMatch(t, slices.Collect(maps.Keys(loop.threads)), current.ThreadsIn("repo"))
			assert.Len(t, current.Covers("repo"), 1+len(loop.parents)+len(loop.threads))
		})
	}
}
