package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

func TestUpdateRetriesAfterALostRace(t *testing.T) {
	r := rig.New(t)
	r.Host().Storage.RaceWrite("locks/"+rig.OwnerKey, []byte(`{"mergeStrategy":"rebase"}`))
	rig.RequireNoError(t, r.Service().Lock(rig.Worktree()))
	rig.RequireEqual(t, r.Stored(), `{"lockOverride":true,"mergeStrategy":"rebase"}`)
}

func TestUpdateGivesUpAfterRepeatedConflicts(t *testing.T) {
	r := rig.New(t)
	r.Host().Faults.Inject(fault.CallStorageSet, fault.Conflict(9), 100)
	err := r.Service().Lock(rig.Worktree())
	conflict := rig.RequireAs[veto.ConflictError](t, err)
	rig.RequireEqual(t, conflict.Revision, uint64(9))
	rig.RequireEqual(t, len(r.Badges()), 0)
}

func TestUndecodableRecordsSurface(t *testing.T) {
	r := rig.New(t)
	_, err := r.Host().Storage.Set("locks/"+rig.OwnerKey, []byte("not json"), nil)
	rig.RequireNoError(t, err)
	if err = r.Service().Check(rig.OwnerKey, scope.Commit); err == nil {
		t.Fatal("expected a decode failure")
	}
}

func TestStorageReadFailuresSurface(t *testing.T) {
	r := rig.New(t)
	r.Host().Faults.Inject(fault.CallStorageGet, fault.NewError(fault.KindUnavailable, "down"), 3)
	if err := r.Service().Check(rig.OwnerKey, scope.Commit); err == nil {
		t.Fatal("check should fail")
	}
	if _, err := r.Service().Strategy(rig.OwnerKey); err == nil {
		t.Fatal("strategy should fail")
	}
	if err := r.Service().SyncProtected(rig.Worktree()); err == nil {
		t.Fatal("sync should fail")
	}
}
