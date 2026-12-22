package folder_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree/snapshot"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/tests/migration/foldercorpus"
	"github.com/char2cs/crowbar/api/tests/migration/spacecorpus"
	"github.com/char2cs/crowbar/api/tests/migration/viewhome"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/placement/folderplan/folder"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/tree"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	migratetally "github.com/char2cs/crowbar/api/internal/core/migrate/tally"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestFoldersImpl_WritesEveryRepoAndWorkspaceAsAGitFolder(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := WriteFolders(t, h, foldercorpus.NewFoldersCorpus(t, h))

	for _, id := range []string{"r1", "r2", "r3", "w1", "w2", "w3", "w4", "w5", "w6", "w7", "w8", "w10", "w11"} {
		got, ok := written.Folders[id]
		require.True(t, ok, id)
		assert.Equal(t, "git", got.Owner().String(), id)
	}
	for _, id := range []string{"dw1", "dw2", "home1", "w9"} {
		assert.NotContains(t, written.Folders, id)
	}
	assert.Len(t, written.Folders, 13)
}

func TestFoldersImpl_CountsWhatItWrote(t *testing.T) {
	h := testutil.FixtureHome(t)
	WriteFolders(t, h, foldercorpus.NewFoldersCorpus(t, h))

	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, apply.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, migratetally.Counts{
		"repo_folders":        3,
		"worktree_folders":    5,
		"placeholder_folders": 5,
		"detached_folders":    1,
		"flattened":           1,
		"minted_threads":      9,
		"allocations":         5,
		"rehung":              1,
	}, report.Last.Counts)
}

func TestFoldersImpl_ARerunAfterAFailureWritesNothingTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := foldercorpus.NewFoldersCorpus(t, h)
	written := foldercorpus.NewRecordedFolders()
	written.FailAt, written.FailOnce = "w3", true

	err := RunFolders(t, h, corpus.Home, corpus.Chats, written)
	var halt *migratehalt.Halt
	require.ErrorAs(t, err, &halt)
	first := len(written.Puts)

	require.NoError(t, RunFolders(t, h, corpus.Home, corpus.Chats, written))

	seen := map[string]int{}
	for _, put := range written.Puts {
		seen[put]++
	}
	for put, n := range seen {
		assert.Equal(t, 1, n, put)
	}
	assert.Greater(t, len(written.Puts), first)
	assert.Contains(t, written.Folders, "w3")
}

func TestFoldersImpl_ReportsWhatCannotBeRead(t *testing.T) {
	errChats := errors.New("ledger unreadable")
	tests := []struct {
		name  string
		chats func(foldercorpus.FoldersCorpus) foldercorpus.RecordedChats
	}{
		{"a chat source that fails halts the step", func(foldercorpus.FoldersCorpus) foldercorpus.RecordedChats {
			return foldercorpus.RecordedChats{Err: errChats}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			corpus := foldercorpus.NewFoldersCorpus(t, h)
			written := foldercorpus.NewRecordedFolders()

			err := RunFolders(t, h, corpus.Home, tt.chats(corpus), written)

			var halt *migratehalt.Halt
			require.ErrorAs(t, err, &halt)
			require.ErrorContains(t, err, errChats.Error())
			assert.Empty(t, written.Puts)
		})
	}
}

func TestFoldersImpl_AHomeWithoutALegacyStoreWritesNothing(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := foldercorpus.NewFoldersCorpus(t, h)
	written := foldercorpus.NewRecordedFolders()
	sess, err := migration.Begin(context.Background(), h, apply.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	impl := folder.Impl(spacecorpus.SnapshotSource{Home: corpus.Home}, corpus.Chats, written)
	counts, err := impl.Apply(context.Background(), migratestep.Env{Home: h}, nil)

	require.NoError(t, err)
	assert.Empty(t, counts)
	assert.Empty(t, written.Puts)
}

func TestFoldersImpl_ARerunAfterAFailureBetweenAFolderAndItsThreadWritesNothingTwice(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := foldercorpus.NewFoldersCorpus(t, h)
	written := foldercorpus.NewRecordedFolders()
	written.FailMint = true

	var halt *migratehalt.Halt
	require.ErrorAs(t, RunFolders(t, h, corpus.Home, corpus.Chats, written), &halt)

	require.NoError(t, RunFolders(t, h, corpus.Home, corpus.Chats, written))

	seen := map[string]int{}
	for _, put := range written.Puts {
		seen[put]++
	}
	for put, n := range seen {
		assert.Equal(t, 1, n, put)
	}
}

func TestFoldersImpl_WritesUserFoldersBeneathOwnedFoldersAfterTheirParents(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := foldercorpus.NewFoldersCorpus(t, h)
	corpus.Home.Nodes = append(corpus.Home.Nodes,
		tree.Node{ID: "u1", Kind: tree.KindFolder, ParentID: "r1", Order: 20},
		tree.Node{ID: "u2", Kind: tree.KindFolder, ParentID: "w1", Order: 0},
		tree.Node{ID: "u3", Kind: tree.KindFolder, ParentID: "u1", Order: 0},
	)
	corpus.Home.Folders = append(corpus.Home.Folders,
		tree.Folder{ID: "u1", Name: "Under repo", HomeID: "home1"},
		tree.Folder{ID: "u2", Name: "Under worktree", HomeID: "home1"},
		tree.Folder{ID: "u3", Name: "Under that", HomeID: "home1"},
	)
	written := foldercorpus.NewRecordedFolders()
	written.FailAt, written.FailOnce = "u3", true

	var halt *migratehalt.Halt
	require.ErrorAs(t, RunFolders(t, h, corpus.Home, corpus.Chats, written), &halt)
	require.NoError(t, RunFolders(t, h, corpus.Home, corpus.Chats, written))

	seen := map[string]int{}
	for _, put := range written.Puts {
		seen[put]++
	}
	for put, n := range seen {
		assert.Equal(t, 1, n, put)
	}
	for id, f := range written.Folders {
		if f.Parent != "" && f.Parent != "f1" {
			require.Contains(t, written.Folders, f.Parent, id)
			assert.Less(t, slices.Index(written.Puts, "folder:"+f.Parent), slices.Index(written.Puts, "folder:"+id), id)
		}
	}
	for _, id := range []string{"u1", "u2", "u3"} {
		assert.True(t, written.Folders[id].Owner().IsUser(), id)
	}
	assert.Equal(t, "r1", written.Folders["u1"].Parent)
	assert.Equal(t, "w1", written.Folders["u2"].Parent)
	assert.Equal(t, "u1", written.Folders["u3"].Parent)
	assert.Equal(t, "f1", written.Folders["r1"].Parent)
}

func RunFolders(
	t *testing.T,
	h home.Home,
	legacyFacts snapshot.Home,
	chats foldercorpus.RecordedChats,
	destination folder.Destination,
) error {
	t.Helper()
	return viewhome.RunSteps(t, h, apply.Routines{
		viewhome.FoldersStep: folder.Impl(spacecorpus.SnapshotSource{Home: legacyFacts}, chats, destination),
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
