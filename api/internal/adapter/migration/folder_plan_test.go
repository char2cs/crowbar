package migration_test

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestFoldersImpl_RecordsAnAllocationForEveryWorktreeDirectory(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := newFoldersCorpus(t, h)
	written := writeFolders(t, h, corpus)

	assert.Equal(t, map[string]string{
		filepath.Join(corpus.live, "w1"):  "p1/git",
		corpus.missing:                    "p1/git",
		filepath.Join(corpus.live, "w8"):  "p1/git",
		filepath.Join(corpus.live, "w10"): "r2/git",
		filepath.Join(corpus.live, "w11"): "p1/git",
	}, written.allocations)
	assert.Less(t, slices.Index(written.puts, "allocation:"+corpus.missing), slices.Index(written.puts, "folder:w2"))
}

func TestFoldersImpl_WritesAFolderAfterItsParent(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := writeFolders(t, h, newFoldersCorpus(t, h))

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
			assert.Less(t, slices.Index(written.puts, tt.parent), slices.Index(written.puts, tt.child))
		})
	}
}

func TestFoldersImpl_SkipsWhatTheLegacyTreeNeverShowed(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := newFoldersCorpus(t, h)
	corpus.home.Repos = append(corpus.home.Repos, domain.Repository{ID: "r9", ProjectID: "ghost", Name: "stray", Path: "/x/stray"})
	corpus.home.Nodes = append(corpus.home.Nodes, tree.Node{ID: "r9", Kind: tree.KindRepo})

	written := writeFolders(t, h, corpus)

	assert.NotContains(t, written.folders, "r9")
	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, migrate.Options{})
	require.NoError(t, err)
	require.NotNil(t, report.Last)
	assert.Equal(t, int64(1), report.Last.Counts["skipped"])
}
