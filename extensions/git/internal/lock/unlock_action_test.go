package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestUnlockActionClearsTheLockAndOffersLock(t *testing.T) {
	r := newRig(t)
	call := guest.Call{FolderID: folderID, FolderKey: worktreeKey}
	requireNoError(t, invoke(t, r, lock.ActionLock, call))
	requireNoError(t, invoke(t, r, lock.ActionUnlock, call))
	if len(r.badges()) != 0 {
		t.Fatalf("badges = %v", r.badges())
	}
	requireEqual(t, r.actionIDs(), []string{lock.ActionLock})
}
