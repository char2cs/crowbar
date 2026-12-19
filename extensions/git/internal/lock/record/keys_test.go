package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

func TestRecordsLiveUnderTheLocksNamespaceOfTheirOwner(t *testing.T) {
	r := rootfix.NewRig(t)
	rootfix.RequireNoError(t, r.Service.Lock(rootfix.Worktree()))
	_, found, err := r.Host.Storage.Get("locks/" + rootfix.OwnerKey)
	rootfix.RequireNoError(t, err)
	rootfix.RequireEqual(t, found, true)
	rootfix.RequireNoError(t, r.Service.Check("owner-2", scope.Commit))
}
