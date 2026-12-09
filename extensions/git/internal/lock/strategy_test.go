package lock_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

func TestStrategyDefaultsToMerge(t *testing.T) {
	r := newRig(t)
	got, err := r.service.Strategy(ownerKey)
	requireNoError(t, err)
	requireEqual(t, got, lock.StrategyMerge)
}

func TestSetStrategyKeepsOnlyNonDefaultValues(t *testing.T) {
	cases := []struct {
		name       string
		strategy   lock.Strategy
		wantStored string
	}{
		{name: "merge", strategy: lock.StrategyMerge, wantStored: `{}`},
		{name: "squash", strategy: lock.StrategySquash, wantStored: `{"mergeStrategy":"squash"}`},
		{name: "rebase", strategy: lock.StrategyRebase, wantStored: `{"mergeStrategy":"rebase"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t)
			requireNoError(t, r.service.SetStrategy(ownerKey, tc.strategy))
			requireEqual(t, r.stored(), tc.wantStored)
			got, err := r.service.Strategy(ownerKey)
			requireNoError(t, err)
			requireEqual(t, got, tc.strategy)
		})
	}
}

func TestSetStrategyRejectsUnknownValues(t *testing.T) {
	r := newRig(t)
	invalid := requireAs[lock.InvalidStrategyError](t, r.service.SetStrategy(ownerKey, "ff-only"))
	requireEqual(t, invalid.Error(), "lock: unknown merge strategy: ff-only")
	requireEqual(t, r.stored(), "")
}

func TestStrategyAndLockOverrideDoNotDisturbEachOther(t *testing.T) {
	r := newRig(t)
	requireNoError(t, r.service.Lock(worktree()))
	requireNoError(t, r.service.SetStrategy(ownerKey, lock.StrategySquash))
	requireNoError(t, r.service.Unlock(worktree()))
	requireEqual(t, r.stored(), `{"lockOverride":false,"mergeStrategy":"squash"}`)
}
