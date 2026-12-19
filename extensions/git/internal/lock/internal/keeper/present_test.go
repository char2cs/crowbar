package keeper_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/adapter"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
)

func TestLockPublishesBadgeRulesAndUnlockAction(t *testing.T) {
	r := rig.New(t)
	rig.RequireNoError(t, r.Service().Lock(rig.Worktree()))
	rig.RequireEqual(t, r.Badges(), rig.LockBadge())
	rig.RequireEqual(t, r.Rules(), []constraint.Constraint{rig.ReparentRule(), rig.DenyRule()})
	rig.RequireEqual(t, r.ActionIDs(), []string{"git.unlock"})
}

func TestUnlockClearsBadgeAndRestoresReparentRuleOnly(t *testing.T) {
	r := rig.New(t)
	rig.RequireNoError(t, r.Service().Lock(rig.Worktree()))
	rig.RequireNoError(t, r.Service().Unlock(rig.Worktree()))
	rig.RequireEqual(t, len(r.Badges()), 0)
	rig.RequireEqual(t, r.Rules(), []constraint.Constraint{rig.ReparentRule()})
	rig.RequireEqual(t, r.ActionIDs(), []string{"git.lock"})
}

func TestLockKeepsActionsOtherPacketsPushed(t *testing.T) {
	r := rig.New(t)
	other := []decoration.Decoration{{Actions: []decoration.ActionState{{ID: "git.retry", Enabled: true}}}}
	rig.RequireNoError(t, r.Host().Decorations.Set(adapter.FolderTarget(rig.FolderID), adapter.ActionsSurface, other))
	rig.RequireNoError(t, r.Service().Lock(rig.Worktree()))
	rig.RequireNoError(t, r.Service().Unlock(rig.Worktree()))
	rig.RequireEqual(t, r.ActionIDs(), []string{"git.retry", "git.lock"})
}

func TestSyncDecoratesPlaceholdersWithoutOfferingActions(t *testing.T) {
	r := rig.New(t)
	rig.RequireNoError(t, r.Service().SyncProtected(rig.OfKind(scope.KindPlaceholder)))
	rig.RequireEqual(t, r.Badges(), rig.LockBadge())
	rig.RequireEqual(t, r.Rules(), []constraint.Constraint{rig.ReparentRule(), rig.DenyRule()})
	rig.RequireEqual(t, len(r.ActionIDs()), 0)
}

func TestRefusedWriteConstraintLeavesTheReparentRuleAlone(t *testing.T) {
	r := rig.New(t)
	r.Host().Faults.Inject(fault.CallConstraintsSet, fault.NewError(fault.KindDeniedRefused, "fs grant"), 1)
	rig.RequireNoError(t, r.Service().Lock(rig.Worktree()))
	rig.RequireEqual(t, r.Rules(), []constraint.Constraint{rig.ReparentRule()})
	rig.RequireEqual(t, r.Badges(), rig.LockBadge())
	rig.RequireEqual(t, r.ActionIDs(), []string{"git.unlock"})
}

type failureCase struct {
	call fault.CallName
}

func (c failureCase) run(t *testing.T) {
	r := rig.New(t)
	r.Host().Faults.Inject(c.call, fault.NewError(fault.KindFailed, "boom"), 1)
	if err := r.Service().Lock(rig.Worktree()); err == nil {
		t.Fatal("expected the host failure to surface")
	}
}

func TestHostFailuresSurface(t *testing.T) {
	calls := []fault.CallName{fault.CallDecorationsSet, fault.CallConstraintsSet, fault.CallStorageSet}
	for _, call := range calls {
		t.Run(string(call), failureCase{call: call}.run)
	}
}
