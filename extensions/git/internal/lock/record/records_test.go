package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

func TestUpdateRetriesAfterALostRace(t *testing.T) {
	r := rootfix.NewRig(t)
	r.Host.Storage.RaceWrite("locks/"+rootfix.OwnerKey, []byte(`{"mergeStrategy":"rebase"}`))
	rootfix.RequireNoError(t, r.Service.Lock(rootfix.Worktree()))
	rootfix.RequireEqual(t, r.Stored(), `{"lockOverride":true,"mergeStrategy":"rebase"}`)
}

func TestUpdateGivesUpAfterRepeatedConflicts(t *testing.T) {
	r := rootfix.NewRig(t)
	r.Host.Faults.Inject(fault.CallStorageSet, fault.Conflict(9), 100)
	err := r.Service.Lock(rootfix.Worktree())
	conflict := rootfix.RequireAs[veto.ConflictError](t, err)
	rootfix.RequireEqual(t, conflict.Revision, uint64(9))
	rootfix.RequireEqual(t, len(r.Badges()), 0)
}

func TestUndecodableRecordsSurface(t *testing.T) {
	r := rootfix.NewRig(t)
	_, err := r.Host.Storage.Set("locks/"+rootfix.OwnerKey, []byte("not json"), nil)
	rootfix.RequireNoError(t, err)
	if err = r.Service.Check(rootfix.OwnerKey, scope.Commit); err == nil {
		t.Fatal("expected a decode failure")
	}
}

func TestStorageReadFailuresSurface(t *testing.T) {
	r := rootfix.NewRig(t)
	r.Host.Faults.Inject(fault.CallStorageGet, fault.NewError(fault.KindUnavailable, "down"), 3)
	if err := r.Service.Check(rootfix.OwnerKey, scope.Commit); err == nil {
		t.Fatal("check should fail")
	}
	if _, err := r.Service.Strategy(rootfix.OwnerKey); err == nil {
		t.Fatal("strategy should fail")
	}
	if err := r.Service.SyncProtected(rootfix.Worktree()); err == nil {
		t.Fatal("sync should fail")
	}
}
