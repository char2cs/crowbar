package keeper_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

func TestLockPublishesBadgeRulesAndUnlockAction(t *testing.T) {
	r := rootfix.NewRig(t)
	rootfix.RequireNoError(t, r.Service.Lock(rootfix.Worktree()))
	rootfix.RequireEqual(t, r.Badges(), rootfix.LockBadge())
	rootfix.RequireEqual(t, r.Rules(), []fake.Constraint{rootfix.ReparentRule(), rootfix.DenyRule()})
	rootfix.RequireEqual(t, r.ActionIDs(), []string{"git.unlock"})
}

func TestUnlockClearsBadgeAndRestoresReparentRuleOnly(t *testing.T) {
	r := rootfix.NewRig(t)
	rootfix.RequireNoError(t, r.Service.Lock(rootfix.Worktree()))
	rootfix.RequireNoError(t, r.Service.Unlock(rootfix.Worktree()))
	rootfix.RequireEqual(t, len(r.Badges()), 0)
	rootfix.RequireEqual(t, r.Rules(), []fake.Constraint{rootfix.ReparentRule()})
	rootfix.RequireEqual(t, r.ActionIDs(), []string{"git.lock"})
}

func TestLockKeepsActionsOtherPacketsPushed(t *testing.T) {
	r := rootfix.NewRig(t)
	other := []fake.Decoration{{Actions: []fake.ActionState{{ID: "git.retry", Enabled: true}}}}
	rootfix.RequireNoError(t, r.Host.Decorations.Set(rootfix.FolderTarget(rootfix.FolderID), rootfix.ActionsSurface, other))
	rootfix.RequireNoError(t, r.Service.Lock(rootfix.Worktree()))
	rootfix.RequireNoError(t, r.Service.Unlock(rootfix.Worktree()))
	rootfix.RequireEqual(t, r.ActionIDs(), []string{"git.retry", "git.lock"})
}

func TestSyncDecoratesPlaceholdersWithoutOfferingActions(t *testing.T) {
	r := rootfix.NewRig(t)
	rootfix.RequireNoError(t, r.Service.SyncProtected(rootfix.OfKind(scope.KindPlaceholder)))
	rootfix.RequireEqual(t, r.Badges(), rootfix.LockBadge())
	rootfix.RequireEqual(t, r.Rules(), []fake.Constraint{rootfix.ReparentRule(), rootfix.DenyRule()})
	rootfix.RequireEqual(t, len(r.ActionIDs()), 0)
}

func TestRefusedWriteConstraintLeavesTheReparentRuleAlone(t *testing.T) {
	r := rootfix.NewRig(t)
	r.Host.Faults.Inject(fake.CallConstraintsSet, fake.NewError(fake.KindDeniedRefused, "fs grant"), 1)
	rootfix.RequireNoError(t, r.Service.Lock(rootfix.Worktree()))
	rootfix.RequireEqual(t, r.Rules(), []fake.Constraint{rootfix.ReparentRule()})
	rootfix.RequireEqual(t, r.Badges(), rootfix.LockBadge())
	rootfix.RequireEqual(t, r.ActionIDs(), []string{"git.unlock"})
}

type failureCase struct {
	call fake.CallName
}

func (c failureCase) run(t *testing.T) {
	r := rootfix.NewRig(t)
	r.Host.Faults.Inject(c.call, fake.NewError(fake.KindFailed, "boom"), 1)
	if err := r.Service.Lock(rootfix.Worktree()); err == nil {
		t.Fatal("expected the host failure to surface")
	}
}

func TestHostFailuresSurface(t *testing.T) {
	calls := []fake.CallName{fake.CallDecorationsSet, fake.CallConstraintsSet, fake.CallStorageSet}
	for _, call := range calls {
		t.Run(string(call), failureCase{call: call}.run)
	}
}
