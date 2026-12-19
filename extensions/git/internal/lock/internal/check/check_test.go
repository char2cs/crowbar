package check_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/testutil"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

func TestCheckPassesWhileUnlocked(t *testing.T) {
	r := testutil.NewRig(t)
	for _, operation := range []scope.Operation{scope.Commit, scope.MergeInto, scope.Reparent, scope.Rename, scope.Remove} {
		testutil.RequireNoError(t, r.Service.Check(testutil.OwnerKey, operation))
	}
	testutil.RequireNoError(t, r.Service.Unlock(testutil.Worktree()))
	testutil.RequireNoError(t, r.Service.Check(testutil.OwnerKey, scope.Commit))
}

func TestCheckRefusesEveryOperationOnALockedBranch(t *testing.T) {
	cases := []struct {
		operation scope.Operation
		reason    string
	}{
		{operation: scope.Commit, reason: "workspace locked"},
		{operation: scope.MergeInto, reason: "parent is locked"},
		{operation: scope.Reparent, reason: "workspace is locked"},
		{operation: scope.Rename, reason: "workspace is locked"},
		{operation: scope.Remove, reason: "workspace is locked"},
	}
	for _, tc := range cases {
		t.Run(string(tc.operation), func(t *testing.T) {
			r := testutil.NewRig(t)
			testutil.RequireNoError(t, r.Service.Lock(testutil.Worktree()))
			refused := testutil.RequireAs[veto.RefusedError](t, r.Service.Check(testutil.OwnerKey, tc.operation))
			testutil.RequireEqual(t, refused, veto.RefusedError{Operation: tc.operation, Reason: tc.reason})
			testutil.RequireEqual(t, refused.Error(), tc.reason)
		})
	}
}

func TestCheckOnlyRefusesTheLockedOwner(t *testing.T) {
	r := testutil.NewRig(t)
	testutil.RequireNoError(t, r.Service.Lock(testutil.Worktree()))
	testutil.RequireNoError(t, r.Service.Check("owner-2", scope.Commit))
}

func TestCheckStillRefusesAfterProtectionIsLifted(t *testing.T) {
	r := testutil.NewRig(t)
	testutil.RequireNoError(t, r.Service.SyncProtected(testutil.Worktree()))
	testutil.RequireNoError(t, r.Service.SyncUnprotected(testutil.Worktree()))
	testutil.RequireEqual(t, testutil.RequireAs[veto.RefusedError](t, r.Service.Check(testutil.OwnerKey, scope.Remove)).Operation, scope.Remove)
}
