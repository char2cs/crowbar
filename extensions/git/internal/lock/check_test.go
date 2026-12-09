package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestCheckPassesWhileUnlocked(t *testing.T) {
	r := newRig(t)
	for _, operation := range []lock.Operation{lock.Commit, lock.MergeInto, lock.Reparent, lock.Rename, lock.Remove} {
		requireNoError(t, r.service.Check(ownerKey, operation))
	}
	requireNoError(t, r.service.Unlock(worktree()))
	requireNoError(t, r.service.Check(ownerKey, lock.Commit))
}

func TestCheckRefusesEveryOperationOnALockedBranch(t *testing.T) {
	cases := []struct {
		operation lock.Operation
		reason    string
	}{
		{operation: lock.Commit, reason: "workspace locked"},
		{operation: lock.MergeInto, reason: "parent is locked"},
		{operation: lock.Reparent, reason: "workspace is locked"},
		{operation: lock.Rename, reason: "workspace is locked"},
		{operation: lock.Remove, reason: "workspace is locked"},
	}
	for _, tc := range cases {
		t.Run(string(tc.operation), func(t *testing.T) {
			r := newRig(t)
			requireNoError(t, r.service.Lock(worktree()))
			refused := requireAs[lock.RefusedError](t, r.service.Check(ownerKey, tc.operation))
			requireEqual(t, refused, lock.RefusedError{Operation: tc.operation, Reason: tc.reason})
			requireEqual(t, refused.Error(), tc.reason)
		})
	}
}

func TestCheckOnlyRefusesTheLockedOwner(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Lock(worktree()))
	requireNoError(t, r.service.Check("owner-2", lock.Commit))
}

func TestCheckStillRefusesAfterProtectionIsLifted(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.SyncProtected(worktree()))
	requireNoError(t, r.service.SyncUnprotected(worktree()))
	requireEqual(t, requireAs[lock.RefusedError](t, r.service.Check(ownerKey, lock.Remove)).Operation, lock.Remove)
}
