package folderplan_test

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	placementspace "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/space"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot/classifier"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	foldertree "github.com/char2cs/crowbar/api/internal/domain/folder/tree"

	folderstep "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/folder"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/tests/migration/foldercorpus"
	"github.com/char2cs/crowbar/api/tests/migration/spacecorpus"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestFoldersImpl_RecordsAnAllocationForEveryWorktreeDirectory(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := foldercorpus.NewFoldersCorpus(t, h)
	written := WriteFolders(t, h, corpus)

	assert.Equal(t, map[string]string{
		filepath.Join(corpus.Live, "w1"):  "p1/git",
		corpus.Missing:                    "p1/git",
		filepath.Join(corpus.Live, "w8"):  "p1/git",
		filepath.Join(corpus.Live, "w10"): "r2/git",
		filepath.Join(corpus.Live, "w11"): "p1/git",
	}, written.Allocations)
	assert.Less(t, slices.Index(written.Puts, "allocation:"+corpus.Missing), slices.Index(written.Puts, "folder:w2"))
}

func TestFoldersImpl_WritesAFolderAfterItsParent(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := WriteFolders(t, h, foldercorpus.NewFoldersCorpus(t, h))

	tests := []struct {
		name   string
		parent string
		child  string
	}{
		{"a worktree follows its repo", "folder:r1", "folder:w1"},
		{"a worktree of an outside repo follows that repo", "folder:r2", "folder:w10"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Less(t, slices.Index(written.Puts, tt.parent), slices.Index(written.Puts, tt.child))
		})
	}
}

func TestFoldersImpl_SkipsWhatTheLegacyTreeNeverShowed(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := foldercorpus.NewFoldersCorpus(t, h)
	corpus.Home.Repos = append(corpus.Home.Repos, legacy.Repository{ID: "r9", ProjectID: "ghost", Name: "stray", Path: "/x/stray"})
	corpus.Home.Nodes = append(corpus.Home.Nodes, tree.Node{ID: "r9", Kind: tree.KindRepo})

	written := WriteFolders(t, h, corpus)

	assert.NotContains(t, written.Folders, "r9")
	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, apply.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, int64(1), report.Last.Counts["skipped"])
}

func TestFoldersImpl_AThreadBetweenTwoKindsOfFolderKeepsItsPlace(t *testing.T) {
	h := testutil.FixtureHome(t)
	facts := snapshot.Home{
		Projects:   []legacy.Project{{ID: "p1", Name: "Alpha", Path: "/code/p1"}},
		Workspaces: []legacy.Workspace{{ID: "home1", ProjectID: "p1", Kind: legacy.KindHome}},
		Repos:      []legacy.Repository{{ID: "r1", ProjectID: "p1", Name: "app", Path: "/code/p1/app"}},
		Folders:    []tree.Folder{{ID: "notes", Name: "Notes", HomeID: "home1"}},
		Nodes: []tree.Node{
			{ID: "r1", Kind: tree.KindRepo, Order: 1},
			{ID: "notes", Kind: tree.KindFolder, Order: 2},
		},
		Chats: []tree.Chat{{ID: "c1", Workspace: "home1"}},
	}
	classified := classifier.Classify(facts)
	source := spacecorpus.SnapshotSource{Home: classified.Home}
	spaces, owned := spacecorpus.NewRecordedSpaces(), foldercorpus.NewRecordedFolders()
	require.NoError(t, viewhome.RunSteps(t, h, apply.Routines{
		viewhome.SpacesStep:  placementspace.Impl(source, spaces),
		viewhome.FoldersStep: folderstep.Impl(source, foldercorpus.RecordedChats{}, owned),
	}))

	shown, err := foldertree.Empty("p1").InsertFolder(spaces.Folders["notes"], spaces.Folders["notes"].Order)
	require.NoError(t, err)
	shown, err = shown.InsertFolder(owned.Folders["r1"], owned.Folders["r1"].Order)
	require.NoError(t, err)
	shown, err = shown.InsertThread("c1", folder.Placement{}, 0)
	require.NoError(t, err)

	ids := []string{}
	for _, row := range shown.Children("") {
		ids = append(ids, row.ID)
	}
	assert.Equal(t, []string{"c1", "r1", "notes"}, ids)
}

func RunFolders(
	t *testing.T,
	h home.Home,
	legacyFacts snapshot.Home,
	chats foldercorpus.RecordedChats,
	destination folderstep.Destination,
) error {
	t.Helper()
	return viewhome.RunSteps(t, h, apply.Routines{
		viewhome.FoldersStep: folderstep.Impl(spacecorpus.SnapshotSource{Home: legacyFacts}, chats, destination),
	})
}

func WriteFolders(
	t *testing.T,
	h home.Home,
	corpus foldercorpus.FoldersCorpus,
) *foldercorpus.RecordedFolders {
	t.Helper()
	written := foldercorpus.NewRecordedFolders()
	require.NoError(t, RunFolders(t, h, corpus.Home, corpus.Chats, written))
	return written
}
