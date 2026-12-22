package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

func TestRecordsLiveUnderTheLocksNamespaceOfTheirOwner(t *testing.T) {
	r := New(t)
	RequireNoError(t, r.Service().Lock(Worktree()))
	_, found, err := r.Host().Storage.Get("locks/" + OwnerKey)
	RequireNoError(t, err)
	RequireEqual(t, found, true)
	RequireNoError(t, r.Service().Check("owner-2", scope.Commit))
}
