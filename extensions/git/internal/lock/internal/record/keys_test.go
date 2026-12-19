package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
)

func TestRecordsLiveUnderTheLocksNamespaceOfTheirOwner(t *testing.T) {
	r := rig.New(t)
	rig.RequireNoError(t, r.Service().Lock(rig.Worktree()))
	_, found, err := r.Host().Storage.Get("locks/" + rig.OwnerKey)
	rig.RequireNoError(t, err)
	rig.RequireEqual(t, found, true)
	rig.RequireNoError(t, r.Service().Check("owner-2", scope.Commit))
}
