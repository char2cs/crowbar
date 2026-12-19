package keeper_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/testutil"
)

func TestLockPublishesBadgeRulesAndUnlockAction(t *testing.T) {
	r := testutil.NewRig(t)
	testutil.RequireNoError(t, r.Service.Lock(testutil.Worktree()))
	testutil.RequireEqual(t, r.Badges(), testutil.LockBadge())
	testutil.RequireEqual(t, r.Rules(), []fake.Constraint{testutil.ReparentRule(), testutil.DenyRule()})
	testutil.RequireEqual(t, r.ActionIDs(), []string{"git.unlock"})
}

func TestUnlockClearsBadgeAndRestoresReparentRuleOnly(t *testing.T) {
	r := testutil.NewRig(t)
	testutil.RequireNoError(t, r.Service.Lock(testutil.Worktree()))
	testutil.RequireNoError(t, r.Service.Unlock(testutil.Worktree()))
	testutil.RequireEqual(t, len(r.Badges()), 0)
	testutil.RequireEqual(t, r.Rules(), []fake.Constraint{testutil.ReparentRule()})
	testutil.RequireEqual(t, r.ActionIDs(), []string{"git.lock"})
}

func TestLockKeepsActionsOtherPacketsPushed(t *testing.T) {
	r := testutil.NewRig(t)
	other := []fake.Decoration{{Actions: []fake.ActionState{{ID: "git.retry", Enabled: true}}}}
	testutil.RequireNoError(t, r.Host.Decorations.Set(testutil.FolderTarget(testutil.FolderID), testutil.ActionsSurface, other))
	testutil.RequireNoError(t, r.Service.Lock(testutil.Worktree()))
	testutil.RequireNoError(t, r.Service.Unlock(testutil.Worktree()))
	testutil.RequireEqual(t, r.ActionIDs(), []string{"git.retry", "git.lock"})
}

func TestSyncDecoratesPlaceholdersWithoutOfferingActions(t *testing.T) {
	r := testutil.NewRig(t)
	testutil.RequireNoError(t, r.Service.SyncProtected(testutil.OfKind(scope.KindPlaceholder)))
	testutil.RequireEqual(t, r.Badges(), testutil.LockBadge())
	testutil.RequireEqual(t, r.Rules(), []fake.Constraint{testutil.ReparentRule(), testutil.DenyRule()})
	testutil.RequireEqual(t, len(r.ActionIDs()), 0)
}

func TestRefusedWriteConstraintLeavesTheReparentRuleAlone(t *testing.T) {
	r := testutil.NewRig(t)
	r.Host.Faults.Inject(fake.CallConstraintsSet, fake.NewError(fake.KindDeniedRefused, "fs grant"), 1)
	testutil.RequireNoError(t, r.Service.Lock(testutil.Worktree()))
	testutil.RequireEqual(t, r.Rules(), []fake.Constraint{testutil.ReparentRule()})
	testutil.RequireEqual(t, r.Badges(), testutil.LockBadge())
	testutil.RequireEqual(t, r.ActionIDs(), []string{"git.unlock"})
}

type failureCase struct {
	call fake.CallName
}

func (c failureCase) run(t *testing.T) {
	r := testutil.NewRig(t)
	r.Host.Faults.Inject(c.call, fake.NewError(fake.KindFailed, "boom"), 1)
	if err := r.Service.Lock(testutil.Worktree()); err == nil {
		t.Fatal("expected the host failure to surface")
	}
}

func TestHostFailuresSurface(t *testing.T) {
	calls := []fake.CallName{fake.CallDecorationsSet, fake.CallConstraintsSet, fake.CallStorageSet}
	for _, call := range calls {
		t.Run(string(call), failureCase{call: call}.run)
	}
}
