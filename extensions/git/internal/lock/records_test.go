package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestUpdateRetriesAfterALostRace(t *testing.T) {
	r := newRig(t)
	r.host.Storage.RaceWrite("locks/"+ownerKey, []byte(`{"mergeStrategy":"rebase"}`))
	requireNoError(t, r.service.Lock(worktree()))
	requireEqual(t, r.stored(), `{"lockOverride":true,"mergeStrategy":"rebase"}`)
}

func TestUpdateGivesUpAfterRepeatedConflicts(t *testing.T) {
	r := newRig(t)
	r.host.Faults.Inject(fault.CallStorageSet, fault.Conflict(9), 100)
	err := r.service.Lock(worktree())
	conflict := requireAs[lock.ConflictError](t, err)
	requireEqual(t, conflict.Revision, uint64(9))
	requireEqual(t, len(r.badges()), 0)
}

func TestUndecodableRecordsSurface(t *testing.T) {
	r := newRig(t)
	_, err := r.host.Storage.Set("locks/"+ownerKey, []byte("not json"), nil)
	requireNoError(t, err)
	if err = r.service.Check(ownerKey, lock.Commit); err == nil {
		t.Fatal("expected a decode failure")
	}
}

func TestStorageReadFailuresSurface(t *testing.T) {
	r := newRig(t)
	r.host.Faults.Inject(fault.CallStorageGet, fault.NewError(fault.KindUnavailable, "down"), 3)
	if err := r.service.Check(ownerKey, lock.Commit); err == nil {
		t.Fatal("check should fail")
	}
	if _, err := r.service.Strategy(ownerKey); err == nil {
		t.Fatal("strategy should fail")
	}
	if err := r.service.SyncProtected(worktree()); err == nil {
		t.Fatal("sync should fail")
	}
}
