package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestLockPublishesBadgeRulesAndUnlockAction(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Lock(worktree()))
	requireEqual(t, r.badges(), lockBadge())
	requireEqual(t, r.rules(), []constraint.Constraint{reparentRule(), denyRule()})
	requireEqual(t, r.actionIDs(), []string{"git.unlock"})
}

func TestUnlockClearsBadgeAndRestoresReparentRuleOnly(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Lock(worktree()))
	requireNoError(t, r.service.Unlock(worktree()))
	requireEqual(t, len(r.badges()), 0)
	requireEqual(t, r.rules(), []constraint.Constraint{reparentRule()})
	requireEqual(t, r.actionIDs(), []string{"git.lock"})
}

func TestLockKeepsActionsOtherPacketsPushed(t *testing.T) {
	r := newRig(t)
	other := []decoration.Decoration{{Actions: []decoration.ActionState{{ID: "git.retry", Enabled: true}}}}
	requireNoError(t, r.host.Decorations.Set(folderTarget(folderID), actionsSurface, other))
	requireNoError(t, r.service.Lock(worktree()))
	requireNoError(t, r.service.Unlock(worktree()))
	requireEqual(t, r.actionIDs(), []string{"git.retry", "git.lock"})
}

func TestSyncDecoratesPlaceholdersWithoutOfferingActions(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.SyncProtected(ofKind(lock.KindPlaceholder)))
	requireEqual(t, r.badges(), lockBadge())
	requireEqual(t, r.rules(), []constraint.Constraint{reparentRule(), denyRule()})
	requireEqual(t, len(r.actionIDs()), 0)
}

func TestRefusedWriteConstraintLeavesTheReparentRuleAlone(t *testing.T) {
	r := newRig(t)
	r.host.Faults.Inject(fault.CallConstraintsSet, fault.NewError(fault.KindDeniedRefused, "fs grant"), 1)
	requireNoError(t, r.service.Lock(worktree()))
	requireEqual(t, r.rules(), []constraint.Constraint{reparentRule()})
	requireEqual(t, r.badges(), lockBadge())
	requireEqual(t, r.actionIDs(), []string{"git.unlock"})
}

type failureCase struct {
	call fault.CallName
}

func (c failureCase) run(t *testing.T) {
	r := newRig(t)
	r.host.Faults.Inject(c.call, fault.NewError(fault.KindFailed, "boom"), 1)
	if err := r.service.Lock(worktree()); err == nil {
		t.Fatal("expected the host failure to surface")
	}
}

func TestHostFailuresSurface(t *testing.T) {
	calls := []fault.CallName{fault.CallDecorationsSet, fault.CallConstraintsSet, fault.CallStorageSet}
	for _, call := range calls {
		t.Run(string(call), failureCase{call: call}.run)
	}
}
