package check_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

func TestCheckPassesWhileUnlocked(t *testing.T) {
	r := rootfix.NewRig(t)
	for _, operation := range []scope.Operation{scope.Commit, scope.MergeInto, scope.Reparent, scope.Rename, scope.Remove} {
		rootfix.RequireNoError(t, r.Service.Check(rootfix.OwnerKey, operation))
	}
	rootfix.RequireNoError(t, r.Service.Unlock(rootfix.Worktree()))
	rootfix.RequireNoError(t, r.Service.Check(rootfix.OwnerKey, scope.Commit))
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
			r := rootfix.NewRig(t)
			rootfix.RequireNoError(t, r.Service.Lock(rootfix.Worktree()))
			refused := rootfix.RequireAs[veto.RefusedError](t, r.Service.Check(rootfix.OwnerKey, tc.operation))
			rootfix.RequireEqual(t, refused, veto.RefusedError{Operation: tc.operation, Reason: tc.reason})
			rootfix.RequireEqual(t, refused.Error(), tc.reason)
		})
	}
}

func TestCheckOnlyRefusesTheLockedOwner(t *testing.T) {
	r := rootfix.NewRig(t)
	rootfix.RequireNoError(t, r.Service.Lock(rootfix.Worktree()))
	rootfix.RequireNoError(t, r.Service.Check("owner-2", scope.Commit))
}

func TestCheckStillRefusesAfterProtectionIsLifted(t *testing.T) {
	r := rootfix.NewRig(t)
	rootfix.RequireNoError(t, r.Service.SyncProtected(rootfix.Worktree()))
	rootfix.RequireNoError(t, r.Service.SyncUnprotected(rootfix.Worktree()))
	rootfix.RequireEqual(t, rootfix.RequireAs[veto.RefusedError](t, r.Service.Check(rootfix.OwnerKey, scope.Remove)).Operation, scope.Remove)
}
