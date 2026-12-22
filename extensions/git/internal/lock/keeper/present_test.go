package keeper_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

func TestLockPublishesBadgeAndRules(t *testing.T) {
	r := New(t)
	RequireNoError(t, r.Service().Lock(Worktree()))
	RequireEqual(t, r.Badges(), LockBadge())
	RequireEqual(t, r.Rules(), []constraint.Constraint{ReparentRule(), DenyRule()})
}

func TestUnlockClearsBadgeAndRestoresReparentRuleOnly(t *testing.T) {
	r := New(t)
	RequireNoError(t, r.Service().Lock(Worktree()))
	RequireNoError(t, r.Service().Unlock(Worktree()))
	RequireEqual(t, len(r.Badges()), 0)
	RequireEqual(t, r.Rules(), []constraint.Constraint{ReparentRule()})
}

func TestSyncDecoratesPlaceholders(t *testing.T) {
	r := New(t)
	RequireNoError(t, r.Service().SyncProtected(OfKind(scope.KindPlaceholder)))
	RequireEqual(t, r.Badges(), LockBadge())
	RequireEqual(t, r.Rules(), []constraint.Constraint{ReparentRule(), DenyRule()})
}

func TestRefusedWriteConstraintLeavesTheReparentRuleAlone(t *testing.T) {
	r := New(t)
	r.Host().Faults.Inject(fault.CallConstraintsSet, fault.NewError(fault.KindDeniedRefused, "fs grant"), 1)
	RequireNoError(t, r.Service().Lock(Worktree()))
	RequireEqual(t, r.Rules(), []constraint.Constraint{ReparentRule()})
	RequireEqual(t, r.Badges(), LockBadge())
}

type failureCase struct {
	call fault.CallName
}

func (c failureCase) run(t *testing.T) {
	r := New(t)
	r.Host().Faults.Inject(c.call, fault.NewError(fault.KindFailed, "boom"), 1)
	if err := r.Service().Lock(Worktree()); err == nil {
		t.Fatal("expected the host failure to surface")
	}
}

func TestHostFailuresSurface(t *testing.T) {
	calls := []fault.CallName{fault.CallDecorationsSet, fault.CallConstraintsSet, fault.CallStorageSet}
	for _, call := range calls {
		t.Run(string(call), failureCase{call: call}.run)
	}
}
