package scope_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

func TestStrategyDefaultsToMerge(t *testing.T) {
	r := rootfix.NewRig(t)
	got, err := r.Service.Strategy(rootfix.OwnerKey)
	rootfix.RequireNoError(t, err)
	rootfix.RequireEqual(t, got, scope.StrategyMerge)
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
			r := rootfix.NewRig(t)
			rootfix.RequireNoError(t, r.Service.SetStrategy(rootfix.OwnerKey, tc.Strategy))
			rootfix.RequireEqual(t, r.Stored(), tc.wantStored)
			got, err := r.Service.Strategy(rootfix.OwnerKey)
			rootfix.RequireNoError(t, err)
			rootfix.RequireEqual(t, got, tc.Strategy)
		})
	}
}

func TestSetStrategyRejectsUnknownValues(t *testing.T) {
	r := rootfix.NewRig(t)
	invalid := rootfix.RequireAs[veto.InvalidStrategyError](t, r.Service.SetStrategy(rootfix.OwnerKey, "ff-only"))
	rootfix.RequireEqual(t, invalid.Error(), "lock: unknown merge strategy: ff-only")
	rootfix.RequireEqual(t, r.Stored(), "")
}

func TestStrategyAndLockOverrideDoNotDisturbEachOther(t *testing.T) {
	r := rootfix.NewRig(t)
	rootfix.RequireNoError(t, r.Service.Lock(rootfix.Worktree()))
	rootfix.RequireNoError(t, r.Service.SetStrategy(rootfix.OwnerKey, scope.StrategySquash))
	rootfix.RequireNoError(t, r.Service.Unlock(rootfix.Worktree()))
	rootfix.RequireEqual(t, r.Stored(), `{"lockOverride":false,"mergeStrategy":"squash"}`)
}
