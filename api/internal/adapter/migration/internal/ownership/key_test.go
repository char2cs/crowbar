package ownership_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestFoldersImpl_KeysEachFolderByRepoRootWorktreePathOrBranch(t *testing.T) {
	h := testutil.FixtureHome(t)
	corpus := folderfix.NewFoldersCorpus(t, h)
	written := folderfix.WriteFolders(t, h, corpus)

	tests := []struct {
		name string
		id   string
		key  string
	}{
		{"a repo is keyed by its root", "r1", "repo:/code/p1/app"},
		{"a repo outside the project path is keyed by its root", "r2", "repo:/srv/elsewhere"},
		{"a worktree is keyed by repo root and worktree path", "w1", "repo:/code/p1/app/wt:" + filepath.Join(corpus.Live, "w1")},
		{"a worktree whose path is gone keeps its path in the key", "w2", "repo:/code/p1/app/wt:" + corpus.Missing},
		{"a held placeholder is keyed by repo root and branch", "w3", "repo:/code/p1/app/branch:release"},
		{"an unheld placeholder is keyed by repo root and branch", "w7", "repo:/code/p1/app/branch:lts"},
		{"a worktree of an outside repo is keyed by that repo's root", "w10", "repo:/srv/elsewhere/wt:" + filepath.Join(corpus.Live, "w10")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.key, written.Folders[tt.id].OwnerKey)
		})
	}
}
