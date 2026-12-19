package scope_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/testutil"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

func TestStrategyDefaultsToMerge(t *testing.T) {
	r := testutil.NewRig(t)
	got, err := r.Service.Strategy(testutil.OwnerKey)
	testutil.RequireNoError(t, err)
	testutil.RequireEqual(t, got, scope.StrategyMerge)
}

func TestSetStrategyKeepsOnlyNonDefaultValues(t *testing.T) {
	cases := []struct {
		name       string
		Strategy   scope.Strategy
		wantStored string
	}{
		{name: "merge", Strategy: scope.StrategyMerge, wantStored: `{}`},
		{name: "squash", Strategy: scope.StrategySquash, wantStored: `{"mergeStrategy":"squash"}`},
		{name: "rebase", Strategy: scope.StrategyRebase, wantStored: `{"mergeStrategy":"rebase"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := testutil.NewRig(t)
			testutil.RequireNoError(t, r.Service.SetStrategy(testutil.OwnerKey, tc.Strategy))
			testutil.RequireEqual(t, r.Stored(), tc.wantStored)
			got, err := r.Service.Strategy(testutil.OwnerKey)
			testutil.RequireNoError(t, err)
			testutil.RequireEqual(t, got, tc.Strategy)
		})
	}
}

func TestSetStrategyRejectsUnknownValues(t *testing.T) {
	r := testutil.NewRig(t)
	invalid := testutil.RequireAs[veto.InvalidStrategyError](t, r.Service.SetStrategy(testutil.OwnerKey, "ff-only"))
	testutil.RequireEqual(t, invalid.Error(), "lock: unknown merge strategy: ff-only")
	testutil.RequireEqual(t, r.Stored(), "")
}

func TestStrategyAndLockOverrideDoNotDisturbEachOther(t *testing.T) {
	r := testutil.NewRig(t)
	testutil.RequireNoError(t, r.Service.Lock(testutil.Worktree()))
	testutil.RequireNoError(t, r.Service.SetStrategy(testutil.OwnerKey, scope.StrategySquash))
	testutil.RequireNoError(t, r.Service.Unlock(testutil.Worktree()))
	testutil.RequireEqual(t, r.Stored(), `{"lockOverride":false,"mergeStrategy":"squash"}`)
}
