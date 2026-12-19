package toggle_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/keeper"
)

func TestUnlockActionClearsTheLockAndOffersLock(t *testing.T) {
	r := rig.New(t)
	call := invocation.Call{FolderID: rig.FolderID, FolderKey: rig.WorktreeKey}
	rig.RequireNoError(t, rig.Invoke(t, r, keeper.ActionLock, call))
	rig.RequireNoError(t, rig.Invoke(t, r, keeper.ActionUnlock, call))
	if len(r.Badges()) != 0 {
		t.Fatalf("badges = %v", r.Badges())
	}
	rig.RequireEqual(t, r.ActionIDs(), []string{keeper.ActionLock})
}
