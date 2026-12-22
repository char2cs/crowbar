package check_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

func TestCheckPassesWhileUnlocked(t *testing.T) {
	r := New(t)
	for _, operation := range []scope.Operation{scope.Commit, scope.MergeInto, scope.Reparent, scope.Rename, scope.Remove} {
		RequireNoError(t, r.Service().Check(OwnerKey, operation))
	}
	RequireNoError(t, r.Service().Unlock(Worktree()))
	RequireNoError(t, r.Service().Check(OwnerKey, scope.Commit))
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
			r := New(t)
			RequireNoError(t, r.Service().Lock(Worktree()))
			refused := RequireAs[veto.RefusedError](t, r.Service().Check(OwnerKey, tc.operation))
			RequireEqual(t, refused, veto.RefusedError{Operation: tc.operation, Reason: tc.reason})
			RequireEqual(t, refused.Error(), tc.reason)
		})
	}
}

func TestCheckOnlyRefusesTheLockedOwner(t *testing.T) {
	r := New(t)
	RequireNoError(t, r.Service().Lock(Worktree()))
	RequireNoError(t, r.Service().Check("owner-2", scope.Commit))
}

func TestCheckStillRefusesAfterProtectionIsLifted(t *testing.T) {
	r := New(t)
	RequireNoError(t, r.Service().SyncProtected(Worktree()))
	RequireNoError(t, r.Service().SyncUnprotected(Worktree()))
	RequireEqual(t, RequireAs[veto.RefusedError](t, r.Service().Check(OwnerKey, scope.Remove)).Operation, scope.Remove)
}
