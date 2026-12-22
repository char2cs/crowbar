package keeper_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

type sessionLockRefusesFoldersWithoutOwnBranchCase struct {
	name string
	kind scope.Kind
}

func (tc sessionLockRefusesFoldersWithoutOwnBranchCase) run(t *testing.T) {
	r := New(t)
	var refused veto.RefusedError
	if err := r.Service().Lock(OfKind(tc.kind)); !errors.As(err, &refused) {
		t.Fatalf("Lock = %v, want RefusedError", err)
	}
	if err := r.Service().Unlock(OfKind(tc.kind)); !errors.As(err, &refused) {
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
	r := New(t)
	err := r.Service().SetStrategy(OwnerKey, tc.set)
	var invalid veto.InvalidStrategyError
	if tc.invalid {
		if !errors.As(err, &invalid) {
			t.Fatalf("SetStrategy = %v, want InvalidStrategyError", err)
		}
		return
	}
	RequireNoError(t, err)
	got, err := r.Service().Strategy(OwnerKey)
	RequireNoError(t, err)
	RequireEqual(t, got, tc.want)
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
	r := New(t)
	RequireNoError(t, r.Service().SyncProtected(Worktree()))
	RequireEqual(t, r.ActionIDs(), []string{"git.unlock"})
	RequireNoError(t, r.Service().Unlock(Worktree()))
	RequireNoError(t, r.Service().SyncProtected(Worktree()))
	RequireEqual(t, r.ActionIDs(), []string{"git.lock"})
}
