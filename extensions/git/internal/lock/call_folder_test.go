package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestCallFolderKeepsTheEngineFolderIdForPresentation(t *testing.T) {
	r := newRig(t)
	call := guest.Call{FolderID: folderID, FolderKey: worktreeKey}
	requireNoError(t, invoke(t, r, lock.ActionLock, call))
	requireEqual(t, r.actionIDs(), []string{lock.ActionUnlock})
}
