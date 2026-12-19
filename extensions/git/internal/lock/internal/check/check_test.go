package check_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

func TestCheckPassesWhileUnlocked(t *testing.T) {
	r := rig.New(t)
	for _, operation := range []scope.Operation{scope.Commit, scope.MergeInto, scope.Reparent, scope.Rename, scope.Remove} {
		rig.RequireNoError(t, r.Service().Check(rig.OwnerKey, operation))
	}
	rig.RequireNoError(t, r.Service().Unlock(rig.Worktree()))
	rig.RequireNoError(t, r.Service().Check(rig.OwnerKey, scope.Commit))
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
			r := rig.New(t)
			rig.RequireNoError(t, r.Service().Lock(rig.Worktree()))
			refused := rig.RequireAs[veto.RefusedError](t, r.Service().Check(rig.OwnerKey, tc.operation))
			rig.RequireEqual(t, refused, veto.RefusedError{Operation: tc.operation, Reason: tc.reason})
			rig.RequireEqual(t, refused.Error(), tc.reason)
		})
	}
}

func TestCheckOnlyRefusesTheLockedOwner(t *testing.T) {
	r := rig.New(t)
	rig.RequireNoError(t, r.Service().Lock(rig.Worktree()))
	rig.RequireNoError(t, r.Service().Check("owner-2", scope.Commit))
}

func TestCheckStillRefusesAfterProtectionIsLifted(t *testing.T) {
	r := rig.New(t)
	rig.RequireNoError(t, r.Service().SyncProtected(rig.Worktree()))
	rig.RequireNoError(t, r.Service().SyncUnprotected(rig.Worktree()))
	rig.RequireEqual(t, rig.RequireAs[veto.RefusedError](t, r.Service().Check(rig.OwnerKey, scope.Remove)).Operation, scope.Remove)
}
