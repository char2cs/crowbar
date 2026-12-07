package migration

type HandoffLock struct {
	LockOverride  *bool  `json:"lockOverride,omitempty"`
	MergeStrategy string `json:"mergeStrategy,omitempty"`
}
