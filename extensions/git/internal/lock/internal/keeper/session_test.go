package keeper_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/testutil"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

func TestSessionLockRefusesFoldersWithoutOwnBranch(t *testing.T) {
	cases := []struct {
		name string
		kind scope.Kind
	}{
		{name: "home checkout", kind: scope.KindRepo},
		{name: "placeholder", kind: scope.KindPlaceholder},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := testutil.NewRig(t)
			var refused veto.RefusedError
			if err := r.Service.Lock(testutil.OfKind(tc.kind)); !errors.As(err, &refused) {
				t.Fatalf("Lock = %v, want RefusedError", err)
			}
			if err := r.Service.Unlock(testutil.OfKind(tc.kind)); !errors.As(err, &refused) {
				t.Fatalf("Unlock = %v, want RefusedError", err)
			}
		})
	}
}

func TestSessionStrategyRoundTrip(t *testing.T) {
	cases := []struct {
		name    string
		set     scope.Strategy
		want    scope.Strategy
		invalid bool
	}{
		{name: "rebase", set: scope.StrategyRebase, want: scope.StrategyRebase},
		{name: "squash", set: scope.StrategySquash, want: scope.StrategySquash},
		{name: "unknown", set: scope.Strategy("octopus"), invalid: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := testutil.NewRig(t)
			err := r.Service.SetStrategy(testutil.OwnerKey, tc.set)
			var invalid veto.InvalidStrategyError
			if tc.invalid {
				if !errors.As(err, &invalid) {
					t.Fatalf("SetStrategy = %v, want InvalidStrategyError", err)
				}
				return
			}
			testutil.RequireNoError(t, err)
			got, err := r.Service.Strategy(testutil.OwnerKey)
			testutil.RequireNoError(t, err)
			testutil.RequireEqual(t, got, tc.want)
		})
	}
}

func TestSessionSyncProtectedLocksOnceThenKeepsOverride(t *testing.T) {
	r := testutil.NewRig(t)
	testutil.RequireNoError(t, r.Service.SyncProtected(testutil.Worktree()))
	testutil.RequireEqual(t, r.ActionIDs(), []string{"git.unlock"})
	testutil.RequireNoError(t, r.Service.Unlock(testutil.Worktree()))
	testutil.RequireNoError(t, r.Service.SyncProtected(testutil.Worktree()))
	testutil.RequireEqual(t, r.ActionIDs(), []string{"git.lock"})
}
