package site_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/keeper"
)

func TestCallFolderKeepsTheEngineFolderIdForPresentation(t *testing.T) {
	r := rig.New(t)
	call := invocation.Call{FolderID: rig.FolderID, FolderKey: rig.WorktreeKey}
	rig.RequireNoError(t, rig.Invoke(t, r, keeper.ActionLock, call))
	rig.RequireEqual(t, r.ActionIDs(), []string{keeper.ActionUnlock})
}
