package keeper_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/lockhost"
)

type sessionLockRefusesFoldersWithoutOwnBranchCase struct {
	name string
	kind scope.Kind
}

func (tc sessionLockRefusesFoldersWithoutOwnBranchCase) run(t *testing.T) {
	r := lockhost.New(t)
	var refused veto.RefusedError
	if err := r.Service().Lock(lockhost.OfKind(tc.kind)); !errors.As(err, &refused) {
		t.Fatalf("Lock = %v, want RefusedError", err)
	}
	if err := r.Service().Unlock(lockhost.OfKind(tc.kind)); !errors.As(err, &refused) {
		t.Fatalf("Unlock = %v, want RefusedError", err)
	}
}

func TestSessionLockRefusesFoldersWithoutOwnBranch(t *testing.T) {
	cases := []sessionLockRefusesFoldersWithoutOwnBranchCase{
		{name: "home checkout", kind: scope.KindRepo},
		{name: "placeholder", kind: scope.KindPlaceholder},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type sessionStrategyRoundTripCase struct {
	name    string
	set     scope.Strategy
	want    scope.Strategy
	invalid bool
}

func (tc sessionStrategyRoundTripCase) run(t *testing.T) {
	r := lockhost.New(t)
	err := r.Service().SetStrategy(lockhost.OwnerKey, tc.set)
	var invalid veto.InvalidStrategyError
	if tc.invalid {
		if !errors.As(err, &invalid) {
			t.Fatalf("SetStrategy = %v, want InvalidStrategyError", err)
		}
		return
	}
	assertion.RequireNoError(t, err)
	got, err := r.Service().Strategy(lockhost.OwnerKey)
	assertion.RequireNoError(t, err)
	assertion.RequireEqual(t, got, tc.want)
}

func TestSessionStrategyRoundTrip(t *testing.T) {
	cases := []sessionStrategyRoundTripCase{
		{name: "rebase", set: scope.StrategyRebase, want: scope.StrategyRebase},
		{name: "squash", set: scope.StrategySquash, want: scope.StrategySquash},
		{name: "unknown", set: scope.Strategy("octopus"), invalid: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSessionSyncProtectedLocksOnceThenKeepsOverride(t *testing.T) {
	r := lockhost.New(t)
	assertion.RequireNoError(t, r.Service().SyncProtected(lockhost.Worktree()))
	assertion.RequireEqual(t, len(r.Badges()), 1)
	assertion.RequireNoError(t, r.Service().Unlock(lockhost.Worktree()))
	assertion.RequireNoError(t, r.Service().SyncProtected(lockhost.Worktree()))
	assertion.RequireEqual(t, len(r.Badges()), 0)
}
