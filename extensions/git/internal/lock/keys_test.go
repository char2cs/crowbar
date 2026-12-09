package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestRecordsLiveUnderTheLocksNamespaceOfTheirOwner(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Lock(worktree()))
	_, found, err := r.host.Storage.Get("locks/" + ownerKey)
	requireNoError(t, err)
	requireEqual(t, found, true)
	requireNoError(t, r.service.Check("owner-2", lock.Commit))
}
