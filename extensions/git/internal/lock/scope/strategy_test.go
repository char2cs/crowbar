package scope_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

func TestStrategyDefaultsToMerge(t *testing.T) {
	r := New(t)
	got, err := r.Service().Strategy(OwnerKey)
	RequireNoError(t, err)
	RequireEqual(t, got, scope.StrategyMerge)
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
			r := New(t)
			RequireNoError(t, r.Service().SetStrategy(OwnerKey, tc.Strategy))
			RequireEqual(t, r.Stored(), tc.wantStored)
			got, err := r.Service().Strategy(OwnerKey)
			RequireNoError(t, err)
			RequireEqual(t, got, tc.Strategy)
		})
	}
}

func TestSetStrategyRejectsUnknownValues(t *testing.T) {
	r := New(t)
	invalid := RequireAs[veto.InvalidStrategyError](t, r.Service().SetStrategy(OwnerKey, "ff-only"))
	RequireEqual(t, invalid.Error(), "lock: unknown merge strategy: ff-only")
	RequireEqual(t, r.Stored(), "")
}

func TestStrategyAndLockOverrideDoNotDisturbEachOther(t *testing.T) {
	r := New(t)
	RequireNoError(t, r.Service().Lock(Worktree()))
	RequireNoError(t, r.Service().SetStrategy(OwnerKey, scope.StrategySquash))
	RequireNoError(t, r.Service().Unlock(Worktree()))
	RequireEqual(t, r.Stored(), `{"lockOverride":false,"mergeStrategy":"squash"}`)
}
