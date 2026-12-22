package keeper_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

func TestLockPublishesBadgeRulesAndUnlockAction(t *testing.T) {
	r := New(t)
	RequireNoError(t, r.Service().Lock(Worktree()))
	RequireEqual(t, r.Badges(), LockBadge())
	RequireEqual(t, r.Rules(), []constraint.Constraint{ReparentRule(), DenyRule()})
	RequireEqual(t, r.ActionIDs(), []string{"git.unlock"})
}

func TestUnlockClearsBadgeAndRestoresReparentRuleOnly(t *testing.T) {
	r := New(t)
	RequireNoError(t, r.Service().Lock(Worktree()))
	RequireNoError(t, r.Service().Unlock(Worktree()))
	RequireEqual(t, len(r.Badges()), 0)
	RequireEqual(t, r.Rules(), []constraint.Constraint{ReparentRule()})
	RequireEqual(t, r.ActionIDs(), []string{"git.lock"})
}

func TestLockKeepsActionsOtherPacketsPushed(t *testing.T) {
	r := New(t)
	other := []decoration.Decoration{{Actions: []decoration.ActionState{{ID: "git.retry", Enabled: true}}}}
	RequireNoError(t, r.Host().Decorations.Set(FolderTarget(FolderID), ActionsSurface, other))
	RequireNoError(t, r.Service().Lock(Worktree()))
	RequireNoError(t, r.Service().Unlock(Worktree()))
	RequireEqual(t, r.ActionIDs(), []string{"git.retry", "git.lock"})
}

func TestSyncDecoratesPlaceholdersWithoutOfferingActions(t *testing.T) {
	r := New(t)
	RequireNoError(t, r.Service().SyncProtected(OfKind(scope.KindPlaceholder)))
	RequireEqual(t, r.Badges(), LockBadge())
	RequireEqual(t, r.Rules(), []constraint.Constraint{ReparentRule(), DenyRule()})
	RequireEqual(t, len(r.ActionIDs()), 0)
}

func TestRefusedWriteConstraintLeavesTheReparentRuleAlone(t *testing.T) {
	r := New(t)
	r.Host().Faults.Inject(fault.CallConstraintsSet, fault.NewError(fault.KindDeniedRefused, "fs grant"), 1)
	RequireNoError(t, r.Service().Lock(Worktree()))
	RequireEqual(t, r.Rules(), []constraint.Constraint{ReparentRule()})
	RequireEqual(t, r.Badges(), LockBadge())
	RequireEqual(t, r.ActionIDs(), []string{"git.unlock"})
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
