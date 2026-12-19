package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/testutil"
)

func TestRecordsLiveUnderTheLocksNamespaceOfTheirOwner(t *testing.T) {
	r := testutil.NewRig(t)
	testutil.RequireNoError(t, r.Service.Lock(testutil.Worktree()))
	_, found, err := r.Host.Storage.Get("locks/" + testutil.OwnerKey)
	testutil.RequireNoError(t, err)
	testutil.RequireEqual(t, found, true)
	testutil.RequireNoError(t, r.Service.Check("owner-2", scope.Commit))
}
