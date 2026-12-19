package site_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/keeper"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/testutil"
)

func TestCallFolderKeepsTheEngineFolderIdForPresentation(t *testing.T) {
	r := testutil.NewRig(t)
	call := invocation.Call{FolderID: testutil.FolderID, FolderKey: testutil.WorktreeKey}
	testutil.RequireNoError(t, testutil.Invoke(t, r, keeper.ActionLock, call))
	testutil.RequireEqual(t, r.ActionIDs(), []string{keeper.ActionUnlock})
}
