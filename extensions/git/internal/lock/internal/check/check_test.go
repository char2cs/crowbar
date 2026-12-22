package check_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/lockhost"
)

func TestCheckPassesWhileUnlocked(t *testing.T) {
	r := lockhost.New(t)
	for _, operation := range []scope.Operation{scope.Commit, scope.MergeInto, scope.Reparent, scope.Rename, scope.Remove} {
		assertion.RequireNoError(t, r.Service().Check(lockhost.OwnerKey, operation))
	}
	assertion.RequireNoError(t, r.Service().Unlock(lockhost.Worktree()))
	assertion.RequireNoError(t, r.Service().Check(lockhost.OwnerKey, scope.Commit))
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
			r := lockhost.New(t)
			assertion.RequireNoError(t, r.Service().Lock(lockhost.Worktree()))
			refused := assertion.RequireAs[veto.RefusedError](t, r.Service().Check(lockhost.OwnerKey, tc.operation))
			assertion.RequireEqual(t, refused, veto.RefusedError{Operation: tc.operation, Reason: tc.reason})
			assertion.RequireEqual(t, refused.Error(), tc.reason)
		})
	}
}

func TestCheckOnlyRefusesTheLockedOwner(t *testing.T) {
	r := lockhost.New(t)
	assertion.RequireNoError(t, r.Service().Lock(lockhost.Worktree()))
	assertion.RequireNoError(t, r.Service().Check("owner-2", scope.Commit))
}

func TestCheckStillRefusesAfterProtectionIsLifted(t *testing.T) {
	r := lockhost.New(t)
	assertion.RequireNoError(t, r.Service().SyncProtected(lockhost.Worktree()))
	assertion.RequireNoError(t, r.Service().SyncUnprotected(lockhost.Worktree()))
	assertion.RequireEqual(t, assertion.RequireAs[veto.RefusedError](t, r.Service().Check(lockhost.OwnerKey, scope.Remove)).Operation, scope.Remove)
}
