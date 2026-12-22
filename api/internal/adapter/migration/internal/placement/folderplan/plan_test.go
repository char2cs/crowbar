package folderplan_test

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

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
