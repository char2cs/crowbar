package ownership_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/folderfix"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestFoldersImpl_StatesAFolderByWhatHoldsItsBranch(t *testing.T) {
	h := testutil.FixtureHome(t)
	written := folderfix.WriteFolders(t, h, folderfix.NewFoldersCorpus(t, h))

	tests := []struct {
		name     string
		id       string
		state    folder.State
		pathless bool
		detached bool
	}{
		{"a repo is ready", "r1", folder.Ready(), false, false},
		{"a worktree on disk is ready", "w1", folder.Ready(), false, false},
		{"a worktree whose path no longer exists is detached", "w2", folder.Ready(), false, true},
		{"a protected branch held inside the Space is ready with no path", "w3", folder.Ready(), true, false},
		{"an unprotected branch held inside the Space is failed", "w4", folder.Failed("branch is still held; detach the holder first"), true, false},
		{"a branch held outside the Space is failed", "w5", folder.Failed("held outside this Space"), true, false},
		{"a branch held by another Crowbar workspace is failed", "w6", folder.Failed("branch is checked out in another Crowbar workspace"), true, false},
		{"a placeholder nobody holds is failed", "w7", folder.Failed("branch lts has no worktree yet"), true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := written.Folders[tt.id]
			assert.Equal(t, tt.state, got.State)
			assert.Equal(t, tt.detached, got.Detached)
			assert.Equal(t, tt.pathless, got.Path == "")
		})
	}
}
