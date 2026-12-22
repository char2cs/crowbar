package toggle_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
)

func TestUnlockActionClearsTheLockAndOffersLock(t *testing.T) {
	r := New(t)
	call := invocation.Call{FolderID: FolderID, FolderKey: WorktreeKey}
	RequireNoError(t, Invoke(t, r, keeper.ActionLock, call))
	RequireNoError(t, Invoke(t, r, keeper.ActionUnlock, call))
	if len(r.Badges()) != 0 {
		t.Fatalf("badges = %v", r.Badges())
	}
	RequireEqual(t, r.ActionIDs(), []string{keeper.ActionLock})
}
