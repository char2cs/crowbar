package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

func TestUpdateRetriesAfterALostRace(t *testing.T) {
	r := New(t)
	r.Host().Storage.RaceWrite("locks/"+OwnerKey, []byte(`{"mergeStrategy":"rebase"}`))
	RequireNoError(t, r.Service().Lock(Worktree()))
	RequireEqual(t, r.Stored(), `{"lockOverride":true,"mergeStrategy":"rebase"}`)
}

func TestUpdateGivesUpAfterRepeatedConflicts(t *testing.T) {
	r := New(t)
	r.Host().Faults.Inject(fault.CallStorageSet, fault.Conflict(9), 100)
	err := r.Service().Lock(Worktree())
	conflict := RequireAs[veto.ConflictError](t, err)
	RequireEqual(t, conflict.Revision, uint64(9))
	RequireEqual(t, len(r.Badges()), 0)
}

func TestUndecodableRecordsSurface(t *testing.T) {
	r := New(t)
	_, err := r.Host().Storage.Set("locks/"+OwnerKey, []byte("not json"), nil)
	RequireNoError(t, err)
	if err = r.Service().Check(OwnerKey, scope.Commit); err == nil {
		t.Fatal("expected a decode failure")
	}
}

func TestStorageReadFailuresSurface(t *testing.T) {
	r := New(t)
	r.Host().Faults.Inject(fault.CallStorageGet, fault.NewError(fault.KindUnavailable, "down"), 3)
	if err := r.Service().Check(OwnerKey, scope.Commit); err == nil {
		t.Fatal("check should fail")
	}
	if _, err := r.Service().Strategy(OwnerKey); err == nil {
		t.Fatal("strategy should fail")
	}
	if err := r.Service().SyncProtected(Worktree()); err == nil {
		t.Fatal("sync should fail")
	}
}
