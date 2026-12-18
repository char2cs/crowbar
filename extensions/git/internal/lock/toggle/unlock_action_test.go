package toggle_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
)

func TestUnlockActionClearsTheLockAndOffersLock(t *testing.T) {
	r := rootfix.NewRig(t)
	call := invocation.Call{FolderID: rootfix.FolderID, FolderKey: rootfix.WorktreeKey}
	rootfix.RequireNoError(t, rootfix.Invoke(t, r, keeper.ActionLock, call))
	rootfix.RequireNoError(t, rootfix.Invoke(t, r, keeper.ActionUnlock, call))
	if len(r.Badges()) != 0 {
		t.Fatalf("badges = %v", r.Badges())
	}
	rootfix.RequireEqual(t, r.ActionIDs(), []string{keeper.ActionLock})
}
