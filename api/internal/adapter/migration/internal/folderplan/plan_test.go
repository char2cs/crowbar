package folderplan_test

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestFoldersImpl_RecordsAnAllocationForEveryWorktreeDirectory(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := folderfix.NewFoldersCorpus(t, h)
	written := folderfix.WriteFolders(t, h, corpus)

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
	written := folderfix.WriteFolders(t, h, folderfix.NewFoldersCorpus(t, h))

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
	corpus := folderfix.NewFoldersCorpus(t, h)
	corpus.Home.Repos = append(corpus.Home.Repos, workspace.Repository{ID: "r9", ProjectID: "ghost", Name: "stray", Path: "/x/stray"})
	corpus.Home.Nodes = append(corpus.Home.Nodes, node.Node{ID: "r9", Kind: node.KindRepo})

	written := folderfix.WriteFolders(t, h, corpus)

	assert.NotContains(t, written.Folders, "r9")
	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, setting.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, int64(1), report.Last.Counts["skipped"])
}
