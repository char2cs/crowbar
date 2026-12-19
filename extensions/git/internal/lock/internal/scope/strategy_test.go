package scope_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/rig"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

func TestStrategyDefaultsToMerge(t *testing.T) {
	r := rig.New(t)
	got, err := r.Service().Strategy(rig.OwnerKey)
	rig.RequireNoError(t, err)
	rig.RequireEqual(t, got, scope.StrategyMerge)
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
			r := rig.New(t)
			rig.RequireNoError(t, r.Service().SetStrategy(rig.OwnerKey, tc.Strategy))
			rig.RequireEqual(t, r.Stored(), tc.wantStored)
			got, err := r.Service().Strategy(rig.OwnerKey)
			rig.RequireNoError(t, err)
			rig.RequireEqual(t, got, tc.Strategy)
		})
	}
}

func TestSetStrategyRejectsUnknownValues(t *testing.T) {
	r := rig.New(t)
	invalid := rig.RequireAs[veto.InvalidStrategyError](t, r.Service().SetStrategy(rig.OwnerKey, "ff-only"))
	rig.RequireEqual(t, invalid.Error(), "lock: unknown merge strategy: ff-only")
	rig.RequireEqual(t, r.Stored(), "")
}

func TestStrategyAndLockOverrideDoNotDisturbEachOther(t *testing.T) {
	r := rig.New(t)
	rig.RequireNoError(t, r.Service().Lock(rig.Worktree()))
	rig.RequireNoError(t, r.Service().SetStrategy(rig.OwnerKey, scope.StrategySquash))
	rig.RequireNoError(t, r.Service().Unlock(rig.Worktree()))
	rig.RequireEqual(t, r.Stored(), `{"lockOverride":false,"mergeStrategy":"squash"}`)
}
