package scope_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/lockhost"
)

func TestStrategyDefaultsToMerge(t *testing.T) {
	r := lockhost.New(t)
	got, err := r.Service().Strategy(lockhost.OwnerKey)
	assertion.RequireNoError(t, err)
	assertion.RequireEqual(t, got, scope.StrategyMerge)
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
			r := lockhost.New(t)
			assertion.RequireNoError(t, r.Service().SetStrategy(lockhost.OwnerKey, tc.Strategy))
			assertion.RequireEqual(t, r.Stored(), tc.wantStored)
			got, err := r.Service().Strategy(lockhost.OwnerKey)
			assertion.RequireNoError(t, err)
			assertion.RequireEqual(t, got, tc.Strategy)
		})
	}
}

func TestSetStrategyRejectsUnknownValues(t *testing.T) {
	r := lockhost.New(t)
	invalid := assertion.RequireAs[veto.InvalidStrategyError](t, r.Service().SetStrategy(lockhost.OwnerKey, "ff-only"))
	assertion.RequireEqual(t, invalid.Error(), "lock: unknown merge strategy: ff-only")
	assertion.RequireEqual(t, r.Stored(), "")
}

func TestStrategyAndLockOverrideDoNotDisturbEachOther(t *testing.T) {
	r := lockhost.New(t)
	assertion.RequireNoError(t, r.Service().Lock(lockhost.Worktree()))
	assertion.RequireNoError(t, r.Service().SetStrategy(lockhost.OwnerKey, scope.StrategySquash))
	assertion.RequireNoError(t, r.Service().Unlock(lockhost.Worktree()))
	assertion.RequireEqual(t, r.Stored(), `{"lockOverride":false,"mergeStrategy":"squash"}`)
}
