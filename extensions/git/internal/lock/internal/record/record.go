package record

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
)

type Record struct {
	LockOverride  *bool          `json:"lockOverride,omitempty"`
	MergeStrategy scope.Strategy `json:"mergeStrategy,omitempty"`
}

func (r Record) Locked() bool {
	return r.LockOverride != nil && *r.LockOverride
}

func (r Record) Strategy() scope.Strategy {
	if r.MergeStrategy == "" {
		return scope.StrategyMerge
	}
	return r.MergeStrategy
}

func ForceLocked(r Record) Record {
	forced := true
	r.LockOverride = &forced
	return r
}

func ForceUnlocked(r Record) Record {
	forced := false
	r.LockOverride = &forced
	return r
}

func WithStrategy(strategy scope.Strategy) func(Record) Record {
	return func(r Record) Record {
		r.MergeStrategy = strategy
		if strategy == scope.StrategyMerge {
			r.MergeStrategy = ""
		}
		return r
	}
}
