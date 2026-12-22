package site_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
)

func TestCallFolderKeepsTheEngineFolderIdForPresentation(t *testing.T) {
	r := New(t)
	call := invocation.Call{FolderID: FolderID, FolderKey: WorktreeKey}
	RequireNoError(t, Invoke(t, r, keeper.ActionLock, call))
	RequireEqual(t, r.ActionIDs(), []string{keeper.ActionUnlock})
}
