package keeper_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/lockhost"
)

func TestLockPublishesBadgeAndRules(t *testing.T) {
	r := lockhost.New(t)
	assertion.RequireNoError(t, r.Service().Lock(lockhost.Worktree()))
	assertion.RequireEqual(t, r.Badges(), lockhost.LockBadge())
	assertion.RequireEqual(t, r.Rules(), []constraint.Constraint{lockhost.ReparentRule(), lockhost.DenyRule()})
}

func TestUnlockClearsBadgeAndRestoresReparentRuleOnly(t *testing.T) {
	r := lockhost.New(t)
	assertion.RequireNoError(t, r.Service().Lock(lockhost.Worktree()))
	assertion.RequireNoError(t, r.Service().Unlock(lockhost.Worktree()))
	assertion.RequireEqual(t, len(r.Badges()), 0)
	assertion.RequireEqual(t, r.Rules(), []constraint.Constraint{lockhost.ReparentRule()})
}

func TestSyncDecoratesPlaceholders(t *testing.T) {
	r := lockhost.New(t)
	assertion.RequireNoError(t, r.Service().SyncProtected(lockhost.OfKind(scope.KindPlaceholder)))
	assertion.RequireEqual(t, r.Badges(), lockhost.LockBadge())
	assertion.RequireEqual(t, r.Rules(), []constraint.Constraint{lockhost.ReparentRule(), lockhost.DenyRule()})
}

func TestRefusedWriteConstraintLeavesTheReparentRuleAlone(t *testing.T) {
	r := lockhost.New(t)
	r.Host().Faults.Inject(fault.CallConstraintsSet, fault.NewError(fault.KindDeniedRefused, "fs grant"), 1)
	assertion.RequireNoError(t, r.Service().Lock(lockhost.Worktree()))
	assertion.RequireEqual(t, r.Rules(), []constraint.Constraint{lockhost.ReparentRule()})
	assertion.RequireEqual(t, r.Badges(), lockhost.LockBadge())
}

type failureCase struct {
	call fault.CallName
}

func (c failureCase) run(t *testing.T) {
	r := lockhost.New(t)
	r.Host().Faults.Inject(c.call, fault.NewError(fault.KindFailed, "boom"), 1)
	if err := r.Service().Lock(lockhost.Worktree()); err == nil {
		t.Fatal("expected the host failure to surface")
	}
}

func TestHostFailuresSurface(t *testing.T) {
	calls := []fault.CallName{fault.CallDecorationsSet, fault.CallConstraintsSet, fault.CallStorageSet}
	for _, call := range calls {
		t.Run(string(call), failureCase{call: call}.run)
	}
}
