package folder_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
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

type workingSet map[domain.ThreadID]bool

func (w workingSet) IsWorking(
	thread domain.ThreadID,
) bool {
	return w[thread]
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
	tree folder.Tree,
	id string,
	parent string,
	ownerName string,
) folder.Tree {
	t.Helper()
	next, err := tree.InsertFolder(newFolder(t, id, parent, ownerName), endOfLevel)
	require.NoError(t, err)
	return next
}

func withThread(
	t *testing.T,
	tree folder.Tree,
	id string,
	at folder.Placement,
) folder.Tree {
	t.Helper()
	next, err := tree.InsertThread(domain.ThreadID(id), at, endOfLevel)
	require.NoError(t, err)
	return next
}

func fixture(t *testing.T) folder.Tree {
	t.Helper()
	tree := folder.Empty(testSpace)
	tree = withFolder(t, tree, "u-ideas", noParent, userOwner)
	tree = withFolder(t, tree, "repo", noParent, gitOwner)
	tree = withFolder(t, tree, "repo2", noParent, flowOwner)
	tree = withThread(t, tree, "t-notes", folder.Placement{})
	tree = withFolder(t, tree, "wt-a", "repo", gitOwner)
	tree = withFolder(t, tree, "wt-b", "repo", gitOwner)
	tree = withFolder(t, tree, "u-in", "repo", userOwner)
	tree = withFolder(t, tree, "run-1", "repo2", flowOwner)
	tree = withFolder(t, tree, "u-deep", "u-ideas", userOwner)
	tree = withThread(t, tree, "t-a", folder.Placement{Folder: "wt-a"})
	tree = withThread(t, tree, "t-a-sub", folder.Placement{Folder: "wt-a", ParentThread: "t-a"})
	tree = withThread(t, tree, "t-ideas", folder.Placement{Folder: "u-ideas"})
	tree = withThread(t, tree, "t-in", folder.Placement{Folder: "u-in"})
	return tree
}

func ids(rows []folder.Row) (out []string) {
	out = make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.ID)
	}
	return out
}

func requireDense(
	t *testing.T,
	tree folder.Tree,
	parent string,
) {
	t.Helper()
	for want, row := range tree.Children(parent) {
		assert.Equal(t, want, row.Order, "%s under %q", row.ID, parent)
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
	tree := folder.Empty(testSpace)

	assert.Equal(t, testSpace, tree.Space())
	assert.Empty(t, tree.Folders())
	assert.Empty(t, tree.Placements())
	assert.Empty(t, tree.Children(noParent))
}

func TestLoad_RoundTripsWhatTheTreeExposes(t *testing.T) {
	built := fixture(t)

	loaded := folder.Load(built.Space(), built.Folders(), built.Placements())

	assert.Equal(t, built.Folders(), loaded.Folders())
	assert.Equal(t, built.Placements(), loaded.Placements())
	assert.Equal(t, ids(built.Children(noParent)), ids(loaded.Children(noParent)))
}

func TestTree_Lookups(t *testing.T) {
	tree := fixture(t)

	found, ok := tree.Folder("wt-a")
	assert.True(t, ok)
	assert.Equal(t, "repo", found.Parent)
	_, ok = tree.Folder("nowhere")
	assert.False(t, ok)
	placed, ok := tree.Placement("t-a-sub")
	assert.True(t, ok)
	assert.Equal(t, folder.Placement{Folder: "wt-a", ParentThread: "t-a", Order: 0}, placed)
	_, ok = tree.Placement("nowhere")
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
	tree := fixture(t)

	tree.Placements()["t-notes"] = folder.Placement{Folder: "repo"}

	placed, _ := tree.Placement("t-notes")
	assert.Equal(t, noThreadRow, placed.Folder)
}
