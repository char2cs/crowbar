package record_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/testutil"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

func TestUpdateRetriesAfterALostRace(t *testing.T) {
	r := testutil.NewRig(t)
	r.Host.Storage.RaceWrite("locks/"+testutil.OwnerKey, []byte(`{"mergeStrategy":"rebase"}`))
	testutil.RequireNoError(t, r.Service.Lock(testutil.Worktree()))
	testutil.RequireEqual(t, r.Stored(), `{"lockOverride":true,"mergeStrategy":"rebase"}`)
}

func TestUpdateGivesUpAfterRepeatedConflicts(t *testing.T) {
	r := testutil.NewRig(t)
	r.Host.Faults.Inject(fake.CallStorageSet, fake.Conflict(9), 100)
	err := r.Service.Lock(testutil.Worktree())
	conflict := testutil.RequireAs[veto.ConflictError](t, err)
	testutil.RequireEqual(t, conflict.Revision, uint64(9))
	testutil.RequireEqual(t, len(r.Badges()), 0)
}

func TestUndecodableRecordsSurface(t *testing.T) {
	r := testutil.NewRig(t)
	_, err := r.Host.Storage.Set("locks/"+testutil.OwnerKey, []byte("not json"), nil)
	testutil.RequireNoError(t, err)
	if err = r.Service.Check(testutil.OwnerKey, scope.Commit); err == nil {
		t.Fatal("expected a decode failure")
	}
}

func TestStorageReadFailuresSurface(t *testing.T) {
	r := testutil.NewRig(t)
	r.Host.Faults.Inject(fake.CallStorageGet, fake.NewError(fake.KindUnavailable, "down"), 3)
	if err := r.Service.Check(testutil.OwnerKey, scope.Commit); err == nil {
		t.Fatal("check should fail")
	}
	if _, err := r.Service.Strategy(testutil.OwnerKey); err == nil {
		t.Fatal("strategy should fail")
	}
	if err := r.Service.SyncProtected(testutil.Worktree()); err == nil {
		t.Fatal("sync should fail")
	}
}
