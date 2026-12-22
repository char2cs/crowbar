package toggle_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/lockhost"
)

func TestUnlockActionClearsTheLock(t *testing.T) {
	r := lockhost.New(t)
	call := invocation.Call{FolderID: lockhost.FolderID, FolderKey: lockhost.WorktreeKey}
	assertion.RequireNoError(t, lockhost.Invoke(t, r, keeper.ActionLock, call))
	assertion.RequireNoError(t, lockhost.Invoke(t, r, keeper.ActionUnlock, call))
	if len(r.Badges()) != 0 {
		t.Fatalf("badges = %v", r.Badges())
	}
}
