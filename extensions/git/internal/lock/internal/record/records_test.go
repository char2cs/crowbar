package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/lockhost"
)

func TestUpdateRetriesAfterALostRace(t *testing.T) {
	r := lockhost.New(t)
	r.Host().Storage.RaceWrite("locks/"+lockhost.OwnerKey, []byte(`{"mergeStrategy":"rebase"}`))
	assertion.RequireNoError(t, r.Service().Lock(lockhost.Worktree()))
	assertion.RequireEqual(t, r.Stored(), `{"lockOverride":true,"mergeStrategy":"rebase"}`)
}

func TestUpdateGivesUpAfterRepeatedConflicts(t *testing.T) {
	r := lockhost.New(t)
	r.Host().Faults.Inject(fault.CallStorageSet, fault.Conflict(9), 100)
	err := r.Service().Lock(lockhost.Worktree())
	conflict := assertion.RequireAs[veto.ConflictError](t, err)
	assertion.RequireEqual(t, conflict.Revision, uint64(9))
	assertion.RequireEqual(t, len(r.Badges()), 0)
}

func TestUndecodableRecordsSurface(t *testing.T) {
	r := lockhost.New(t)
	_, err := r.Host().Storage.Set("locks/"+lockhost.OwnerKey, []byte("not json"), nil)
	assertion.RequireNoError(t, err)
	if err = r.Service().Check(lockhost.OwnerKey, scope.Commit); err == nil {
		t.Fatal("expected a decode failure")
	}
}

func TestStorageReadFailuresSurface(t *testing.T) {
	r := lockhost.New(t)
	r.Host().Faults.Inject(fault.CallStorageGet, fault.NewError(fault.KindUnavailable, "down"), 3)
	if err := r.Service().Check(lockhost.OwnerKey, scope.Commit); err == nil {
		t.Fatal("check should fail")
	}
	if _, err := r.Service().Strategy(lockhost.OwnerKey); err == nil {
		t.Fatal("strategy should fail")
	}
	if err := r.Service().SyncProtected(lockhost.Worktree()); err == nil {
		t.Fatal("sync should fail")
	}
}
