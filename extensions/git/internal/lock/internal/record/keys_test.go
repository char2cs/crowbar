package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/lockhost"
)

func TestRecordsLiveUnderTheLocksNamespaceOfTheirOwner(t *testing.T) {
	r := lockhost.New(t)
	assertion.RequireNoError(t, r.Service().Lock(lockhost.Worktree()))
	_, found, err := r.Host().Storage.Get("locks/" + lockhost.OwnerKey)
	assertion.RequireNoError(t, err)
	assertion.RequireEqual(t, found, true)
	assertion.RequireNoError(t, r.Service().Check("owner-2", scope.Commit))
}
