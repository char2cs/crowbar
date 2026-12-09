package lock

type record struct {
	LockOverride  *bool    `json:"lockOverride,omitempty"`
	MergeStrategy Strategy `json:"mergeStrategy,omitempty"`
}

func (r record) locked() bool {
	return r.LockOverride != nil && *r.LockOverride
}

func (r record) strategy() Strategy {
	if r.MergeStrategy == "" {
		return StrategyMerge
	}
	return r.MergeStrategy
}

func forceLocked(r record) record {
	forced := true
	r.LockOverride = &forced
	return r
}

func forceUnlocked(r record) record {
	forced := false
	r.LockOverride = &forced
	return r
}

func withStrategy(strategy Strategy) func(record) record {
	return func(r record) record {
		r.MergeStrategy = strategy
		if strategy == StrategyMerge {
			r.MergeStrategy = ""
		}
		return r
	}
}
